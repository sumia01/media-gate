package indexer

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/sumia01/media-gate/internal/fileparse"
	"github.com/sumia01/media-gate/internal/indexer/cardigann"
)

var (
	ErrInvalidNFORequest = errors.New("invalid indexer or torrent ID")
	ErrNFOUnavailable    = cardigann.ErrNFOUnavailable
)

type ReleaseNFO struct {
	Text     string
	Release  NFOTracks
	Episodes []NFOEpisode
}

type NFOEpisode struct {
	Episode string
	Tracks  NFOTracks
}

type NFOTracks struct {
	Audio     []string
	Subtitles []NFOSubtitle
}

type NFOSubtitle struct {
	Language string
	Forced   bool
}

// GetReleaseNFO is a read-only, on-demand lookup for enabled nCore indexers.
func (s *Service) GetReleaseNFO(ctx context.Context, indexerID uint, torrentID string) (ReleaseNFO, error) {
	if indexerID == 0 || !cardigann.ValidNCoreTorrentID(torrentID) {
		return ReleaseNFO{}, ErrInvalidNFORequest
	}
	idx, err := s.store.GetIndexer(indexerID)
	if err != nil {
		return ReleaseNFO{}, err
	}
	if !idx.Enabled || idx.DefinitionID != cardigann.NCoreDefinitionID {
		return ReleaseNFO{}, ErrNFOUnavailable
	}
	entry, err := s.getOrCreateEngine(idx)
	if err != nil {
		return ReleaseNFO{}, err
	}
	if err := entry.gate.Acquire(ctx, 1); err != nil {
		return ReleaseNFO{}, err
	}
	text, err := entry.engine.FetchNCoreNFO(ctx, torrentID)
	entry.gate.Release(1)
	if err != nil {
		return ReleaseNFO{}, err
	}
	return parseReleaseNFO(text), nil
}

var (
	nfoSection        = regexp.MustCompile(`^(audios?(?:[. _-]+(?:lang(?:uages?)?|tracks?|streams?|info(?:rmations?)?))?|hang(?:sáv(?:ok)?)?|text|(?:subs|subtitles?|felirat(?:ok)?)(?:[. _-]+(?:languages?|info(?:rmations?)?|srt|pgs|sup|ass))?|general|video|menu|chapters|image|other|notes|release notes|plot|description)(?: *#? *[0-9]+)?$`)
	nfoLeaderField    = regexp.MustCompile(`^([\pL][\pL\pN #()._-]*?)\.{3,}[ \t]*(\S.*)$`)
	nfoBracketField   = regexp.MustCompile(`^([\pL][\pL\pN #()._-]*?)\s*\[([^][]*)\]$`)
	nfoBlockArt       = regexp.MustCompile(`[▀-▟]+`)
	nfoLetterFrame    = regexp.MustCompile(`^([A-Z]{2,})[ \t]{2,}(.+?)[ \t]{2,}([A-Z]{2,})$`)
	nfoLabelSuffixes  = strings.NewReplacer("(s)", "s", "(ok)", "ok")
	nfoIndentedField  = regexp.MustCompile(`(?i)^(audio|subs|subtitles?) {2,}(\S.*)$`)
	nfoLanguageField  = regexp.MustCompile(`^(?:languages?|nyelv)(?: *#? *[0-9]+)?$`)
	nfoAudioLangField = regexp.MustCompile(`^audios?[. _-]+lang(?:uages?)?(?: *#? *[0-9]+)?$`)
	nfoChannelField   = regexp.MustCompile(`^channels?(?: *#? *[0-9]+)?$`)
	nfoAudioFormat    = regexp.MustCompile(`^(?:audio(?: |[._-])+(?:codec|format|formátum|formatum)|audioformat)$`)
	nfoSourceField    = regexp.MustCompile(`^(?:audio|video|subtitles?|subs)[ ._-]+source$`)
	nfoBBCode         = regexp.MustCompile(`(?i)\[/?(?:b|i|u|color|size|center|font|tt)(?:=[^]\r\n]*)?\]`)
	nfoTableSpace     = regexp.MustCompile(` {3,}|\t+`)
	nfoEpisodeToken   = regexp.MustCompile(`(?i)\bs([0-9]{1,2})e([0-9]{1,3})\b`)
	nfoEpisodeChain   = regexp.MustCompile(`(?i)\bs[0-9]{1,2}e[0-9]{1,3}(?:[.+ /&,-]+e|\+)[0-9]{1,3}\b`)
	nfoEpisodeHeading = regexp.MustCompile(`(?i)^s[0-9]{1,2}e[0-9]{1,3}(?:$|[ ._-])`)
	nfoEpisodeRelease = regexp.MustCompile(`(?i)^[\pL\pN][\pL\pN._+'’-]*[._-]s[0-9]{1,2}e[0-9]{1,3}(?:[._+-][\pL\pN._+'’-]+)?$`)
	nfoAbsent         = regexp.MustCompile(`(?i)^(?:none|no|no (?:subs|subtitles?)|n/?a|not (?:available|included)|nincs)$`)
	nfoFileLabels     = []string{"complete name", "file name", "filename", "file", "episode", "release name", "release"}
)

