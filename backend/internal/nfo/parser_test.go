package nfo

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	for _, tc := range []struct {
		name     string
		text     string
		release  Tracks
		episodes []Episode
	}{
		{
			name: "MediaInfo reads only audio and subtitle sections",
			text: `General
Language : Japanese
Video
Language : Russian
Audio #1
Language : English
Audio #2
Language : Hungarian
Text #1
Title : Hungarian (Forced)
Language : Hungarian
Forced : No
Text #2
Language : Hungarian
Forced : No
Text #3
Language : English
Menu
Language : German`,
			release: Tracks{
				Audio:     []string{"eng", "hun"},
				Subtitles: []Subtitle{{Language: "hun", Forced: true}, {Language: "hun"}, {Language: "eng"}},
			},
		},
		{
			name: "ASCII-framed headers, language-first rows and lists",
			text: `│ AUDIO │
│ Magyar : AC-3 5.1 │
│ English : DTS-HD MA │
│ SUBTITLES ...... : Hungarian (Forced), Hungarian / ENG / no French │
│ Notes │
│ German text is available separately. │`,
			release: Tracks{
				Audio:     []string{"hun", "eng"},
				Subtitles: []Subtitle{{Language: "hun", Forced: true}, {Language: "hun"}, {Language: "eng"}},
			},
		},
		{
			name: "dotted numbered audio fields in a framed release NFO",
			text: `               *  AUDiO.1.........: Hun AC3 5.1 @  448 Kbps 48 KHz            *
               *  LiNK............: https://example.invalid/?audio=123       *
               *  SOURCE..........: BD                                       *
               *                                                              *
               *  AUDiO.2.........: Eng DTS 5.1 @ 1509 Kbps 48 KHz            *
               *  SOURCE..........: BD                                       *
               *                                                              *
               *  SUBTiTLES.......: Hun Forced/Full, Eng Full/SDH (.srt)     *`,
			release: Tracks{
				Audio:     []string{"hun", "eng"},
				Subtitles: []Subtitle{{Language: "hun"}, {Language: "hun", Forced: true}, {Language: "eng"}},
			},
		},
		{
			name: "episode coverage is kept separate and missing stay unknown",
			text: `Audio : Polish
General
Complete name : Example_Show_S06E01.mkv
Audio
Language : English
Text
Language : Hungarian
Forced : Yes
S06E02
Audio : Hungarian
Subtitle : English
General
Complete name : Example.Show.S06E03-E04.mkv
Audio : German`,
			release: Tracks{Audio: []string{"pol", "ger"}},
			episodes: []Episode{
				{Episode: "S06E01", Tracks: Tracks{Audio: []string{"eng"}, Subtitles: []Subtitle{{Language: "hun", Forced: true}}}},
				{Episode: "S06E02", Tracks: Tracks{Audio: []string{"hun"}, Subtitles: []Subtitle{{Language: "eng"}}}},
			},
		},
		{
			name: "unrelated and non-committal text is not a track claim",
			text: `English and Hungarian are in the plot description.
Language : English
Audio : MULTI
Subtitle : None
Notes
Spanish trailer with English subtitles.`,
		},
		{
			name: "explicit absence ends the compact section",
			text: `Audio: English
Subtitles: None

Hungarian subtitles are available separately online.
Hungarian`,
			release: Tracks{Audio: []string{"eng"}},
		},
		{
			name: "compact section accepts track lists but excludes prose",
			text: `Subtitles
Hungarian subtitles are available separately online.
French subtitles: available separately.
Hungarian: available separately.
English (SDH), German (forced)`,
			release: Tracks{Subtitles: []Subtitle{{Language: "eng"}, {Language: "ger", Forced: true}}},
		},
		{
			name: "non-forced is a track qualifier rather than a negated language",
			text: `Subtitles: Hungarian (Non-forced) / English (forced) / No French
Subtitles
German (not forced)
Polish: non-forced
Text #1
Title: Non-forced
Language: Italian`,
			release: Tracks{Subtitles: []Subtitle{
				{Language: "hun"}, {Language: "eng", Forced: true}, {Language: "ger"},
				{Language: "pol"}, {Language: "ita"},
			}},
		},
		{
			name: "explicit episode heading survives its General section only",
			text: `S01E02
General
Format: Matroska
Audio
Language: English
Text
Language: Hungarian
General
Audio
Language: French
Episode: S01E03
General
Complete name: Example.S01E04.mkv
Audio: Polish`,
			release: Tracks{Audio: []string{"fre"}},
			episodes: []Episode{
				{Episode: "S01E02", Tracks: Tracks{Audio: []string{"eng"}, Subtitles: []Subtitle{{Language: "hun"}}}},
				{Episode: "S01E04", Tracks: Tracks{Audio: []string{"pol"}}},
			},
		},
		{
			name: "samples do not contribute episode or release tracks",
			text: `General
Complete name: Example.S01E02.Sample.mkv
Audio: French
Subtitles: Hungarian
General
Complete name: Example.S01E02.mkv
Audio: English
Example.S01E03.Sample.mkv
General
Format: Matroska
Audio: German
Text
Language: Hungarian
General
Complete name: Example.Sample.mp4
Audio: Polish
Subtitles: Hungarian`,
			episodes: []Episode{
				{Episode: "S01E02", Tracks: Tracks{Audio: []string{"eng"}}},
			},
		},
		{
			name: "compact audio rows stay in their declared section",
			text: `Audio....: Magyar DD 5.1
           English TRUEHD/Atmos 7.1
           German DTS-HD MA 5.1
           Italian AAC source only
Video Source: Example
Language: French
Notes:
Spanish AC3 2.0`,
			release: Tracks{Audio: []string{"hun", "eng", "ger"}},
		},
		{
			name: "decorated Hungarian headings and numbered tracks",
			text: `[color=white][b]Hang 1[/b][/color]
│ Nyelv.....: Magyar │
Hang 2:
│ Nyelv.....: Angol │
│ Feliratok.....: Magyar (SRT + PGS) + forced, Angol (SDH) │
Megjegyzés: A Japán felirat külön letölthető.`,
			release: Tracks{
				Audio: []string{"hun", "eng"},
				Subtitles: []Subtitle{
					{Language: "hun"}, {Language: "hun", Forced: true}, {Language: "eng"},
				},
			},
		},
		{
			name: "bracketed codec lists and additive forced entries in a HyperX NFO",
			text: `The HyperX Proudly Presents:

BeSZERvezve / American Ultra // 2015

American.Ultra.2015.1080p.BluRay.DTS.x264.HuN-HyperX

AV Infos
Video: [x264] High@L4.1, CRF, 1920x1040, 23.976 fps
Audio: [AC3/DTS] HuN 5.1 448, EnG 5.1 1509
Subtitle: [SRT] HuN + Forced, EnG
Chapters: Included

Film Infos
iMDb: http://www.imdb.com/title/tt3316948/
Length: 1:35:42
Size: 11.4 GB
Source: CRiME + DVD`,
			release: Tracks{
				Audio:     []string{"hun", "eng"},
				Subtitles: []Subtitle{{Language: "hun"}, {Language: "hun", Forced: true}, {Language: "eng"}},
			},
		},
		{
			name: "bracketed codec lists pair one codec per compact entry",
			text: `Audio: [AC3/DTS/DTS] HuN 5.1 640, HuN 5.1 768, EnG 5.1 1509
Subtitle: [SRT] HuN + Forced, EnG`,
			release: Tracks{
				Audio:     []string{"hun", "eng"},
				Subtitles: []Subtitle{{Language: "hun"}, {Language: "hun", Forced: true}, {Language: "eng"}},
			},
		},
		{
			name: "boxed columns and plain spaced columns keep their type",
			text: `║ Audio #1 ║ Audio #2 ║
│ Language: Hungarian │ Language: English │
Format: AAC   Format: AAC
Audio 1                  Audio 2
Language: Polish         Language: German
Audio #1    │ Text #1
Language: French │ Language: Japanese
Subtitles
Language: Hungarian │ English
Format: SRT │ SRT
Type: Forced + Full │ Full`,
			release: Tracks{
				Audio:     []string{"hun", "eng", "pol", "ger"},
				Subtitles: []Subtitle{{Language: "hun"}, {Language: "hun", Forced: true}, {Language: "eng"}},
			},
		},
		{
			name: "keep combined subtitle kinds and bind modifiers to the correct language",
			text: `Subtitles: Hungarian forced + full (SRT|PGS), English + forced / #2 / (SRT), German + available separately
           Polish full, forced, French (non-forced)
Notes: Spanish subtitles are available separately.`,
			release: Tracks{Subtitles: []Subtitle{
				{Language: "hun"}, {Language: "hun", Forced: true}, {Language: "eng"}, {Language: "eng", Forced: true},
				{Language: "pol"}, {Language: "pol", Forced: true}, {Language: "fre"},
			}},
		},
		{
			name: "non-bundled or uncertain entries do not become confirmed tracks",
			text: `Language: English
Audio Source: Japanese AAC
Audio: French track may be available later.
Audio: German AC3 only in the source.
Subtitles: English + external download ; Hungarian (planned)
Hungarian : not included
Subtitles: German + ext
Text
Language: English │ Japanese
Type: Full │ None
Notes:
Spanish, Portuguese`,
			release: Tracks{Subtitles: []Subtitle{{Language: "eng"}}},
		},
		{
			name: "compact singular-plural labels and codec-first tables",
			text: `Audio Codec: AC3 | English | 2.0 | 192 kbit
Language(s): English - Hungarian
Subtitle(s): Hungarian [SRT|PGS], English SDH`,
			release: Tracks{
				Audio:     []string{"eng", "hun"},
				Subtitles: []Subtitle{{Language: "hun"}, {Language: "eng"}},
			},
		},
		{
			name: "a language list can omit unrecognized names, but cannot continue into prose",
			text: `Feliratok:
Magyar, Angol, Baszk, Cseh
Spanish, French subtitles are provided on a different site.`,
			release: Tracks{Subtitles: []Subtitle{
				{Language: "hun"}, {Language: "eng"}, {Language: "cze"},
			}},
		},
		{
			name: "checkbox rows require a positive mark or a stated format",
			text: `Subtitles
English Full: [■] provider note
English Forced: [ ] SRT
Hungarian Complete: [SRT]
Hungarian Forced: [x]
German Forced: [ ]
French Forced: [✓] available separately
Italian Forced: [maybe]
Spanish Forced [ ]
`,
			release: Tracks{Subtitles: []Subtitle{
				{Language: "eng"}, {Language: "hun"}, {Language: "hun", Forced: true},
			}},
		},
		{
			name: "Dolby TrueHD is recognized only in an audio track",
			text: `Spanish Dolby TrueHD 7.1
Hang 1: Angol Dolby TrueHD Atmos 7.1
Hang 2: Magyar AC3 5.1
Hang 3: German Dolby TrueHD in the source only
Notes: French Dolby TrueHD is not bundled.`,
			release: Tracks{Audio: []string{"eng", "hun"}},
		},
		{
			name: "release-name lines directly above General scope each episode",
			text: `Audio: Polish

[b]Example.Series.S02E01.1080p.WEB-DL-Group[/b]

---GENERAL----
Size: 4 GB
---AUDIO----
Language: English
---SUBTITLES---
Language: Hungarian, UTF-8
Language: English (Forced), UTF-8
Language: English, UTF-8

====================================

Example.Writer's.Story.S02E02.1080p.WEB-DL-Group
---GENERAL----
---AUDIO----
Language: German
---SUBTITLES---
Language: French
`,
			release: Tracks{Audio: []string{"pol"}},
			episodes: []Episode{
				{
					Episode: "S02E01",
					Tracks: Tracks{
						Audio:     []string{"eng"},
						Subtitles: []Subtitle{{Language: "hun"}, {Language: "eng", Forced: true}, {Language: "eng"}},
					},
				},
				{
					Episode: "S02E02",
					Tracks:  Tracks{Audio: []string{"ger"}, Subtitles: []Subtitle{{Language: "fre"}}},
				},
			},
		},
		{
			name: "episode name must be adjacent and unambiguous and may name a sample",
			text: `Examples refer to S02E01.
General
Audio: English
Example.Series.S02E02-E03.1080p.WEB-DL-Group
General
Subtitle: Hungarian
Example.Series.S02E04.1080p.WEB-DL-Group
Release notes
General
Audio: Polish
Example.Series.S02E07.S02E08.1080p.WEB-DL-Group
General
Audio: Italian
Example.Series.S02E05.Sample.1080p.WEB-DL-Group
General
Audio: French
Example.Series.S02E06.1080p.WEB-DL-Group
General
Complete name: Example.Series.S02E09.mkv
Audio: German`,
			release: Tracks{
				Audio:     []string{"eng", "pol", "ita"},
				Subtitles: []Subtitle{{Language: "hun"}},
			},
			episodes: []Episode{{Episode: "S02E09", Tracks: Tracks{Audio: []string{"ger"}}}},
		},
		{
			name: "subtitle table uses checked cells only when columns are identified",
			text: `Subtitles
Forced │ Full │ SDH
Hun: [■] SRT │ [■] SRT │ [ ] SRT
Eng: [✓] SRT available separately │ [x] SRT │ [ ] SRT
French: [✓] SRT │ [ ] SRT
Text
Spanish: [■] SRT │ [ ] SRT │ [ ] SRT
Text
Language: Italian │ German
Type: [ ] Forced │ [x] Full
`,
			release: Tracks{Subtitles: []Subtitle{
				{Language: "hun", Forced: true}, {Language: "hun"}, {Language: "eng"}, {Language: "ger"},
			}},
		},
		{
			name: "source-only audio qualifiers apply to the preceding track",
			text: `Audio: Hungarian AC3 5.1, French AC3 2.0 / source only, German AAC
English Dolby TrueHD 7.1 / 640 kb/s / not included
Audio: Spanish AAC / not included / Polish DTS
Audio
Language: Italian / source only
`,
			release: Tracks{Audio: []string{"hun", "ger", "pol"}},
		},
		{
			name: "trailing audio languages require recognizable technical fields",
			text: `Audio: Dolby TrueHD 7.1 (English)
Audio: 5.1 640 kb/s Hungarian
Audio: DTS-HD MA 5.1 French
Audio: 48 kHz (Polish)
Audio: DTS commentary translated from German
Audio: source may include Spanish
`,
			release: Tracks{Audio: []string{"eng", "hun", "fre", "pol"}},
		},
		{
			name: "parallel audio cells honor explicit dividers and stop at mixed headers",
			text: `│ Audio #1 │ Audio #2 │
│ Format: AAC │ Language: Hungarian │
│ Language     : English │ Language     : French │
Audio #3: │ Video
Language: German │ Language: Japanese
Audio #1 │ Audio #2
None
Language: Italian │ Language: Spanish
`,
			release: Tracks{Audio: []string{"hun", "eng", "fre"}},
		},
		{
			name: "checkbox rows preserve empty columns and reject partial alignment",
			text: `Subtitles
│ Forced │ Full │ SDH │
English: [x] [SRT|PGS] │ │
│ Hungarian: │ [■] SRT │ │
French: [x] SRT
German: [x] SRT │ [ ]
`,
			release: Tracks{Subtitles: []Subtitle{
				{Language: "eng", Forced: true}, {Language: "hun"},
			}},
		},
		{
			name: "language fields keep qualifiers for each subtitle",
			text: `Text #1
Language: Hungarian (Full + Forced), UTF-8
Text #2
Language: English (Forced) │ French (Full)
Text #3
Language: German │ Italian
Type: Full │ Forced
Text #4
Language: Spanish (Forced) [ ] SRT
Text #5
Language: Polish
Forced: Yes
`,
			release: Tracks{Subtitles: []Subtitle{
				{Language: "hun"}, {Language: "hun", Forced: true}, {Language: "eng", Forced: true},
				{Language: "fre"}, {Language: "ger"}, {Language: "ita", Forced: true}, {Language: "pol", Forced: true},
			}},
		},
		{
			name: "compound episodes stay unassigned and hash dividers preserve valid headings",
			text: `Example.Show.S02E01+E02.1080p.WEB-DL
General
Audio: Hungarian
Example.Show.S02E03.E04.1080p.WEB-DL
General
Audio: English
Example.Show.S02E07+08.1080p.WEB-DL
General
Audio: Polish
Example.Show.S02E05.1080p.WEB-DL
########
General
Audio: German
`,
			release:  Tracks{Audio: []string{"hun", "eng", "pol"}},
			episodes: []Episode{{Episode: "S02E05", Tracks: Tracks{Audio: []string{"ger"}}}},
		},
		{
			name: "compact label variants have explicit track values",
			text: `Audio Format: E-AC-3 (Dolby Digital Plus)
Audio Lang: English
Audio Language[ Hindi ]
Audio........ Hungarian AAC 2.0
Audio | German 6 channels AAC @ 480 kb/s
Subtitles-SRT: Hungarian Full & Forced
Subtitles | English Forced, English SDH, French
Subtitles.....[ Italian.SRT ]
Subtitles: Polish    Forced: No
Audio Source: Japanese
Language: Czech
Notes: Spanish subtitles are available separately
`,
			release: Tracks{
				Audio: []string{"eng", "hin", "hun", "ger"},
				Subtitles: []Subtitle{
					{Language: "hun"}, {Language: "hun", Forced: true},
					{Language: "eng", Forced: true}, {Language: "eng"},
					{Language: "fre"}, {Language: "ita"}, {Language: "pol"},
				},
			},
		},
		{
			name: "BDInfo tables use the language column and stop at new sections",
			text: `DISC INFO:
PLAYLIST REPORT:
VIDEO:
Codec Language Bitrate Description
Presentation Graphics Polish 1.984 kbps
AUDIO:
Codec                         Language        Bitrate    Description
-----                         --------        -------    -----------
DTS-HD Master Audio           English         2515 kbps  5.1 / comparison to Japanese source
Dolby TrueHD/Atmos Audio Hungarian 4301 kbps 7.1.4 / 48 kHz
Dolby Digital Audio French 128 kbps 2.0
Dolby Digital Audio German 128 kbps source only
Unknown row Korean 223 kbps
SUBTITLES:
Codec Language Bitrate Description
Presentation Graphics English 3.5 kbps
Presentation Graphics Hungarian 1.25 kbps (Forced)
Presentation Graphics Hungarian 68.5 kbps
Presentation Graphics Croatian 26.0 kbps
Presentation Graphics German 20.0 kbps external
Notes:
Presentation Graphics Italian 21.0 kbps
`,
			release: Tracks{
				Audio: []string{"eng", "hun", "fre"},
				Subtitles: []Subtitle{
					{Language: "eng"}, {Language: "hun", Forced: true}, {Language: "hun"}, {Language: "hrv"},
				},
			},
		},
		{
			name: "decorated sections and checked audio rows do not infer unchecked tracks",
			text: `██ AUDiO ███ INFORMATiONS ██
Language: English (US)
│ Channels: 2.0 Hungarian │ 5.1 German │
Channels: French
[■] Czech     [ ] [x]
[ ] Italian  [x] [ ]
[x] Polish [only in source]
██ SUBTiTLE ███ INFORMATiONS ██
[■] Hungarian Forced   [PGS]
[ ] English Forced     [ ]
`,
			release: Tracks{
				Audio:     []string{"hun", "ger", "cze", "eng"},
				Subtitles: []Subtitle{{Language: "hun", Forced: true}},
			},
		},
		{
			name: "framed language headers require aligned audio codecs",
			text: `MM       ENG         HUN        MM
MM   Audio Codec: DTSHD 5.1   AC3 2.0     MM
MM   Audio Source: German          MM
MM       Japanese         Polish        MM
MM   Audio Codec: AAC 2.0           MM
MM   Felirat(ok)..........: Magyar teljes, English forced       MM
AA   Subtitles: French               BB
`,
			release: Tracks{
				Audio:     []string{"eng", "hun"},
				Subtitles: []Subtitle{{Language: "hun"}, {Language: "eng", Forced: true}},
			},
		},
		{
			name: "known subtitle entries survive unfamiliar compact annotations",
			text: `Audio: English
Subtitles:
Hun forced + full (SRT), Eng full + SDH + Custom + Variant (SRT)
German, French subtitles may be available separately.
Notes:
Italian text borrowed from source.`,
			release: Tracks{
				Audio: []string{"eng"},
				Subtitles: []Subtitle{
					{Language: "hun"}, {Language: "hun", Forced: true}, {Language: "eng"},
				},
			},
		},
		{
			name: "unchecked audio does not become a continuation track",
			text: `Audio Information
[ ] English AAC 2.0
[x] Hungarian AAC 5.1    [ ] [x]
Audio: [ ] French, [x] German
Language: [ ] Polish
`,
			release: Tracks{Audio: []string{"hun", "ger"}},
		},
		{
			name: "an unconfirmed extensionless heading closes the previous episode",
			text: `Example.Show.S01E01.1080p
General
Audio: English
Example.Show.S01E02.1080p
Audio: Hungarian
Example.Show.S01E03.1080p
General
Audio: German
`,
			release: Tracks{Audio: []string{"hun"}},
			episodes: []Episode{
				{Episode: "S01E01", Tracks: Tracks{Audio: []string{"eng"}}},
				{Episode: "S01E03", Tracks: Tracks{Audio: []string{"ger"}}},
			},
		},
		{
			name: "typed subtitle cells keep aligned neighbors without downgrading flags",
			text: `Subtitles
Language: English │ Hungarian │ German
Type: Forced │ │ None
Text
│ Language: Icelandic │ Polish │ Czech │
│ Type: Full │ Forced │ │
Text
Language: French │ Spanish
Type: Forced
`,
			release: Tracks{Subtitles: []Subtitle{
				{Language: "eng", Forced: true}, {Language: "pol", Forced: true},
			}},
		},
		{
			name: "BDInfo source reports do not contribute tracks and forced only is explicit",
			text: `SUBTITLES:
Codec Language Bitrate Description
Presentation Graphics English 2.0 kbps (Forced only)
SOURCE DISC:
Presentation Graphics German 24.0 kbps
DISC INFO:
General:
Complete name: Example.Source.mkv
SUBTITLES:
Codec Language Bitrate Description
Presentation Graphics Italian 23.0 kbps
RELEASE DISC:
Presentation Graphics French 24.0 kbps
SUBTITLES:
Presentation Graphics Polish 24.0 kbps
Codec Language Bitrate Description
Presentation Graphics Hungarian 27.0 kbps
`,
			release: Tracks{Subtitles: []Subtitle{
				{Language: "eng", Forced: true}, {Language: "hun"},
			}},
		},
		{
			name: "a wrapped subtitle list may share a row with another field",
			text: `▒ Subtitle(s)........:Yes(Hungarian Forced & Full,
▒ Menu...............:None
▒ Subtitle(s)........:Yes(Hungarian Forced & Full,
▒ Chapters...........:None  German Full,
▒ Chapters...........:None  English Full & SDH)
▒ Language: Japanese
Audio Information:
Language: Hungarian English`,
			release: Tracks{
				Audio: []string{"hun", "eng"},
				Subtitles: []Subtitle{
					{Language: "hun"}, {Language: "hun", Forced: true}, {Language: "ger"}, {Language: "eng"},
				},
			},
		},
		{
			name: "an unfinished subtitle list stops before a new track section",
			text: `Subtitles: Yes(Hungarian Full,
  English (SDH),
  German Full,
Audio: Japanese
Language: French
Notes: Italian subtitles later`,
			release: Tracks{
				Audio:     []string{"jpn", "fre"},
				Subtitles: []Subtitle{{Language: "hun"}, {Language: "eng"}, {Language: "ger"}},
			},
		},
		{
			name: "explicit audio language qualifiers preserve the language",
			text: `Audio #1
Language: English (Original)
Audio #2
Language: Hungarian (Dubbed)
Audio Lang: German (Dub)
Audio 3 │ Audio 4
Language: French (Original) │ Language: Spanish (Dubbed)
`,
			release: Tracks{Audio: []string{"eng", "hun", "ger", "fre", "spa"}},
		},
		{
			name: "explicitly included sidecar subtitles are distinct from external downloads",
			text: `Subtitles: Hungarian (external SRT file included in release), English (external SRT available separately)
Text
German Forced: external PGS file included in torrent
French: external SRT file not included in release
Italian: [x] external SRT file included in release notes
Subtitles: Polish (external SRT file included in release) / source only`,
			release: Tracks{Subtitles: []Subtitle{
				{Language: "hun"}, {Language: "ger", Forced: true},
			}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Parse(tc.text)
			want := Summary{Release: tc.release, Episodes: tc.episodes}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("got tracks %+v and episodes %+v; want %+v and %+v", got.Release, got.Episodes, want.Release, want.Episodes)
			}
		})
	}
}
