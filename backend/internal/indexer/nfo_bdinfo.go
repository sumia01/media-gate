package indexer

import (
	"regexp"
	"strings"
)

var (
	nfoBDHeader    = regexp.MustCompile(`(?i)^codec[ \t]+language[ \t]+bitrate(?:[ \t]+description)?$`)
	nfoBDReport    = regexp.MustCompile(`^(?:(source|release|target|output) (?:disc|playlist|report)(?: (?:info|report))?|disc info|playlist report)$`)
	nfoBDTrack     = regexp.MustCompile(`(?i)^(.+?)[ \t]+[0-9]+(?:[.,][0-9]+)?[ \t]*(?:kbps|kb/s)\b(.*)$`)
	nfoBDAudio     = regexp.MustCompile(`(?i)^(?:dolby(?:[ \t]+[a-z0-9+ /-]+)?|dts(?:-hd)?(?:[ \t]+[a-z0-9+ /-]+)?|l?pcm|mpeg(?:-[0-9]+)?|aac|flac)[ \t]+audio[ \t]+`)
	nfoBDSubtitles = regexp.MustCompile(`(?i)^presentation[ \t]+graphics[ \t]+`)
)

func nfoBDTracks(line, section string) ([]string, []NFOSubtitle) {
	row := nfoBDTrack.FindStringSubmatch(line)
	if row == nil || nfoUnavailable(row[2]) {
		return nil, nil
	}
	switch section {
	case "audio":
		language := nfoBDAudio.ReplaceAllString(row[1], "")
		if language != row[1] {
			return nfoLanguageList(language), nil
		}
	case "text":
		language := nfoBDSubtitles.ReplaceAllString(row[1], "")
		if language == row[1] {
			break
		}
		description := strings.TrimSpace(row[2])
		// Do not infer full or forced from the bitrate. Accept a separate
		// qualifier only when the description explicitly states it.
		switch strings.ToLower(strings.Trim(description, "()[] ")) {
		case "forced", "forced only", "full", "sdh":
			language += " " + description
		}
		return nil, nfoSubtitleList(language, false)
	}
	return nil, nil
}
