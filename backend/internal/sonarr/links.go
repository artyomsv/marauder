package sonarr

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/artyomsv/marauder/backend/internal/db/repo"
	"github.com/artyomsv/marauder/backend/internal/domain"
	"github.com/artyomsv/marauder/backend/internal/extra"
	"github.com/artyomsv/marauder/backend/internal/metrics"
)

// Topic-to-series links (artyomsv/marauder#281). Sonarr knows the series of the
// infohash it grabbed; the tracker replaces that infohash with every update, so
// the poller stores the series with the topic while the grab still names it.
// Everything here is fail-open: a link is extra knowledge, and no failure may
// stop a grab from becoming a topic.

const (
	// linkMaxAge is how long a link is trusted before the series is looked up
	// again: it may have been deleted and added again under a new local id.
	linkMaxAge = 24 * time.Hour
	// linkBatch bounds the Sonarr requests one tick spends on old topics, and
	// one poll spends on revalidation.
	linkBatch = 20
	// backfillRetry is the pause after a Sonarr error during the backfill, so
	// an unreachable instance does not cost a timeout on every tick.
	backfillRetry = 15 * time.Minute
	// linkBudget is how long one tick keeps starting new lookups for
	// revalidation, and again for the backfill. Both run on the poll loop's
	// goroutine, where a slow Sonarr would otherwise hold back new grabs of
	// every instance. A started lookup is never cut off: a topic whose lookup
	// takes longer than the budget would otherwise fail the same way forever
	// and block the topics behind it.
	linkBudget = 15 * time.Second
)

// linksStore persists the links. *repo.SonarrLinks satisfies it.
type linksStore interface {
	Create(ctx context.Context, l *domain.SonarrLink) (bool, error)
	Get(ctx context.Context, topicID uuid.UUID) (*domain.SonarrLink, error)
	RefreshSeries(ctx context.Context, topicID, instanceID uuid.UUID, s domain.SonarrSeries) error
	MarkValidated(ctx context.Context, topicID uuid.UUID) error
	ListStale(ctx context.Context, instanceID uuid.UUID, before time.Time, limit int) ([]*domain.SonarrLink, error)
	ListUnlinked(ctx context.Context, exclude []uuid.UUID, limit int) ([]repo.UnlinkedSonarrTopic, error)
}

// backfillState is what linkOlderTopics keeps between ticks. Only the poll
// loop's goroutine touches it.
type backfillState struct {
	// decided holds topics already looked up without a usable answer, so they
	// are asked about once per process and not on every tick.
	decided []uuid.UUID
	// instances is the enabled set decided was built with. Another instance
	// may know a topic the earlier ones did not, so a change starts over.
	instances []uuid.UUID
	notBefore time.Time
}

// WithLinks sets the link store and returns the poller.
func (p *Poller) WithLinks(links linksStore) *Poller {
	p.links = links
	return p
}

// toDomain converts a series, false when it lacks the fields that identify it.
func (s *Series) toDomain() (domain.SonarrSeries, bool) {
	if s == nil || s.ID <= 0 || s.TVDBID <= 0 || s.Title == "" {
		return domain.SonarrSeries{}, false
	}
	seriesType := s.SeriesType
	if seriesType == "" {
		seriesType = "standard"
	}
	return domain.SonarrSeries{ID: s.ID, TVDBID: s.TVDBID, Title: s.Title, Year: s.Year, Type: seriesType}, true
}

