package sonarr

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"github.com/artyomsv/marauder/backend/internal/crypto"
	"github.com/artyomsv/marauder/backend/internal/domain"
)

// libraryTimeout bounds one request of a user who waits for the answer.
const libraryTimeout = 15 * time.Second

// Errors of Library. The first two are about the user's choice, ErrInstances
// means that Marauder could not read its own settings. Every other error means
// that Sonarr did not answer.
var (
	ErrUnknownInstance = errors.New("no such Sonarr instance")
	ErrUnknownSeries   = errors.New("sonarr does not have this series")
	ErrInstances       = errors.New("read sonarr instances")
)

// libraryInstances lists the enabled instances. *repo.SonarrInstances
// satisfies it.
type libraryInstances interface {
	ListEnabled(ctx context.Context, master *crypto.MasterKey) ([]domain.SonarrInstance, error)
}

// Library reads the series of Sonarr instances for the user who links a topic
// by hand (artyomsv/marauder#284). A user reaches only the instances they own,
// the same rule the poller links by.
type Library struct {
	log       zerolog.Logger
	master    *crypto.MasterKey
	instances libraryInstances
	admin     adminResolver
}

// NewLibrary constructs a Library.
func NewLibrary(log zerolog.Logger, master *crypto.MasterKey, instances libraryInstances, admin adminResolver) *Library {
	return &Library{
		log:       log.With().Str("component", "sonarr-library").Logger(),
		master:    master,
		instances: instances,
		admin:     admin,
	}
}

// InstanceLibrary is the series list of one instance. Unreachable means the
// instance did not answer, so an empty list proves nothing.
type InstanceLibrary struct {
	InstanceID  uuid.UUID
	Name        string
	Unreachable bool
	Series      []domain.SonarrSeries
}

// owned returns the enabled instances that belong to the user. An instance
// without an owner belongs to the first admin, as in Poller.resolveOwner.
func (l *Library) owned(ctx context.Context, userID uuid.UUID) ([]domain.SonarrInstance, error) {
	all, err := l.instances.ListEnabled(ctx, l.master)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInstances, err)
	}
	var out []domain.SonarrInstance
	var firstAdmin *domain.User
	for _, inst := range all {
		if inst.URL == "" || inst.APIKey == "" {
			continue
		}
		if inst.OwnerUserID == nil {
			if firstAdmin == nil {
				if firstAdmin, err = l.admin.GetInitialAdmin(ctx); err != nil {
					return nil, fmt.Errorf("%w: resolve owner: %w", ErrInstances, err)
				}
			}
			inst.OwnerUserID = &firstAdmin.ID
		}
		if *inst.OwnerUserID == userID {
			out = append(out, inst)
		}
	}
	return out, nil
}

// List returns the series of every instance the user owns, by title.
func (l *Library) List(ctx context.Context, userID uuid.UUID) ([]InstanceLibrary, error) {
	ctx, cancel := context.WithTimeout(ctx, libraryTimeout)
	defer cancel()
	instances, err := l.owned(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]InstanceLibrary, len(instances))
	var wg sync.WaitGroup
	for i, inst := range instances {
		wg.Add(1)
		go func() {
			defer wg.Done()
			out[i] = InstanceLibrary{InstanceID: inst.ID, Name: inst.Name}
			list, err := NewClient(inst.URL, inst.APIKey, libraryTimeout).ListSeries(ctx)
			if err != nil {
				l.log.Warn().Err(err).Str("instance", inst.Name).Msg("list sonarr series failed")
				out[i].Unreachable = true
				return
			}
			for j := range list {
				if series, ok := list[j].toDomain(); ok {
					out[i].Series = append(out[i].Series, series)
				}
			}
			slices.SortFunc(out[i].Series, func(a, b domain.SonarrSeries) int {
				return cmp.Or(strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title)), cmp.Compare(a.Year, b.Year))
			})
		}()
	}
	wg.Wait()
	return out, nil
}

// Find returns a series of an instance the user owns, as Sonarr has it now.
func (l *Library) Find(ctx context.Context, userID, instanceID uuid.UUID, tvdbID int) (domain.SonarrSeries, error) {
	ctx, cancel := context.WithTimeout(ctx, libraryTimeout)
	defer cancel()
	_, series, err := l.find(ctx, userID, instanceID, tvdbID)
	return series, err
}

func (l *Library) find(ctx context.Context, userID, instanceID uuid.UUID, tvdbID int) (*domain.SonarrInstance, domain.SonarrSeries, error) {
	instances, err := l.owned(ctx, userID)
	if err != nil {
		return nil, domain.SonarrSeries{}, err
	}
	i := slices.IndexFunc(instances, func(inst domain.SonarrInstance) bool { return inst.ID == instanceID })
	if i < 0 {
		return nil, domain.SonarrSeries{}, ErrUnknownInstance
	}
	inst := &instances[i]
	found, err := NewClient(inst.URL, inst.APIKey, libraryTimeout).SeriesByTVDBID(ctx, tvdbID)
	if err != nil {
		return nil, domain.SonarrSeries{}, err
	}
	series, ok := found.toDomain()
	if !ok {
		return nil, domain.SonarrSeries{}, ErrUnknownSeries
	}
	return inst, series, nil
}

// Preview returns the name a delivery would get if the topic was linked to
// the series. It changes nothing.
func (l *Library) Preview(ctx context.Context, userID, instanceID uuid.UUID, tvdbID int, req TitleRequest) (domain.SonarrSeries, TitleResult, error) {
	ctx, cancel := context.WithTimeout(ctx, libraryTimeout)
	defer cancel()
	inst, series, err := l.find(ctx, userID, instanceID, tvdbID)
	if err != nil {
		return domain.SonarrSeries{}, TitleResult{}, err
	}
	log := l.log.With().Str("topic_id", req.TopicID.String()).Logger()
	return series, proposeTitle(ctx, log, inst, series, req), nil
}
