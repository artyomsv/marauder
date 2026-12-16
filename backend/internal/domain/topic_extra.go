package domain

// Shared Topic.Extra keys used to pass Sonarr's grabbed variant identity to
// tracker plugins.
const (
	TopicExtraSonarrInfoHash    = "sonarr_infohash"
	TopicExtraSonarrSourceTitle = "sonarr_source_title"
	// TopicExtraSonarrNormalizeTitle is "true" on a topic created while its
	// Sonarr instance had the title default on. It is the choice for the link
	// the topic gets, kept with the topic so a link that could not be stored
	// at once still gets it. The link itself is what a delivery reads.
	TopicExtraSonarrNormalizeTitle = "sonarr_normalize_title"
	// TopicExtraSonarrAmbiguous is "true" on a topic that Sonarr grabbed for
	// more than one series. No later grab or backfill may link it, because
	// each of them sees only one of those series.
	TopicExtraSonarrAmbiguous = "sonarr_series_ambiguous"
)
