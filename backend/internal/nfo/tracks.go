package nfo

import (
	"regexp"
	"slices"
	"strings"
)

var (
	nfoWords                   = regexp.MustCompile(`[\pL]+`)
	nfoAudioCodec              = regexp.MustCompile(`(?i)^(?:(?:[0-9]\.[0-9](?:\.[0-9])?(?:ch)?|[1-9][0-9]? channels?) +)?(?:(?:e[- ]?)?ac[- ]?3|ddp?|dts(?:hd)?|(?:dolby +)?true[- ]?hd|thd|mlp|aac|flac|opus|l?pcm|atmos|dolby digital)(?:\b|[0-9])`)
	nfoTrackNumber             = regexp.MustCompile(`^#? ?[0-9]{1,2}(?: *\([^)]*\)| +)`)
	nfoParenthesizedAudio      = regexp.MustCompile(`\(([\pL]+)\)\s*([^()│|]*)`)
	nfoAudioBitrate            = regexp.MustCompile(`(?i)\b([km]?(?:bit|b|byte))\s*/\s*s\b`)
	nfoTrailingLanguage        = regexp.MustCompile(`[ \t]+[(\[]?([\pL]+)[)\]]?$`)
	nfoAudioMeasurement        = regexp.MustCompile(`(?i)^[0-9]+(?:\.[0-9]+)?[ \t]*(?:khz|hz|[km]?(?:bit|b|byte)ps|channels?)\b`)
	nfoAudioChannels           = regexp.MustCompile(`^[0-9]\.[0-9](?:[ \t]|$)`)
	nfoAudioTechnicalWord      = regexp.MustCompile(`(?i)^(?:e|ac|eac|ddp?|dts(?:hd)?|true|truehd|thd|hd|ma|hra|es|x|mlp|aac|lc|he|flac|opus|l?pcm|atmos|dolby|digital|plus|channels?|mono|stereo|samples?|hz|khz|bits?|[km]?(?:b|bit|byte)ps)$`)
	nfoLanguageRegion          = regexp.MustCompile(`(?i)\(\s*(?:us|uk|gb|au|br|latin american|latam|canadian|castilian)\s*\)`)
	nfoAudioLanguageQualifiers = regexp.MustCompile(`(?i)\(\s*(?:original|dub|dubbed)\s*\)`)
	nfoIncludedSidecar         = regexp.MustCompile(`(?i)\b(?:external[ \t]+)?(srt|pgs|sup|ass|ssa|subrip|vobsub)[ \t]+(?:sidecar[ \t]+)?file[ \t]+(?:is[ \t]+)?included[ \t]+in[ \t]+(?:the[ \t]+)?(?:release|torrent|pack)[ \t]*(?:$|([)\],;|│║/&+•]))`)
	nfoSingleWord              = regexp.MustCompile(`^[\pL]{3,18}$`)
	nfoUnknownWithFormat       = regexp.MustCompile(`(?i)^\pL{2,18}[ \t]*\((?:srt|pgs|sup|ass|ssa|subrip)\)$`)
	nfoForced                  = regexp.MustCompile(`(?i)\b(?:forced|kényszerített)\b`)
	nfoNotForced               = regexp.MustCompile(`(?i)\b(?:(?:non|not|no)[ -]+forced|unforced|nem[ -]+kényszerített)\b`)
	nfoFull                    = regexp.MustCompile(`(?i)\b(?:full|complete|regular|teljes)\b`)
	nfoUnbundled               = regexp.MustCompile(`(?i)\b(?:no|not|none|non|without|nincs|ext|external|separately|külön|planned|missing|source only|only in (?:the )?source)\b`)
	nfoForcedNote              = regexp.MustCompile(`(?i)\(\s*[[:alnum:]]+-forced\s*\)`)
	nfoInlineForcedFlag        = regexp.MustCompile(`(?i)\bforced[ \t]*:[ \t]*(yes|no|igen|nem)$`)
	nfoUncheckedBox            = regexp.MustCompile(`\[[\s\p{Zs}]*[-□☐]?[\s\p{Zs}]*\]`)
	nfoUncheckedAudioBox       = regexp.MustCompile(`^\[[\s\p{Zs}]*[-□☐]?[\s\p{Zs}]*\]`)
	nfoCheckedBox              = regexp.MustCompile(`(?i)^\[[\s\p{Zs}]*[x■✓✔☑][\s\p{Zs}]*\]`)
	nfoWrappedSubtitleStart    = regexp.MustCompile(`(?i)^(?:yes|igen)[ \t]*\(`)
	nfoPairedSubtitleSuffix    = regexp.MustCompile(`(?i)^(?:none|no|n/a|nincs)[ \t]{2,}(.+)$`)
)

