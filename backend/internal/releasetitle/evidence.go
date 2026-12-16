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
	return rule{regexp.MustCompile(tokenStart + `(` + pattern + `)` + tokenEnd), out}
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
		token(`3840[xх]2160|2160[pр]|4K|UHD`, "2160p"),
		token(`1920[xх]1080|1080[pр]`, "1080p"),
		token(`1080i`, "1080i"),
		token(`1280[xх]720|720[pр]`, "720p"),
		token(`576[pр]`, "576p"),
		token(`480[pр]`, "480p"),
	}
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
		token(`10-?bits?`, "10bit"),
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
		token(`DTS-?HD(?:[ ._-]*MA)?`, "DTS-HD MA"),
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

	// Subtitle languages are not audio languages: "Sub (Rus, Eng)", "Sub Rus".
	subsRe = regexp.MustCompile(tokenStart + `(?:Subs?|Subtitles|Сабы|Субтитры|Субтитри)(?:[ .:]*(?:\([^()]*\)|\[[^\[\]]*\])|[ .:]+(?:(?:Rus|Ukr|Eng|Рус|Укр|Англ?)(?:[ ,/]+|$))+|$|[^\pL\pN])`)
	// The studio in brackets right after a voice marker: "MVO (LostFilm)".
	studioRe = regexp.MustCompile(`(?:Dub|MVO|DVO|AVO|VO)\s*[(\[]([^()\[\]]{1,80})[)\]]`)
	// A scene-style group at the end of a name: "...H.264-NTb".
	groupRe    = regexp.MustCompile(`-([A-Za-z0-9]{2,20})$`)
	notGroup   = []string{"dl", "rip", "avc", "hevc", "hd", "ma", "remux", "ray", "dlrip"}
	onlyDigits = regexp.MustCompile(`^\d+$`)
	// 01v2, the fansub spelling of a second version.
	fileVersionRe = regexp.MustCompile(`(?i)\dv([2-9])` + tokenEnd)
)

// apply returns the distinct values the rules find in text, in rule order.
func apply(rules []rule, text string) []string {
	var out []string
	for _, r := range rules {
		for {
			m := r.re.FindStringSubmatchIndex(text)
			if m == nil {
				break
			}
			value := r.out
			if value == "" {
				value = strings.Join(strings.Fields(text[m[2]:m[3]]), " ")
			}
			if !slices.Contains(out, value) {
				out = append(out, value)
			}
			text = text[:m[2]] + strings.Repeat(" ", m[3]-m[2]) + text[m[3]:]
		}
	}
	return out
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
func single(rules []rule, texts []string) (string, error) {
	mixed := false
	for _, text := range texts {
		v := apply(rules, text)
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
// original language.
func languages(text string) []string {
	var out []string
	for _, track := range strings.Split(subsRe.ReplaceAllString(text, " "), "+") {
		found := apply(languageRules, track)
		if len(found) == 0 && len(apply(voiceRules, track)) > 0 {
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

// evidence is what a title says about a release besides what it contains.
type evidence struct {
	parts   []string // in title order
	studios []string
	group   string
}

// readEvidence collects the release properties. videos are the delivered
// video files; their names are the last resort for each property.
func readEvidence(trackerTitle, torrentName string, videos []string) (evidence, error) {
	names := make([]string, 0, len(videos))
	for _, v := range videos {
		names = append(names, strings.TrimSuffix(path.Base(v), path.Ext(v)))
	}
	if slices.Contains(videoExt, strings.ToLower(path.Ext(torrentName))) {
		torrentName = strings.TrimSuffix(torrentName, path.Ext(torrentName))
	}
	texts := []string{trackerTitle, torrentName, strings.Join(names, "\n")}

	source, err := single(sourceRules, texts)
	if err != nil {
		return evidence{}, err
	}
	resolution, err := single(resolutionRules, texts)
	if err != nil {
		return evidence{}, err
	}
	var ev evidence
	add := func(values ...string) {
		for _, v := range values {
			if v != "" {
				ev.parts = append(ev.parts, v)
			}
		}
	}
	add(firstOf(versionRules, texts)...)
	add(fileVersion(names), source, resolution)
	add(firstOf(videoRules, texts)...)
	add(firstOf(audioRules, texts)...)
	for _, text := range texts {
		if l := languages(text); len(l) > 0 {
			add(l...)
			break
		}
	}
	add(firstOf(voiceRules, texts)...)
	for _, m := range studioRe.FindAllStringSubmatch(trackerTitle, -1) {
		if s := clean(m[1]); s != "" && !slices.Contains(ev.studios, s) {
			ev.studios = append(ev.studios, s)
		}
	}
	if subsRe.MatchString(trackerTitle) {
		ev.studios = append(ev.studios, "Subs")
	}
	ev.group = releaseGroup(append([]string{trackerTitle, torrentName}, names...))
	return ev, nil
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
		if episodeRe.MatchString(m[1]) || len(seasonsIn(m[1])) > 0 {
			continue // "S04E01-E02", "S01-S02"
		}
		if group != "" && group != m[1] {
			return ""
		}
		group = m[1]
	}
	return group
}

var notWord = regexp.MustCompile(`[^\pL\pN]+`)

// clean keeps letters and digits, so free text cannot add separators that
// change how the rest of the title is read.
func clean(s string) string {
	return strings.TrimSpace(notWord.ReplaceAllString(s, " "))
}