// parseReleaseNFO reads explicit MediaInfo sections and compact release NFO
// fields. Unrecognized text remains available in the viewer.
func parseReleaseNFO(text string) ReleaseNFO {
	result := ReleaseNFO{Text: text}
	scopes := map[string]*NFOTracks{"": &result.Release}
	var episodeOrder []string
	var episode, section, previousLine string
	var sample, retainScopeOnGeneral bool
	var trackLanguages []string
	var checkboxHeaders []string
	var languageRow string
	var forcedTrack bool
	var parallelAudio, continuing bool
	var bdTable, bdSource bool
	var subtitleList nfoWrappedSubtitles

	tracksForScope := func() *NFOTracks {
		if sample {
			return nil
		}
		tracks := scopes[episode]
		if tracks == nil {
			tracks = &NFOTracks{}
			scopes[episode] = tracks
			episodeOrder = append(episodeOrder, episode)
		}
		return tracks
	}
	addAudio := func(languages []string) {
		if len(languages) == 0 {
			return
		}
		tracks := tracksForScope()
		if tracks == nil {
			return
		}
		for _, language := range languages {
			if !slices.Contains(tracks.Audio, language) {
				tracks.Audio = append(tracks.Audio, language)
			}
		}
	}
	addSubtitles := func(subtitles []NFOSubtitle) {
		if len(subtitles) == 0 {
			return
		}
		tracks := tracksForScope()
		if tracks == nil {
			return
		}
		for _, subtitle := range subtitles {
			if !slices.Contains(tracks.Subtitles, subtitle) {
				tracks.Subtitles = append(tracks.Subtitles, subtitle)
			}
		}
	}
	flush := func() {
		if subtitleList.depth > 0 {
			addSubtitles(subtitleList.take())
		}
		if section == "audio" {
			addAudio(trackLanguages)
		} else if section == "text" {
			// A separate track flag can only be assigned to a single
			// language. Qualifiers in the row itself are parsed per entry.
			addSubtitles(nfoSubtitleList(languageRow, forcedTrack && len(nfoLanguageList(languageRow)) == 1))
		}
		trackLanguages, forcedTrack = nil, false
		languageRow = ""
	}
	addInline := func(value string) bool {
		if section == "audio" {
			languages := nfoAudioLanguages(value)
			addAudio(languages)
			return len(languages) != 0
		}
		subtitles := nfoSubtitleList(value, false)
		addSubtitles(subtitles)
		return len(subtitles) != 0
	}
	startFile := func(name string, beforeGeneral bool) {
		flush()
		episode, section = nfoEpisode(name), ""
		sample = fileparse.IsSampleFile(name)
		retainScopeOnGeneral = beforeGeneral
		parallelAudio, continuing = false, false
		bdTable = false
		checkboxHeaders = nil
	}

	for raw := range strings.SplitSeq(text, "\n") {
		raw = nfoBBCode.ReplaceAllString(raw, "")
		raw = nfoStripLetterFrame(raw)
		line, label, value, hasValue := nfoField(raw)
		scopeLine := strings.TrimFunc(line, nfoBorder)
		if scopeLine == "" {
			continue
		}
		blockHeading := previousLine
		previousLine = scopeLine

		if report := nfoBDReport.FindStringSubmatch(label); report != nil {
			flush()
			section, bdTable, parallelAudio, continuing = "", false, false, false
			checkboxHeaders = nil
			if report[1] != "" {
				bdSource = report[1] == "source"
			}
			continue
		}
		if bdSource {
			continue
		}

		if subtitleList.depth > 0 {
			fragment := nfoWrappedSubtitleContinuation(raw, label, hasValue)
			if fragment != "" && !subtitleList.append(fragment) {
				continue
			}
			addSubtitles(subtitleList.take())
			if fragment != "" && !hasValue {
				continue
			}
		}

		switch {
		case hasValue && slices.Contains(nfoFileLabels, label):
			startFile(value, label == "episode")
			continue
		case !hasValue && (nfoEpisodeHeading.MatchString(scopeLine) || fileparse.IsVideoFile(scopeLine)):
			startFile(scopeLine, true)
			continue
		case !hasValue && nfoEpisodeRelease.MatchString(scopeLine):
			startFile(scopeLine, false)
			// An extensionless name ends the old scope, but only an adjacent
			// General section confirms the new episode for these tracks.
			episode = ""
			continue
		}
		cells := nfoCells(raw)
		if len(cells) > 1 {
			hasHeading, allHeadings, allAudio := false, true, true
			for _, cell := range cells {
				_, heading, _, cellHasValue := nfoField(cell)
				kind := nfoSectionKind(heading)
				isHeading := !cellHasValue && kind != ""
				hasHeading = hasHeading || isHeading
				allHeadings = allHeadings && isHeading
				allAudio = allAudio && kind == "audio"
			}
			boxedHeadings := allHeadings && strings.ContainsAny(raw, "│║|")
			if boxedHeadings || (!hasValue && (allHeadings || (parallelAudio && hasHeading))) {
				flush()
				// Parallel audio columns only need languages. Mixed track
				// columns cannot share a section or a pending track.
				section = ""
				if allAudio {
					section = "audio"
				}
				parallelAudio, continuing, retainScopeOnGeneral = allAudio, false, false
				bdTable = false
				checkboxHeaders = nil
				continue
			}
			if parallelAudio {
				foundLanguage := false
				for _, cell := range cells {
					_, columnLabel, columnValue, hasValue := nfoField(cell)
					if hasValue && nfoLanguageField.MatchString(columnLabel) {
						addAudio(nfoLanguageList(nfoAudioLanguageQualifiers.ReplaceAllString(columnValue, "")))
						foundLanguage = true
					}
				}
				if foundLanguage {
					continue
				}
			}
		}

		if kind := nfoSectionKind(label); kind != "" {
			flush()
			if kind == "general" && !retainScopeOnGeneral {
				episode, sample = "", false
				// Some dumps head each General block with an extensionless
				// release name. Do not use episode mentions from other lines.
				if nfoEpisodeRelease.MatchString(blockHeading) {
					episode = nfoEpisode(blockHeading)
					sample = fileparse.IsSampleFile(blockHeading)
				}
			}
			section = kind
			if kind != "audio" && kind != "text" {
				section = ""
			}
			retainScopeOnGeneral, parallelAudio, continuing = false, false, false
			bdTable = false
			checkboxHeaders = nil
			switch {
			case nfoAbsent.MatchString(strings.TrimFunc(value, nfoBorder)):
				section = ""
			case section == "text" && nfoWrappedSubtitleStart.MatchString(value):
				if _, rawValue, ok := strings.Cut(raw, ":"); ok {
					value = nfoTrimSubtitleLine(rawValue)
				}
				fragment := nfoWrappedSubtitleStart.ReplaceAllString(value, "")
				subtitleList.depth = 1
				if subtitleList.append(fragment) {
					addSubtitles(subtitleList.take())
				}
			case section != "":
				if nfoAudioLangField.MatchString(label) {
					value = nfoAudioLanguageQualifiers.ReplaceAllString(value, "")
				}
				addInline(value)
				continuing = true
			}
			continue
		}
		if nfoAudioFormat.MatchString(label) && nfoAudioCodec.MatchString(value) {
			flush()
			section, parallelAudio, continuing = "audio", false, false
			bdTable = false
			addAudio(nfoAudioHeaderLanguages(blockHeading, value))
			addAudio(nfoAudioLanguages(value))
			continue
		}
		if nfoSourceField.MatchString(label) {
			flush()
			section, parallelAudio, continuing = "", false, false
			bdTable = false
			continue
		}
		if section == "" {
			continue
		}
		if nfoAbsent.MatchString(scopeLine) {
			flush()
			section = ""
			parallelAudio, continuing = false, false
			bdTable = false
			checkboxHeaders = nil
			continue
		}

		if nfoBDHeader.MatchString(scopeLine) {
			flush()
			bdTable = true
			continue
		}
		if bdTable {
			// Only the codec and language columns describe tracks. A language
			// elsewhere in the description must not become a new track.
			audio, subtitles := nfoBDTracks(scopeLine, section)
			addAudio(audio)
			addSubtitles(subtitles)
			continue
		}

		switch {
		case nfoLanguageField.MatchString(label):
			if len(trackLanguages) != 0 || languageRow != "" {
				flush()
			}
			if section == "audio" {
				trackLanguages = nfoAudioLanguages(nfoAudioLanguageQualifiers.ReplaceAllString(value, ""))
			} else {
				languageRow = nfoSubtitleFieldValue(raw, value)
			}
			continuing = false
		case section == "audio" && nfoChannelField.MatchString(label):
			addAudio(nfoChannelLanguages(value))
		case label == "forced":
			forcedTrack = forcedTrack || strings.EqualFold(value, "yes") || strings.EqualFold(value, "igen")
		case label == "title":
			forcedTrack = forcedTrack || nfoMarkedForced(value)
		case section == "text" && (label == "type" || label == "típus"):
			types := nfoSubtitleFieldValue(raw, value)
			subtitles, matched := nfoSubtitleColumns(languageRow, types)
			if matched {
				addSubtitles(subtitles)
			}
			// An explicit but misaligned table does not confirm untyped
			// tracks. Keep the fallback for a plain single-track field.
			if matched || len(nfoColumns(languageRow)) > 1 || len(nfoColumns(types)) > 1 {
				trackLanguages, languageRow, forcedTrack = nil, "", false
			}
		default:
			// Language-labelled rows are explicit. Otherwise require a
			// contiguous list and stop at the first non-track row.
			if hasValue && nfoTrackLabel(label) {
				if section == "audio" {
					if !nfoUnavailable(value) {
						addAudio(nfoAudioLanguages(label + " " + value))
					}
				} else {
					addSubtitles(nfoSubtitleRow(label, value, raw, checkboxHeaders))
				}
			} else if !hasValue {
				if section == "audio" {
					switch {
					case nfoUncheckedAudioBox.MatchString(line):
						continue
					case nfoCheckedBox.MatchString(line):
						addAudio(nfoCheckedAudioLanguages(line))
					case continuing || nfoTrackNumber.MatchString(line):
						continuing = addInline(line)
					}
				} else if section == "text" {
					if headers := nfoCheckboxHeaders(line); headers != nil {
						checkboxHeaders = headers
					} else if nfoSubtitleContinuation(line) {
						addSubtitles(nfoSubtitleList(line, false))
					}
				}
			}
		}
	}
	flush()
	for _, ep := range episodeOrder {
		result.Episodes = append(result.Episodes, NFOEpisode{Episode: ep, Tracks: *scopes[ep]})
	}
	return result
}

