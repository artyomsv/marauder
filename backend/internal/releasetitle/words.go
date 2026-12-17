package releasetitle

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The name keeps the tracker's own words (artyomsv/marauder#295). Voice studios,
// release groups and warnings like "1080p-LQ" are free text that no list knows,
// and Sonarr's custom formats look for exactly such words. So only what is
// understood is taken out or respelled, and everything else stays.

const (
	years = `(?:19|20)\d\d(?:\s*[-–/]\s*(?:19|20)\d\d)?`
	total = `(?:\s*(?:из|of|з)\s*[\d?]+\+?)?`
	lang  = `(?:Russian|Rus|Рус|Ukrainian|Ukr|Укр|English|Eng|Англ|Анг|Fra|Fre|Deu|Ger|Spa|Ita|Jpn|Jap|Kor|Chi|Pol|Cze|Dut|Ron|Swe|Dan|Nor|Fin|Tur|Por|Heb|Lat|Lit|Est|Kaz)`
)

func inWords(pattern string) *regexp.Regexp {
	return regexp.MustCompile(wordStart + `(` + pattern + `)` + wordEnd)
}

var (
	// Subtitle languages are not audio languages: "Sub (Rus, Eng)", "Sub Rus",
	// "Rus Sub (someone)".
	subsRe = inWords(`(?:` + lang + `[ ,/]+)*(?:Subs?|Subtitles?|Сабы?|Субтитры|Субтитри)` +
		`(?:[\s.:]*\([^()]*\)|[\s.:]*\[[^\[\]]*\]|[ .:]+` + lang + `(?:[ ,/]+` + lang + `)*)?`)

	// What the torrent contains is said by the files, not by these. In order:
	// "4 сезон: 1-5 серии" must lose its season before "сезон: 1".
	numberingTokens = []*regexp.Regexp{
		inWords(`S\d{1,3}(?:\s*-\s*S?\d{1,3})?(?:[ ._-]*E\d{1,3}(?:[ ._-]*(?:E|-)\s*\d{1,3})*)?` + total),
		inWords(`\d{1,2}x\d{2}(?:\s*-\s*(?:\d{1,2}x)?\d{1,3})?` + total),
		inWords(`\d{1,2}(?:\s*-\s*\d{1,2})?(?:-?(?:й|ый|ой|ий))?\s+(?:сезони?ы?|seasons?)`),
		inWords(`(?:сезони?ы?|seasons?)\s*[:.№]?\s*\d{1,2}(?:\s*[-,]\s*\d{1,2})*`),
		inWords(`(?:сери[ия]|сері[йї]|эпизоды?|episodes?)\s*[:.№]?\s*\d{1,4}(?:\s*[-,+]\s*\d{1,4})*(?:\s*\(\d+\)|\s*\((?:из|of|з)\s*[\d?]+\)|` + total + `)`),
		inWords(`\d{1,4}(?:\s*-\s*\d{1,4})?\s*(?:сери[ияй]|сері[йяї]|эпизод\pL*|episodes?)` + total),
		inWords(`E\d{1,3}(?:[ ._-]*(?:E|-)\s*\d{1,3})*`),
	}
	// A year counts as the end of the series' names only where trackers put the
	// release year, because a series can be called "1970".
	yearStartRes = []*regexp.Regexp{
		regexp.MustCompile(`([(\[]\s*` + years + `)` + wordEnd),
		regexp.MustCompile(`/\s*(` + years + `)` + wordEnd),
	}
	yearRe = inWords(years)
	// "обновляемая": the torrent gets updates.
	updatedRe = inWords(`обновляем\pL*`)

	// "(people) [year, country, genres, quality]", the order of RuTracker.
	peopleRe      = regexp.MustCompile(`(\((?:[^()]|\([^()]*\))*\))\s*\[\s*` + years)
	yearBracketRe = regexp.MustCompile(`\[\s*` + years + `[^\[\]]*\]`)
	latinRe       = regexp.MustCompile(`[A-Za-z]`)

	// A site's mark in a file name: "[tracker.example]".
	siteRe = regexp.MustCompile(`\[[^\[\] ]+\.[a-z]{2,10}\]`)
	// "WEBRip-AVC": with the hyphen Sonarr reads a release group "AVC".
	sourceCodecRe = regexp.MustCompile(`(WEBRip|WEB-DL|BDRip|BDRemux|BluRay|HDRip|HDTV|DVDRip|TVRip)-(AVC|HEVC|AV1|[Hx]26[45])`)
	separators    = strings.NewReplacer("(", " ", ")", " ", "[", " ", "]", " ", "{", " ", "}", " ", "/", " ", `\`, " ",
		"|", " ", ",", " ", ";", " ", ":", " ", `"`, " ", "«", " ", "»", " ", "“", " ", "”", " ", "„", " ")
)

// releasePart cuts the series' names off a tracker title: it starts at the
// first season, episode, release year, quality or voice marker.
func releasePart(title string) string {
	start := len(title)
	look := func(res ...*regexp.Regexp) {
		for _, re := range res {
			if m := re.FindStringSubmatchIndex(title); m != nil {
				start = min(start, m[2])
			}
		}
	}
	look(numberingTokens...)
	look(yearStartRes...)
	for _, rules := range [][]rule{sourceRules, resolutionRules, uhdRules, voiceRules, voiceWords} {
		for _, r := range rules {
			look(r.re)
		}
	}
	return title[start:]
}

// withoutIdentity takes out of a release part what describes the series and
// not the release: people, countries, genres, years, the numbering, and the
// series' title where a tracker puts the season before it.
func withoutIdentity(text, series string) string {
	if m := peopleRe.FindStringSubmatchIndex(text); m != nil &&
		!known(text[m[2]:m[3]]) && !endsWithVoice(text[:m[2]]) {
		text = text[:m[2]] + text[m[3]:]
	}
	text = yearBracketRe.ReplaceAllStringFunc(text, func(bracket string) string {
		var kept []string
		quality := false
		for _, item := range strings.Split(strings.Trim(bracket, "[]"), ",") {
			quality = quality || len(sources(item))+len(resolutions(item)) > 0
			// Countries and genres are Cyrillic words; a Latin one is unknown.
			if quality || known(item) || latinRe.MatchString(item) {
				kept = append(kept, item)
			}
		}
		return "[" + strings.Join(kept, ",") + "]"
	})
	text = withoutNumbering(text)
	if series != "" {
		text = replace(inWords(regexp.QuoteMeta(series)), text, with(" "))
	}
	return text
}

// endsWithVoice reports that the last word is a voice marker, so the brackets
// after it hold a studio: "MVO (Studio)", "многоголосый (Studio)".
func endsWithVoice(text string) bool {
	words := strings.Fields(text)
	if len(words) == 0 {
		return false
	}
	last := words[len(words)-1]
	return len(apply(voiceRules, last))+len(apply(voiceWords, last)) > 0
}

func withoutNumbering(text string) string {
	for _, re := range numberingTokens {
		text = replace(re, text, with(" "))
	}
	return replace(updatedRe, replace(yearRe, text, with(" ")), with(" "))
}

// known reports that a text names a property of the release.
func known(text string) bool {
	for _, rules := range [][]rule{sourceRules, resolutionRules, uhdRules, versionRules, videoRules, audioRules, voiceRules, voiceWords} {
		if len(apply(rules, text)) > 0 {
			return true
		}
	}
	return false
}

// titleWords are the words of a title in their order, spelled so that Sonarr
// reads them. source and resolution are the ones of this delivery: a title can
// name more when the files say which one it is.
func titleWords(text, source, resolution string) []string {
	text = replace(subsRe, text, with("Subs"))
	if len(apply(resolutionRules, text)) > 0 {
		text = replace(uhdRules[0].re, text, with(" "))
	}
	for _, rules := range [][]rule{sourceRules, resolutionRules, uhdRules, versionRules, videoRules, spellingRules} {
		for _, r := range rules {
			if r.out != "" {
				text = replace(r.re, text, with(r.out))
			}
		}
	}
	var out []string
	for _, w := range split(sourceCodecRe.ReplaceAllString(text, "$1 $2")) {
		other := (isOut(sourceRules, w) && w != source) || (isOut(resolutionRules, w) && w != resolution)
		again := (w == source || w == resolution || w == "Subs") && slices.Contains(out, w)
		if !other && !again {
			out = append(out, w)
		}
	}
	return out
}

func isOut(rules []rule, word string) bool {
	return slices.ContainsFunc(rules, func(r rule) bool { return r.out == word })
}

// split returns the words of a text. Punctuation inside a word stays, because
// "1080p-LQ" and "1+1" mean something else without it.
func split(text string) []string {
	var out []string
	for _, w := range strings.Fields(separators.Replace(text)) {
		w = strings.TrimRight(strings.TrimLeft(w, "._*~"), "._*~-")
		if strings.ContainsFunc(w, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) {
			out = append(out, w)
		}
	}
	return out
}

// afterQuality is the part of a torrent's or file's name from its first
// quality on. An episode's title stands before it, and its words say nothing
// about the release. ok is false, and the name whole, when it has no quality.
func afterQuality(name string) (text string, ok bool) {
	start := len(name)
	for _, rules := range [][]rule{sourceRules, resolutionRules, uhdRules} {
		for _, r := range rules {
			if m := r.re.FindStringSubmatchIndex(name); m != nil {
				start = min(start, m[2])
			}
		}
	}
	if start == len(name) {
		return name, false
	}
	return name[start:], true
}

// extraWords are the words that only the torrent's name, or every file, has
// after its quality, such as the studio in "TEST.S01E01.1080p.rus.Studio".
func extraWords(torrent string, files, present []string, group string) []string {
	var out []string
	add := func(words []string) {
		for _, w := range words {
			same := func(p string) bool { return strings.EqualFold(p, w) }
			if !slices.ContainsFunc(out, same) && !slices.ContainsFunc(present, same) && !strings.EqualFold(w, group) {
				out = append(out, w)
			}
		}
	}
	add(unknownWords(torrent))
	if len(files) > 0 {
		shared := unknownWords(files[0])
		for _, file := range files[1:] {
			words := unknownWords(file)
			shared = slices.DeleteFunc(shared, func(w string) bool { return !slices.Contains(words, w) })
		}
		add(shared)
	}
	return out
}

// unknownWords are the words after a name's quality that no rule knows.
func unknownWords(name string) []string {
	text, ok := afterQuality(name)
	if !ok {
		return nil
	}
	text = groupRe.ReplaceAllString(strings.TrimSpace(text), " ")
	text = withoutNumbering(replace(subsRe, text, with(" ")))
	for _, rules := range [][]rule{sourceRules, resolutionRules, uhdRules, versionRules, videoRules, audioRules, languageRules, voiceRules} {
		for _, r := range rules {
			text = replace(r.re, text, with(" "))
		}
	}
	return slices.DeleteFunc(split(strings.NewReplacer(".", " ", "_", " ").Replace(text)), func(w string) bool {
		return utf8.RuneCountInString(w) < 2 || onlyDigits.MatchString(w) || slices.Contains(notGroup, strings.ToLower(w))
	})
}
