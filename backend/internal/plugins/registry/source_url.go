package registry

import "net/url"

// PublicSourceURL returns the link to a topic's page that may go to a third
// party, or "" when there is no safe one. Notifiers send it as it is.
//
// Only a tracker with a fixed set of sites (WithDomains) has public topic
// pages. An indexer address carries an apikey, and a direct .torrent link or a
// magnet can carry a passkey anywhere, also in the path. Of the query only the
// topic number is kept, so a session id pasted with the link stays here.
func PublicSourceURL(raw string) string {
	if _, ok := FindTrackerForURL(raw).(WithDomains); !ok {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	kept := url.Values{}
	for _, name := range []string{"t", "id"} {
		if v := u.Query().Get(name); v != "" {
			kept.Set(name, v)
		}
	}
	return (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path, RawQuery: kept.Encode()}).String()
}