// linkGrab links a Sonarr-created topic to the series of a grab. A topic that
// already has a link keeps it: the same series is refreshed, another series is
// only logged.
func (p *Poller) linkGrab(ctx context.Context, inst domain.SonarrInstance, topic *domain.Topic, rec HistoryRecord) {
	if p.links == nil {
		return
	}
	series, ok := rec.Series.toDomain()
	if !ok {
		return
	}
	downloadID := rec.DownloadID
	if downloadID == "" {
		downloadID = rec.Data.TorrentInfoHash
	}
	if p.createLink(ctx, &domain.SonarrLink{
		TopicID: topic.ID, InstanceID: inst.ID, Series: series,
		GrabbedTitle: rec.SourceTitle, GrabbedDownloadID: downloadID,
		NormalizeTitle: extra.String(topic.Extra, domain.TopicExtraSonarrNormalizeTitle, "") == "true",
	}, "linked") {
		return
	}

	log := p.log.With().Str("topic_id", topic.ID.String()).Str("instance", inst.Name).Logger()
	existing, err := p.links.Get(ctx, topic.ID)
	if err != nil {
		// Also reached when createLink failed; that was logged there.
		log.Debug().Err(err).Msg("read sonarr link failed")
		return
	}
	switch {
	case existing.Series.TVDBID != series.TVDBID:
		log.Warn().Str("linked_series", existing.Series.Title).Str("grabbed_series", series.Title).
			Msg("sonarr grabbed this topic for another series; keeping the existing link")
		metrics.SonarrLinksTotal.WithLabelValues("conflict").Inc()
	case existing.InstanceID == inst.ID && existing.Series != series:
		p.refreshLink(ctx, existing, series)
	}
}

// createLink stores a link and reports whether a row was written.
func (p *Poller) createLink(ctx context.Context, link *domain.SonarrLink, outcome string) bool {
	created, err := p.links.Create(ctx, link)
	if err != nil {
		p.log.Warn().Err(err).Str("topic_id", link.TopicID.String()).Msg("store sonarr link failed")
		metrics.SonarrLinksTotal.WithLabelValues("error").Inc()
		return false
	}
	if created {
		p.log.Info().Str("topic_id", link.TopicID.String()).Str("series", link.Series.Title).
			Int("tvdb_id", link.Series.TVDBID).Str("outcome", outcome).
			Msg("topic linked to sonarr series")
		metrics.SonarrLinksTotal.WithLabelValues(outcome).Inc()
	}
	return created
}

func (p *Poller) refreshLink(ctx context.Context, link *domain.SonarrLink, series domain.SonarrSeries) {
	if err := p.links.RefreshSeries(ctx, link.TopicID, link.InstanceID, series); err != nil {
		p.log.Warn().Err(err).Str("topic_id", link.TopicID.String()).Msg("refresh sonarr link failed")
		metrics.SonarrLinksTotal.WithLabelValues("error").Inc()
		return
	}
	if link.Series != series {
		p.log.Info().Str("topic_id", link.TopicID.String()).Str("series", series.Title).
			Int("old_series_id", link.Series.ID).Int("series_id", series.ID).
			Msg("sonarr link refreshed")
		metrics.SonarrLinksTotal.WithLabelValues("refreshed").Inc()
	}
}

// maintainLinks runs the link upkeep of one tick after all polls are done.
// answered holds the instances that were polled successfully in this tick.
// Both steps store their progress link by link, so what the budget leaves over
// continues on a later tick.
func (p *Poller) maintainLinks(ctx context.Context, enabled, answered []domain.SonarrInstance, now time.Time) {
	if p.links == nil {
		return
	}
	stopAt := time.Now().Add(p.linkBudget)
	for _, inst := range answered {
		// Every instance gets at least one lookup, whatever the budget says:
		// one that always fails slowly must not starve those after it.
		p.revalidateLinks(ctx, inst, p.newClient(inst.URL, inst.APIKey), stopAt)
	}
	p.linkOlderTopics(ctx, enabled, now, time.Now().Add(p.linkBudget))
}

// revalidateLinks looks up the series of links not checked for linkMaxAge. A
// series that is gone keeps its link: it may be added again, and the TVDB id
// finds it then. Cleaning up its topic is the Cleaner's job.
func (p *Poller) revalidateLinks(ctx context.Context, inst domain.SonarrInstance, client *Client, stopAt time.Time) {
	stale, err := p.links.ListStale(ctx, inst.ID, time.Now().Add(-linkMaxAge), linkBatch)
	if err != nil {
		p.log.Warn().Err(err).Str("instance", inst.Name).Msg("list sonarr links failed")
		return
	}
	for i, link := range stale {
		if i > 0 && time.Now().After(stopAt) {
			return
		}
		found, err := client.SeriesByTVDBID(ctx, link.Series.TVDBID)
		if err != nil {
			p.log.Warn().Err(err).Str("instance", inst.Name).Msg("revalidate sonarr links failed")
			return // the rest would fail the same way; retried on the next poll
		}
		if series, ok := found.toDomain(); ok {
			p.refreshLink(ctx, link, series)
			continue
		}
		// Returned but unusable is not the same as gone.
		msg, outcome := "linked series is no longer in sonarr", "missing_series"
		if found != nil {
			msg, outcome = "sonarr returned the linked series without the fields that identify it", "invalid_series"
		}
		p.log.Warn().Str("topic_id", link.TopicID.String()).Str("series", link.Series.Title).
			Str("instance", inst.Name).Msg(msg)
		metrics.SonarrLinksTotal.WithLabelValues(outcome).Inc()
		if err := p.links.MarkValidated(ctx, link.TopicID); err != nil {
			p.log.Warn().Err(err).Msg("mark sonarr link validated failed")
		}
	}
}

