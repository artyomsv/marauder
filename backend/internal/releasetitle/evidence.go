package releasetitle

import (
	"errors"
	"path"
	"regexp"
	"slices"
	"strings"
)

// ErrMixedQuality means the release names more than one source or resolution,
// so one of them would have to be dropped or guessed.
var ErrMixedQuality = errors.New("more than one quality")

// rule turns one spelling of a release property into a spelling Sonarr reads.
// An empty out keeps the text as it was written.
type rule struct {
	re  *regexp.Regexp
	out string
}

func token(pattern, out string) rule {
	return rule{regexp.MustCompile(wordStart + `(` + pattern + `)` + wordEnd), out}
}

func exactToken(pattern, out string) rule {
	return rule{regexp.MustCompile(`(?:^|[^\pL\pN])(` + pattern + `)(?:$|[^\pL\pN])`), out}
}

// The rules of a list run in order and each match is blanked out, so the
// specific spellings come first ("BDRemux" before "Blu-ray").
var (
	sourceRules = []rule{
		token(`(?:UHD[ ._-]*)?(?:BD|Blu-?Ray)[ ._-]*Remux`, "BDRemux"),
		token(`WEB-?DL[ ._-]*Rip`, "WEBRip"), // Sonarr reads "WEB-DLRip" as HDTV or not at all
		token(`WEB-?Rip`, "WEBRip"),
		token(`WEB-?DL`, "WEB-DL"),
		token(`BD-?Rip`, "BDRip"),
		token(`Blu-?Ray(?:[ ._-]*(?:Disc|CEE|EUR))?`, "BluRay"),
		token(`HDTV-?Rip`, "HDTV"),
		token(`HDTV`, "HDTV"),
		token(`HD-?Rip`, "HDRip"),
		token(`DVD-?Rip`, "DVDRip"),
		token(`DVD[59]?`, "DVD"),
		token(`(?:SAT|TV)-?Rip`, "TVRip"),
		exactToken(`WEB`, "WEB"),
	}
	resolutionRules = []rule{
		token(`3840[xх]2160|2160[pр]|4K`, "2160p"),
		token(`1920[xх]1080|1080[pр]`, "1080p"),
		token(`1080i`, "1080i"),
		token(`1280[xх]720|720[pр]`, "720p"),
		token(`576[pр]`, "576p"),
		token(`480[pр]`, "480p"),
	}
	// UHD is a resolution only when nothing else is: "UHD BDRip 1080p" is 1080p.
	uhdRules = []rule{token(`UHD`, "2160p")}
	// Everything below may appear more than once in a title.
	versionRules = []rule{
		exactToken(`PROPER|Proper`, "PROPER"),
		token(`REPACK\d?`, ""),
		token(`RERIP`, "RERIP"),
		exactToken(`REAL`, "REAL"),
	}
	videoRules = []rule{
		exactToken(`AMZN|NF|DSNP|ATVP|HMAX|HULU|PCOK|PMTP`, ""),
		token(`HDR10\+|HDR10Plus`, "HDR10+"),
		token(`HDR10`, "HDR10"),
		token(`HDR`, "HDR"),
		token(`HLG`, "HLG"),
		token(`Dolby[ ._-]*Vision|DoVi`, "DV"),
		exactToken(`DV`, "DV"),
		token(`SDR`, "SDR"),
		token(`Hybrid`, "Hybrid"),
		// With the hyphen Sonarr reads a release group "bit".
		token(`8-?bits?`, "8bit"),
		token(`10-?bits?`, "10bit"),
		token(`12-?bits?`, "12bit"),
		token(`HEVC`, "HEVC"),
		token(`AVC`, "AVC"),
		token(`[HН][ .]?265`, "H265"),
		token(`[HН][ .]?264`, "H264"),
		token(`[xх]265`, "x265"),
		token(`[xх]264`, "x264"),
		token(`AV1`, "AV1"),
		token(`XviD`, "XviD"),
		token(`DivX`, "DivX"),
	}
	audioRules = []rule{
		token(`TrueHD`, "TrueHD"),
		token(`Atmos`, "Atmos"),
		token(`DTS-?HD(?:[ ._-]*MA)?`, ""),
		token(`DTS`, "DTS"),
		token(`(?:DDP|DD\+|E-?AC-?3)(?:[ ._]*[257]\.[01])?`, ""),
		token(`(?:DD|AC-?3)(?:[ ._]*[257]\.[01])?`, ""),
		token(`AAC(?:[ ._]*[257]\.[01])?`, ""),
		token(`FLAC(?:[ ._]*[257]\.[01])?`, ""),
		token(`[57]\.1`, ""),
	}
	languageRules = []rule{
		token(`Rus|Russian|Рус|Русский|Русская`, "Russian"),
		token(`Ukr|Ukrainian|Укр|Український|Українська`, "Ukrainian"),
		token(`Eng|English|Англ|Английский|Анг`, "English"),
		token(`Jap|Jpn|Japanese|Яп|Японский`, "Japanese"),
	}
	voiceRules = []rule{
		token(`Dub|Dubbed|Дубляж|Дублированный`, "Dub"),
		exactToken(`MVO|МВО`, "MVO"),
		exactToken(`DVO`, "DVO"),
		exactToken(`AVO`, "AVO"),
		exactToken(`VO`, "VO"),
	}

	// Words for a voice-over that are kept as written.
	voiceWords = []rule{token(`(?:много|двух|одно)голос\pL*|закадров\pL*|дублир\pL*`, "")}
	// Spellings of the two lists above that Sonarr does not read.
	spellingRules = []rule{
		token(`Рус|Русский|Русская`, "Russian"),
		token(`Укр|Український|Українська`, "Ukrainian"),
		token(`Англ|Английский|Анг`, "English"),
		token(`Jap|Jpn|Яп|Японский`, "Japanese"),
		token(`Дубляж|Дублированный`, "Dub"),
		exactToken(`МВО`, "MVO"),
	}

	// A scene-style group at the end of a name: "...H.264-NTb".
	groupRe    = regexp.MustCompile(`-([A-Za-z0-9]{2,20})$`)
	notGroup   = []string{"dl", "rip", "avc", "hevc", "hd", "ma", "remux", "ray", "dlrip"}
	onlyDigits = regexp.MustCompile(`^\d+$`)
	// 01v2, the fansub spelling of a second version.
	fileVersionRe = regexp.MustCompile(`(?i)\dv([2-9])` + wordEnd)
)