func nfoUnavailable(value string) bool {
	return nfoUnbundled.MatchString(nfoNotForced.ReplaceAllString(value, ""))
}

func nfoMarkedForced(value string) bool {
	return !nfoUnavailable(value) && nfoForced.MatchString(nfoNotForced.ReplaceAllString(value, ""))
}

func nfoBundledSubtitleValue(value string) string {
	return nfoIncludedSidecar.ReplaceAllString(value, "${1}${2}")
}

// Split lists between tracks, not between formats in e.g. "Hungarian [SRT|PGS]".
func nfoValueParts(value string) []string {
	return nfoParts(value, ",;/|│║+&•")
}

func nfoColumns(value string) []string {
	return nfoParts(value, "|│║")
}

func nfoParts(value, separators string) []string {
	depth, start := 0, 0
	var parts []string
	for i, char := range value {
		switch char {
		case '[', '(':
			depth++
		case ']', ')':
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 && strings.ContainsRune(separators, char) {
				parts = append(parts, strings.TrimSpace(value[start:i]))
				start = i + len(string(char))
			}
		}
	}
	return append(parts, strings.TrimSpace(value[start:]))
}

// A named language field can contain multiple names, but not free prose.
func nfoLanguageList(value string) []string {
	var languages []string
	for _, part := range nfoAudioParts(value) {
		if part == "" {
			continue
		}
		names, valid := nfoTrackWords(part)
		if valid {
			for _, language := range names {
				if !slices.Contains(languages, language) {
					languages = append(languages, language)
				}
			}
		}
	}
	return languages
}

func nfoAudioLanguages(value string) []string {
	var languages []string
	value = strings.TrimSpace(value)
	if strings.HasPrefix(value, "(") && !nfoUnavailable(value) {
		for _, field := range nfoParenthesizedAudio.FindAllStringSubmatch(value, -1) {
			if language := nfoLanguage(field[1]); language != "" && nfoAudioCodec.MatchString(strings.TrimSpace(field[2])) {
				languages = append(languages, language)
			}
		}
		if len(languages) != 0 {
			return languages
		}
	}
	for _, part := range nfoAudioParts(value) {
		if part == "" {
			continue
		}
		part = nfoStripAudioCodecPrefix(part)
		if language := nfoAudioLanguageAtEnd(part); language != "" {
			languages = append(languages, language)
			continue
		}
		part = nfoTrackNumber.ReplaceAllString(part, "")
		if names, valid := nfoTrackWords(part); valid && len(names) != 0 {
			languages = append(languages, names...)
			continue
		}
		part = strings.TrimFunc(part, nfoBorder)
		// Compact continuation lines must begin with a known language
		// next to a codec, e.g. "English E-AC-3 5.1", not resemble prose.
		if word := nfoWords.FindString(part); word != "" {
			rest := strings.TrimFunc(strings.TrimPrefix(part, word), nfoBorder)
			if name := nfoLanguage(word); name != "" && nfoAudioCodec.MatchString(rest) {
				languages = append(languages, name)
			}
		}
	}
	return languages
}

// A compact audio entry can carry its codec list in a leading bracket, one
// codec per track, e.g. "[AC3/DTS] HuN 5.1 448, EnG 5.1 1509". The bracket
// only describes the entries that follow; keep the per-track text.
func nfoStripAudioCodecPrefix(part string) string {
	if !strings.HasPrefix(part, "[") {
		return part
	}
	end := strings.IndexByte(part, ']')
	if end < 0 {
		return part
	}
	for _, codec := range strings.Split(part[1:end], "/") {
		if !nfoAudioCodec.MatchString(strings.TrimSpace(codec)) {
			return part
		}
	}
	return strings.TrimSpace(part[end+1:])
}

