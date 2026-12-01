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
	nfoSection        = regexp.MustCompile(`^(audio(?: languages?)?|text|subs|subtitles?(?: languages?)?|general|video|menu|chapters|image|other|notes)(?: *#? *[0-9]+)?$`)
	nfoWords          = regexp.MustCompile(`[\pL]+`)
	nfoEpisodeToken   = regexp.MustCompile(`(?i)\bs([0-9]{1,2})e([0-9]{1,3})\b`)
	nfoEpisodeHeading = regexp.MustCompile(`(?i)^s[0-9]{1,2}e[0-9]{1,3}(?:$|[ ._-])`)
	nfoForced         = regexp.MustCompile(`(?i)\b(?:forced|kényszerített)\b`)
	nfoNotForced      = regexp.MustCompile(`(?i)\b(?:(?:non|not|no)[ -]+forced|unforced|nem[ -]+kényszerített)\b`)
	nfoNegation       = regexp.MustCompile(`(?i)\b(?:no|not|none|non|without|nincs)\b`)
	nfoAbsent         = regexp.MustCompile(`(?i)^(?:none|no|no (?:subs|subtitles?)|n/?a|not (?:available|included)|nincs)$`)
	nfoSeparate       = regexp.MustCompile(`(?i)\b(?:available|download(?:ed)?) separately\b`)
	nfoFileLabels     = []string{"complete name", "file name", "filename", "file", "episode", "release name", "release"}
)

// parseReleaseNFO reads explicit MediaInfo sections and compact release NFO
// fields. Unrecognized text remains available in the viewer.
func parseReleaseNFO(text string) ReleaseNFO {
	result := ReleaseNFO{Text: text}
	scopes := map[string]*NFOTracks{"": &result.Release}
	var episodeOrder []string
	var episode, section string
	var sample, retainScopeOnGeneral bool
	var trackLanguages []string
	var forcedTrack bool

	add := func(languages []string, forced bool) {
		if len(languages) == 0 || sample {
			return
		}
		tracks := scopes[episode]
		if tracks == nil {
			tracks = &NFOTracks{}
			scopes[episode] = tracks
			episodeOrder = append(episodeOrder, episode)
		}
		for _, language := range languages {
			if section == "audio" {
				if !slices.Contains(tracks.Audio, language) {
					tracks.Audio = append(tracks.Audio, language)
				}
			} else {
				subtitle := NFOSubtitle{Language: language, Forced: forced}
				if !slices.Contains(tracks.Subtitles, subtitle) {
					tracks.Subtitles = append(tracks.Subtitles, subtitle)
				}
			}
		}
	}
	flush := func() {
		add(trackLanguages, forcedTrack)
		trackLanguages, forcedTrack = nil, false
	}
	addInline := func(value string) {
		for _, part := range strings.FieldsFunc(value, func(r rune) bool { return strings.ContainsRune(",;|/+&•", r) }) {
			part = nfoNotForced.ReplaceAllString(part, "")
			if nfoNegation.MatchString(part) || (section == "text" && nfoSeparate.MatchString(part)) {
				continue
			}
			languages := nfoLanguages(part)
			forced := section == "text" && len(languages) == 1 && nfoForced.MatchString(part)
			add(languages, forced)
		}
	}
	startFile := func(name string, beforeGeneral bool) {
		flush()
		episode, section = nfoEpisode(name), ""
		sample = fileparse.IsSampleFile(name)
		retainScopeOnGeneral = beforeGeneral
	}

	for raw := range strings.SplitSeq(text, "\n") {
		line := strings.TrimFunc(raw, nfoBorder)
		label, value, hasValue := strings.Cut(line, ":")
		label = strings.ToLower(strings.Join(strings.Fields(strings.TrimFunc(label, nfoBorder)), " "))
		value = strings.TrimSpace(value)

		switch {
		case hasValue && slices.Contains(nfoFileLabels, label):
			startFile(value, label == "episode")
			continue
		case !hasValue && (nfoEpisodeHeading.MatchString(line) || fileparse.IsVideoFile(line)):
			startFile(line, true)
			continue
		}

		if heading := nfoSection.FindStringSubmatch(label); heading != nil {
			flush()
			switch {
			case heading[1] == "general":
				if !retainScopeOnGeneral {
					episode, sample = "", false
				}
				section = ""
			case strings.HasPrefix(heading[1], "audio"):
				section = "audio"
			case heading[1] == "text" || heading[1] == "subs" || strings.HasPrefix(heading[1], "subtitle"):
				section = "text"
			default:
				section = ""
			}
			retainScopeOnGeneral = false
			if nfoAbsent.MatchString(strings.TrimFunc(value, nfoBorder)) {
				section = ""
			} else if section != "" && hasValue {
				addInline(value)
			}
			continue
		}
		if section == "" {
			continue
		}
		if nfoAbsent.MatchString(line) {
			flush()
			section = ""
			continue
		}

		switch label {
		case "language":
			if len(trackLanguages) != 0 {
				flush()
			}
			trackLanguages = nfoLanguages(value)
		case "forced":
			forcedTrack = forcedTrack || strings.EqualFold(value, "yes")
		case "title":
			forcedTrack = forcedTrack || nfoMarkedForced(value)
		default:
			// Compact NFOs use language labels and bare lists; skip prose.
			if hasValue && isNFOTrackList(label) && !(section == "text" && nfoSeparate.MatchString(value)) {
				forced := section == "text" && (nfoMarkedForced(label) || nfoMarkedForced(value))
				add(nfoLanguages(label), forced)
			} else if !hasValue && isNFOTrackList(line) {
				addInline(line)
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

func nfoMarkedForced(value string) bool {
	value = nfoNotForced.ReplaceAllString(value, "")
	return nfoForced.MatchString(value) && !nfoNegation.MatchString(value)
}

func isNFOTrackList(value string) bool {
	hasLanguage := false
	for _, word := range nfoWords.FindAllString(nfoNotForced.ReplaceAllString(value, ""), -1) {
		switch strings.ToLower(word) {
		case "and", "forced", "kényszerített", "full", "sdh", "cc", "srt", "ass", "pgs", "vobsub":
		default:
			if nfoLanguage(word) == "" {
				return false
			}
			hasLanguage = true
		}
	}
	return hasLanguage
}

func nfoEpisode(value string) string {
	value = strings.ReplaceAll(value, "_", " ")
	matches := nfoEpisodeToken.FindAllStringSubmatch(value, 2)
	if len(matches) != 1 || fileparse.ParseTorrentSeasonEpisode(value).EpisodeEnd != nil {
		return ""
	}
	season, _ := strconv.Atoi(matches[0][1])
	episode, _ := strconv.Atoi(matches[0][2])
	return fmt.Sprintf("S%02dE%02d", season, episode)
}

func nfoLanguages(value string) []string {
	var languages []string
	for _, word := range nfoWords.FindAllString(value, -1) {
		if language := nfoLanguage(word); language != "" && !slices.Contains(languages, language) {
			languages = append(languages, language)
		}
	}
	return languages
}

func nfoLanguage(word string) string {
	switch strings.ToLower(word) {
	case "en", "angol":
		return "eng"
	case "hu":
		return "hun"
	case "slovak", "slk", "slo":
		return "slk"
	case "ukrainian", "ukr":
		return "ukr"
	case "hebrew", "heb":
		return "heb"
	}
	languages := fileparse.ParseLanguages(word)
	if len(languages) == 1 && languages[0] != "multi" {
		return languages[0]
	}
	return ""
}