func nfoBorder(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsNumber(r)
}

func nfoFieldBorder(r rune) bool {
	return nfoBorder(r) && !strings.ContainsRune("()[]#", r)
}

func nfoField(raw string) (line, label, value string, hasValue bool) {
	// Parentheses and brackets inside track values are meaningful even at
	// a line boundary. Strip them separately when normalizing a field label.
	line = strings.TrimFunc(raw, nfoFieldBorder)
	label, value, hasValue = strings.Cut(line, ":")
	if !hasValue {
		if key, val, ok := nfoImplicitField(line); ok {
			return line, key, val, true
		}
	}
	return line, nfoNormalizeLabel(label), strings.TrimSpace(value), hasValue
}

func nfoNormalizeLabel(label string) string {
	label = nfoLabelSuffixes.Replace(strings.ToLower(label))
	label = nfoBlockArt.ReplaceAllString(label, " ")
	return strings.Join(strings.Fields(strings.TrimFunc(label, nfoBorder)), " ")
}

func nfoStripLetterFrame(raw string) string {
	frame := nfoLetterFrame.FindStringSubmatch(strings.TrimSpace(raw))
	if frame != nil && frame[1] == frame[3] && strings.Trim(frame[1], frame[1][:1]) == "" {
		return frame[2]
	}
	return raw
}

