package domain

// Shared Topic.Extra keys used to pass Sonarr's grabbed variant identity to
// tracker plugins.
const (
	TopicExtraSonarrInfoHash    = "sonarr_infohash"
	TopicExtraSonarrSourceTitle = "sonarr_source_title"
	// TopicExtraSonarrAmbiguous is "true" on a topic that Sonarr grabbed for
	// more than one series. No later grab or backfill may link it, because
	// each of them sees only one of those series.
	TopicExtraSonarrAmbiguous = "sonarr_series_ambiguous"
)