// replace puts to(token) in place of every token re finds. The token is the
// first group of re and has a separator or an end of the text on both sides.
func replace(re *regexp.Regexp, text string, to func(string) string) string {
	var b strings.Builder
	for {
		m := re.FindStringSubmatchIndex(text)
		if m == nil {
			b.WriteString(text)
			return b.String()
		}
		b.WriteString(text[:m[2]])
		b.WriteString(to(text[m[2]:m[3]]))
		text = text[m[3]:]
	}
}

// with is a replacement that does not depend on the token.
func with(value string) func(string) string { return func(string) string { return value } }

// apply returns the distinct values the rules find in text, in rule order.
func apply(rules []rule, text string) []string {
	var out []string
	for _, r := range rules {
		text = replace(r.re, text, func(token string) string {
			value := r.out
			if value == "" {
				value = strings.Join(strings.Fields(token), " ")
			}
			if !slices.Contains(out, value) {
				out = append(out, value)
			}
			return " "
		})
	}
	return out
}

func sources(text string) []string { return apply(sourceRules, text) }

func resolutions(text string) []string {
	if found := apply(resolutionRules, text); len(found) > 0 {
		return found
	}
	return apply(uhdRules, text)
}

// firstOf returns the values of the first text that has any. The texts go
// from the tracker title to the file names.
func firstOf(rules []rule, texts []string) []string {
	for _, text := range texts {
		if v := apply(rules, text); len(v) > 0 {
			return v
		}
	}
	return nil
}

// single is firstOf for a property a release has only once. A text that names
// several values leaves the answer to the next text.
func single(read func(string) []string, texts []string) (string, error) {
	mixed := false
	for _, text := range texts {
		v := read(text)
		if len(v) == 1 {
			return v[0], nil
		}
		mixed = mixed || len(v) > 1
	}
	if mixed {
		return "", ErrMixedQuality
	}
	return "", nil
}

// languages reads the audio languages of a text. Tracker titles list the
// tracks separated by "+". MVO, DVO, AVO, VO and Dub are the abbreviations of
// Russian-speaking trackers for a voice-over, so a track with such a marker
// and no language is Russian: left out, Sonarr would take the release for the
// original language. A studio alone says nothing about the language.
func languages(text string) []string {
	var out []string
	for _, track := range strings.Split(replace(subsRe, text, with(" ")), "+") {
		found := apply(languageRules, track)
		if len(found) == 0 && len(apply(voiceRules, track))+len(apply(voiceWords, track)) > 0 {
			found = []string{"Russian"}
		}
		for _, l := range found {
			if !slices.Contains(out, l) {
				out = append(out, l)
			}
		}
	}
	return out
}