// linkOlderTopics links Sonarr-created topics that have no link yet: topics
// from before links existed, and topics whose link could not be stored. The
// grabbed infohash is looked up in every enabled instance with the same owner,
// and the topic is linked only when exactly one series answers.
func (p *Poller) linkOlderTopics(ctx context.Context, instances []domain.SonarrInstance, now, stopAt time.Time) {
	if len(instances) == 0 || now.Before(p.backfill.notBefore) {
		return
	}
	ids := make([]uuid.UUID, 0, len(instances))
	for _, inst := range instances {
		ids = append(ids, inst.ID)
	}
	if !slices.Equal(ids, p.backfill.instances) {
		p.backfill.instances, p.backfill.decided = ids, nil
	}

	unlinked, err := p.links.ListUnlinked(ctx, p.backfill.decided, linkBatch)
	if err != nil {
		p.log.Warn().Err(err).Msg("list topics without a sonarr link failed")
		return
	}
	for i, topic := range unlinked {
		if i > 0 && time.Now().After(stopAt) {
			return
		}
		link, matches, err := p.findGrabbedSeries(ctx, instances, topic)
		if err != nil {
			// Without every instance's answer "exactly one" is not proven.
			p.log.Warn().Err(err).Msg("link older sonarr topics: lookup failed; trying again later")
			p.backfill.notBefore = now.Add(backfillRetry)
			return
		}
		if matches == 1 {
			if !p.createLink(ctx, link, "backfilled") {
				// Not decided: the answer is good, only storing it failed.
				p.backfill.notBefore = now.Add(backfillRetry)
			}
			continue
		}
		if matches > 1 {
			p.log.Info().Str("topic_id", topic.TopicID.String()).
				Msg("more than one sonarr series or instance grabbed this topic; not linked")
			metrics.SonarrLinksTotal.WithLabelValues("ambiguous").Inc()
		}
		p.backfill.decided = append(p.backfill.decided, topic.TopicID)
	}
}

// findGrabbedSeries collects the distinct series the topic's grabbed infohash
// was downloaded for, over all instances that belong to the topic's owner.
func (p *Poller) findGrabbedSeries(ctx context.Context, instances []domain.SonarrInstance, topic repo.UnlinkedSonarrTopic) (link *domain.SonarrLink, matches int, err error) {
	type target struct {
		instance uuid.UUID
		tvdbID   int
	}
	found := map[target]struct{}{}
	for _, inst := range instances {
		if inst.URL == "" || inst.APIKey == "" {
			continue
		}
		owner, ok := p.resolveOwner(ctx, inst)
		if !ok {
			// Not the same as "another user's instance": it may well have a
			// grab that disagrees.
			return nil, 0, fmt.Errorf("owner of sonarr instance %q is unknown", inst.Name)
		}
		if owner != topic.UserID {
			continue
		}
		grabs, err := p.newClient(inst.URL, inst.APIKey).GrabsByDownloadID(ctx, topic.Infohash)
		if err != nil {
			return nil, 0, err
		}
		for _, grab := range grabs {
			series, ok := grab.Series.toDomain()
			if !ok {
				continue
			}
			found[target{inst.ID, series.TVDBID}] = struct{}{}
			link = &domain.SonarrLink{
				TopicID: topic.TopicID, InstanceID: inst.ID, Series: series,
				GrabbedTitle: topic.GrabbedTitle, GrabbedDownloadID: grab.DownloadID,
				NormalizeTitle: topic.NormalizeTitle,
			}
		}
	}
	return link, len(found), nil
}