func nfoImplicitField(line string) (string, string, bool) {
	if field := nfoBracketField.FindStringSubmatch(line); field != nil {
		if label := nfoNormalizeLabel(field[1]); nfoTrackField(label) {
			return label, strings.TrimSpace(field[2]), true
		}
	}
	if field := nfoLeaderField.FindStringSubmatch(line); field != nil {
		if label := nfoNormalizeLabel(field[1]); nfoTrackField(label) {
			return label, strings.TrimSpace(field[2]), true
		}
	}
	if cells := nfoColumns(line); len(cells) > 1 {
		switch label := nfoNormalizeLabel(cells[0]); label {
		case "audio", "hang", "subs", "subtitle", "subtitles", "felirat", "feliratok":
			next := nfoNormalizeLabel(cells[1])
			if nfoSectionKind(next) == "" {
				return label, strings.Join(cells[1:], " | "), true
			}
		}
	}
	if field := nfoIndentedField.FindStringSubmatch(line); field != nil {
		return nfoNormalizeLabel(field[1]), strings.TrimSpace(field[2]), true
	}
	return "", "", false
}

func nfoTrackField(label string) bool {
	kind := nfoSectionKind(label)
	return kind == "audio" || kind == "text" || nfoLanguageField.MatchString(label)
}

func nfoSectionKind(label string) string {
	heading := nfoSection.FindStringSubmatch(label)
	if heading == nil {
		return ""
	}
	switch {
	case strings.HasPrefix(heading[1], "audio"), strings.HasPrefix(heading[1], "hang"):
		return "audio"
	case heading[1] == "text", strings.HasPrefix(heading[1], "subs"), strings.HasPrefix(heading[1], "subtitle"), strings.HasPrefix(heading[1], "felirat"):
		return "text"
	default:
		return heading[1]
	}
}