func nfoAudioParts(value string) []string {
	parts := nfoValueParts(nfoAudioBitrate.ReplaceAllString(value, "${1}ps"))
	lastTrack := -1
	for i, part := range parts {
		if nfoUncheckedAudioBox.MatchString(part) {
			parts[i], lastTrack = "", -1
			continue
		}
		namesLanguage := nfoMentionsLanguage(part)
		if nfoUnavailable(part) {
			// A language-free exclusion qualifies the preceding track, even
			// when codec or bitrate details are split across separators.
			if !namesLanguage && lastTrack >= 0 {
				parts[lastTrack] = ""
			}
			parts[i], lastTrack = "", -1
		} else if namesLanguage {
			lastTrack = i
		}
	}
	return parts
}

func nfoAudioLanguageAtEnd(value string) string {
	match := nfoTrailingLanguage.FindStringSubmatchIndex(value)
	if match == nil {
		return ""
	}
	language := nfoLanguage(value[match[2]:match[3]])
	details := value[:match[0]]
	if language == "" || !(nfoAudioCodec.MatchString(details) || nfoAudioMeasurement.MatchString(details) || nfoAudioChannels.MatchString(details)) {
		return ""
	}
	for _, word := range nfoWords.FindAllString(details, -1) {
		if !nfoAudioTechnicalWord.MatchString(word) {
			return ""
		}
	}
	return language
}

func nfoChannelLanguages(value string) []string {
	var languages []string
	for _, part := range nfoAudioParts(value) {
		if nfoAudioChannels.MatchString(part) || nfoAudioMeasurement.MatchString(part) {
			if language := nfoAudioLanguageAtEnd(part); language != "" {
				languages = append(languages, language)
			}
		}
	}
	return languages
}

func nfoCheckedAudioLanguages(line string) []string {
	if nfoUnavailable(line) {
		return nil
	}
	_, value, _ := strings.Cut(line, "]")
	value = strings.TrimSpace(value)
	if i := strings.IndexByte(value, '['); i >= 0 {
		value = strings.TrimSpace(value[:i])
	}
	return nfoAudioLanguages(value)
}

func nfoTrackWords(value string) (languages []string, valid bool) {
	value = nfoLanguageRegion.ReplaceAllString(value, "")
	value = nfoForcedNote.ReplaceAllString(nfoNotForced.ReplaceAllString(value, ""), "forced")
	for _, word := range nfoWords.FindAllString(value, -1) {
		switch strings.ToLower(word) {
		case "and", "és", "forced", "kényszerített", "full", "complete", "regular", "teljes", "only",
			"sdh", "cc", "srt", "ass", "ssa", "pgs", "sup", "subrip", "vobsub", "sub", "idx", "mkv", "ocr", "embedded", "x", "yes", "igen":
		default:
			language := nfoLanguage(word)
			if language == "" {
				return nil, false
			}
			if !slices.Contains(languages, language) {
				languages = append(languages, language)
			}
		}
	}
	return languages, true
}

func nfoTrackLabel(label string) bool {
	languages, valid := nfoTrackWords(label)
	return valid && len(languages) == 1
}

func nfoSubtitleRow(label, value, raw string, columns []string) []Subtitle {
	if language := nfoLanguage(label); len(columns) != 0 && language != "" {
		rawLabel, rawValue, _ := strings.Cut(raw, ":")
		cells := nfoColumns(rawValue)
		// In a boxed row the final divider closes the frame. Leave every
		// interior cell in place, including an empty last column.
		if len(cells) == len(columns)+1 && strings.ContainsAny(rawLabel, "│║|") && strings.TrimFunc(cells[len(cells)-1], nfoBorder) == "" {
			cells = cells[:len(columns)]
		}
		if len(cells) != len(columns) {
			return nil
		}
		var result []Subtitle
		for i, cell := range cells {
			cell = nfoBundledSubtitleValue(cell)
			if nfoCheckedBox.MatchString(strings.TrimSpace(cell)) && !nfoUnavailable(cell) {
				result = append(result, Subtitle{Language: language, Forced: nfoMarkedForced(columns[i])})
			}
		}
		return result
	}
	value = nfoBundledSubtitleValue(value)
	if nfoUncheckedBox.MatchString(value) || nfoUnavailable(value) {
		return nil
	}
	if names, valid := nfoTrackWords(value); valid && len(names) == 0 {
		return nfoSubtitleList(label+" "+value, false)
	}
	if nfoCheckedBox.MatchString(value) {
		// The mark confirms the track described by the label. A free-form
		// annotation after it may name the source, not another track.
		return nfoSubtitleList(label, false)
	}
	return nil
}