// evidence is what is known about a release besides what it contains.
type evidence struct {
	// added are properties the tracker title does not name in a way Sonarr
	// reads; body is the rest of the tracker title; extra are words only the
	// torrent's own names have.
	added, body, extra []string
	group              string
	// tracker is the release part of the tracker title before any change
	// other than the subtitles'.
	tracker string
}

// readEvidence collects the release properties. The tracker title keeps its
// words; the torrent's name and then the delivered video files fill in what it
// leaves open.
func readEvidence(in Input, videos []string) (evidence, error) {
	files := make([]string, 0, len(videos))
	for _, v := range videos {
		files = append(files, withoutSite(strings.TrimSuffix(path.Base(v), path.Ext(v))))
	}
	torrent := in.TorrentName
	if slices.Contains(videoExt, strings.ToLower(path.Ext(torrent))) {
		torrent = strings.TrimSuffix(torrent, path.Ext(torrent))
	}
	torrent = withoutSite(torrent)
	ev := evidence{tracker: releasePart(in.TrackerTitle)}
	title := withoutIdentity(ev.tracker, in.Series.Title)
	ev.tracker = replace(subsRe, ev.tracker, with("Subs"))
	names := []string{torrent, strings.Join(files, "\n")}
	texts := append([]string{title}, names...)

	source, err := single(sources, texts)
	if err != nil {
		return evidence{}, err
	}
	resolution, err := single(resolutions, texts)
	if err != nil {
		return evidence{}, err
	}
	if v := fileVersion(files); v != "" {
		ev.added = append(ev.added, v)
	}
	if source != "" && !slices.Contains(sources(title), source) {
		ev.added = append(ev.added, source)
	}
	if resolution != "" && !slices.Contains(resolutions(title), resolution) {
		ev.added = append(ev.added, resolution)
	}
	for _, rules := range [][]rule{versionRules, videoRules, audioRules} {
		if len(apply(rules, title)) == 0 {
			ev.added = append(ev.added, firstOf(rules, names)...)
		}
	}
	spoken := make([]string, 0, len(files)+1)
	for _, name := range append([]string{torrent}, files...) {
		// Without a quality nothing tells the episode's title from the release.
		if text, ok := afterQuality(name); ok {
			spoken = append(spoken, text)
		}
	}
	ev.added = append(ev.added, missingLanguages(title, spoken)...)
	if len(apply(voiceRules, title)) == 0 {
		ev.added = append(ev.added, firstOf(voiceRules, names)...)
	}

	ev.body = titleWords(title, source, resolution)
	ev.group = releaseGroup(append([]string{in.TrackerTitle, torrent}, files...))
	ev.extra = extraWords(torrent, files, append(slices.Clone(ev.added), ev.body...), ev.group)
	return ev, nil
}

func withoutSite(name string) string {
	return strings.TrimSpace(siteRe.ReplaceAllString(name, " "))
}

// missingLanguages returns the audio languages to write down: the Russian that
// a voice marker in the title implies, or those of the names when the title
// has none.
func missingLanguages(title string, names []string) []string {
	found := languages(title)
	if len(found) > 0 {
		named := apply(languageRules, replace(subsRe, title, with(" ")))
		if slices.Contains(found, "Russian") && !slices.Contains(named, "Russian") {
			return []string{"Russian"}
		}
		return nil
	}
	for _, name := range names {
		if l := languages(name); len(l) > 0 {
			return l
		}
	}
	return nil
}

// fileVersion is the version all files share, "" when they differ or have none.
func fileVersion(names []string) string {
	version := ""
	for i, name := range names {
		m := fileVersionRe.FindStringSubmatch(name)
		if m == nil || (i > 0 && version != "v"+m[1]) {
			return ""
		}
		version = "v" + m[1]
	}
	if version == "" {
		return ""
	}
	return "[" + version + "]"
}

// releaseGroup is the one scene-style group the names agree on.
func releaseGroup(names []string) string {
	group := ""
	for _, name := range names {
		m := groupRe.FindStringSubmatch(strings.TrimSpace(name))
		if m == nil || onlyDigits.MatchString(m[1]) || slices.Contains(notGroup, strings.ToLower(m[1])) {
			continue
		}
		if episodeRe.MatchString(m[1]) || len(seasonsIn(m[1])) > 0 || len(resolutions(m[1])) > 0 {
			continue // "S04E01-E02", "S01-S02", "S01E01-1080p"
		}
		if group != "" && group != m[1] {
			return ""
		}
		group = m[1]
	}
	return group
}