func nfoCells(raw string) []string {
	var cells []string
	for _, part := range nfoSplitCells(raw) {
		if strings.TrimFunc(part, nfoBorder) != "" {
			cells = append(cells, strings.TrimFunc(part, nfoFieldBorder))
		}
	}
	return cells
}

func nfoSplitCells(raw string) []string {
	if strings.ContainsAny(raw, "│║|") {
		return nfoColumns(raw)
	}
	return nfoTableSpace.Split(strings.TrimSpace(raw), -1)
}

func nfoAudioHeaderLanguages(heading, value string) []string {
	languages, codecs := nfoSplitCells(heading), nfoSplitCells(value)
	if len(languages) < 2 || len(languages) != len(codecs) {
		return nil
	}
	for i, name := range languages {
		language := nfoLanguage(name)
		if language == "" || !nfoAudioCodec.MatchString(codecs[i]) || nfoUnavailable(codecs[i]) {
			return nil
		}
		languages[i] = language
	}
	return languages
}

func nfoEpisode(value string) string {
	value = strings.ReplaceAll(value, "_", " ")
	matches := nfoEpisodeToken.FindAllStringSubmatch(value, 2)
	if len(matches) != 1 || nfoEpisodeChain.MatchString(value) || fileparse.ParseTorrentSeasonEpisode(value).EpisodeEnd != nil {
		return ""
	}
	season, _ := strconv.Atoi(matches[0][1])
	episode, _ := strconv.Atoi(matches[0][2])
	return fmt.Sprintf("S%02dE%02d", season, episode)
}

func nfoLanguage(word string) string {
	switch strings.ToLower(word) {
	case "en", "angol":
		return "eng"
	case "hu":
		return "hun"
	case "de", "német":
		return "ger"
	case "es", "spanyol", "castilian", "castellano":
		return "spa"
	case "fr", "francia":
		return "fre"
	case "it", "olasz":
		return "ita"
	case "cs", "cseh":
		return "cze"
	case "ja", "japán":
		return "jpn"
	case "pl", "lengyel":
		return "pol"
	case "ru", "orosz":
		return "rus"
	case "da", "dán":
		return "dan"
	case "fi", "finn":
		return "fin"
	case "norvég":
		return "nor"
	case "sv", "svéd":
		return "swe"
	case "pt", "portugál":
		return "por"
	case "slovak", "slk", "slo", "szlovák":
		return "slk"
	case "ukrainian", "ukr":
		return "ukr"
	case "hebrew", "heb":
		return "heb"
	case "bg", "bul", "bulgarian":
		return "bul"
	case "hr", "hrv", "croatian":
		return "hrv"
	case "el", "ell", "gre", "greek":
		return "ell"
	case "ro", "romanian":
		return "rum"
	case "sr", "srp", "serbian":
		return "srp"
	case "sl", "slv", "slovenian", "slovene":
		return "slv"
	case "tr", "turkish":
		return "tur"
	case "ko", "korean":
		return "kor"
	case "zh", "chinese":
		return "chi"
	case "th", "tha", "thai":
		return "tha"
	}
	languages := fileparse.ParseLanguages(word)
	if len(languages) == 1 && languages[0] != "multi" {
		return languages[0]
	}
	return ""
}