func nfoCheckboxHeaders(value string) []string {
	columns := nfoColumns(value)
	if len(columns) < 2 {
		return nil
	}
	for i, column := range columns {
		column = strings.ToLower(strings.TrimSpace(column))
		switch column {
		case "forced", "full", "complete", "sdh", "cc", "kényszerített", "teljes":
			columns[i] = column
		default:
			return nil
		}
	}
	return columns
}

func nfoSubtitleContinuation(value string) bool {
	known, unknown := 0, false
	for _, part := range nfoValueParts(nfoBundledSubtitleValue(value)) {
		if nfoUnavailable(part) {
			if nfoMentionsLanguage(part) {
				if _, valid := nfoTrackWords(nfoUnbundled.ReplaceAllString(part, "")); !valid {
					return false
				}
			}
			continue
		}
		if languages, valid := nfoTrackWords(part); valid {
			known += len(languages)
		} else {
			// An unfamiliar compact entry can coexist with known tracks.
			// Do not let sentences or detached notes through this check.
			if !nfoSingleWord.MatchString(part) && !nfoUnknownWithFormat.MatchString(part) {
				return false
			}
			unknown = true
		}
	}
	return !unknown || known >= 2
}

// Compact lists may break later qualifiers out of the same language entry,
// e.g. "HUN + forced", or explicitly mark both tracks, "HUN forced + full".
func nfoSubtitleList(value string, defaultForced bool) []Subtitle {
	value = nfoBundledSubtitleValue(value)
	// A compact row can append a boolean flag to an explicit language,
	// for example "Subtitles: English    Forced: No".
	if flag := nfoInlineForcedFlag.FindStringSubmatchIndex(value); flag != nil {
		mark := strings.ToLower(value[flag[2]:flag[3]])
		qualifier := " non-forced"
		if mark == "yes" || mark == "igen" {
			qualifier = " forced"
		}
		value = value[:flag[0]] + qualifier
	}
	var result []Subtitle
	var languages []string
	var full, forced bool
	var languageForced bool
	flush := func() {
		isForced := forced || defaultForced
		for _, language := range languages {
			result = appendNFOSubtitles(result, language, full, isForced)
		}
		languages, full, forced, languageForced = nil, false, false, false
	}
	for _, part := range nfoValueParts(value) {
		names, valid := nfoTrackWords(part)
		if nfoUncheckedBox.MatchString(part) || nfoUnavailable(part) {
			if !nfoMentionsLanguage(part) {
				languages = nil
			}
			flush()
			continue
		}
		if !valid {
			flush()
			continue
		}
		if len(names) != 0 {
			flush()
			languages = names
			languageForced = nfoMarkedForced(part)
		}
		if len(languages) == 1 {
			full = full || nfoFull.MatchString(part) || nfoNotForced.MatchString(part)
			forced = forced || nfoMarkedForced(part)
			// A detached forced marker after a plain language entry names
			// an additional track, "HuN + Forced"; it does not downgrade
			// the plain entry to forced-only.
			if nfoMarkedForced(part) && len(names) == 0 && !languageForced {
				full = true
			}
		} else if len(languages) > 1 && nfoMarkedForced(part) {
			// Do not guess which language a shared modifier describes.
			languages = nil
		}
	}
	flush()
	return result
}

func nfoMentionsLanguage(value string) bool {
	for _, word := range nfoWords.FindAllString(value, -1) {
		if nfoLanguage(word) != "" {
			return true
		}
	}
	return false
}

func appendNFOSubtitles(result []Subtitle, language string, full, forced bool) []Subtitle {
	if full || !forced {
		result = append(result, Subtitle{Language: language})
	}
	if forced {
		result = append(result, Subtitle{Language: language, Forced: true})
	}
	return result
}

func nfoSubtitleColumns(languageRow, typeRow string) ([]Subtitle, bool) {
	languages, types := nfoColumns(languageRow), nfoColumns(typeRow)
	if len(languages) != len(types) {
		return nil, false
	}
	var result []Subtitle
	for i, cell := range languages {
		language := nfoBundledSubtitleValue(cell)
		names, valid := nfoTrackWords(language)
		if !valid || len(names) != 1 || nfoUnavailable(language) {
			continue
		}
		kind := nfoBundledSubtitleValue(types[i])
		if nfoUncheckedBox.MatchString(language) || nfoUncheckedBox.MatchString(kind) || nfoUnavailable(kind) || kind == "" {
			continue
		}
		if names, valid := nfoTrackWords(kind); !valid || len(names) != 0 {
			if len(languages) == 1 {
				return nil, false
			}
			continue
		}
		full := nfoFull.MatchString(language) || nfoNotForced.MatchString(language) || nfoFull.MatchString(kind) || nfoNotForced.MatchString(kind)
		forced := nfoMarkedForced(language) || nfoMarkedForced(kind)
		result = appendNFOSubtitles(result, names[0], full, forced)
	}
	return result, true
}

// Recover trailing empty cells stripped as decoration by nfoField. A boxed
// row has an extra closing divider, which is not itself a cell.
func nfoSubtitleFieldValue(raw, value string) string {
	label, rawValue, ok := strings.Cut(raw, ":")
	if !ok || !strings.ContainsAny(rawValue, "│║|") {
		return value
	}
	cells := nfoColumns(rawValue)
	count := len(cells)
	if strings.ContainsAny(label, "│║|") && strings.TrimFunc(cells[count-1], nfoBorder) == "" {
		count--
	}
	if missing := count - len(nfoColumns(value)); missing > 0 {
		return value + strings.Repeat("|", missing)
	}
	return value
}

type nfoWrappedSubtitles struct {
	text  strings.Builder
	depth int
}

func (list *nfoWrappedSubtitles) append(fragment string) bool {
	if list.text.Len() != 0 {
		list.text.WriteByte(' ')
	}
	for i, char := range fragment {
		switch char {
		case '(':
			list.depth++
		case ')':
			list.depth--
			if list.depth == 0 {
				list.text.WriteString(fragment[:i])
				return true
			}
		}
	}
	list.text.WriteString(fragment)
	return false
}

func (list *nfoWrappedSubtitles) take() []Subtitle {
	subtitles := nfoSubtitleList(list.text.String(), false)
	list.text.Reset()
	list.depth = 0
	return subtitles
}

// Keep list separators at the wrap, even though parsing a field normally
// removes adjacent decoration.
func nfoTrimSubtitleLine(raw string) string {
	return strings.TrimRightFunc(strings.TrimLeftFunc(raw, nfoFieldBorder), func(r rune) bool {
		return nfoFieldBorder(r) && !strings.ContainsRune(",;/+&•", r)
	})
}

func nfoWrappedSubtitleContinuation(raw, label string, hasValue bool) string {
	line := nfoTrimSubtitleLine(raw)
	if hasValue {
		// Some layouts place an empty adjacent field before the wrapped
		// subtitle text. Don't borrow values from notes or a new section.
		kind := nfoSectionKind(label)
		if nfoTrackField(label) || (kind != "" && kind != "chapters") || nfoSourceField.MatchString(label) || slices.Contains(nfoFileLabels, label) {
			return ""
		}
		_, value, _ := strings.Cut(line, ":")
		value = strings.TrimSpace(value)
		cells := nfoPairedSubtitleSuffix.FindStringSubmatch(value)
		if cells == nil {
			return ""
		}
		line = cells[1]
	}
	if nfoSubtitleContinuation(line) {
		return line
	}
	return ""
}
