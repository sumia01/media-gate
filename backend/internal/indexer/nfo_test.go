package indexer

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/sumia01/media-gate/internal/store"
)

func TestParseReleaseNFO(t *testing.T) {
	for _, tc := range []struct {
		name     string
		text     string
		release  NFOTracks
		episodes []NFOEpisode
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
			release: NFOTracks{
				Audio:     []string{"eng", "hun"},
				Subtitles: []NFOSubtitle{{Language: "hun", Forced: true}, {Language: "hun"}, {Language: "eng"}},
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
			release: NFOTracks{
				Audio:     []string{"hun", "eng"},
				Subtitles: []NFOSubtitle{{Language: "hun", Forced: true}, {Language: "hun"}, {Language: "eng"}},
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
			release: NFOTracks{Audio: []string{"pol", "ger"}},
			episodes: []NFOEpisode{
				{Episode: "S06E01", Tracks: NFOTracks{Audio: []string{"eng"}, Subtitles: []NFOSubtitle{{Language: "hun", Forced: true}}}},
				{Episode: "S06E02", Tracks: NFOTracks{Audio: []string{"hun"}, Subtitles: []NFOSubtitle{{Language: "eng"}}}},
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
			release: NFOTracks{Audio: []string{"eng"}},
		},
		{
			name: "compact section accepts track lists but excludes prose",
			text: `Subtitles
Hungarian subtitles are available separately online.
French subtitles: available separately.
Hungarian: available separately.
English (SDH), German (forced)`,
			release: NFOTracks{Subtitles: []NFOSubtitle{{Language: "eng"}, {Language: "ger", Forced: true}}},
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
			release: NFOTracks{Subtitles: []NFOSubtitle{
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
			release: NFOTracks{Audio: []string{"fre"}},
			episodes: []NFOEpisode{
				{Episode: "S01E02", Tracks: NFOTracks{Audio: []string{"eng"}, Subtitles: []NFOSubtitle{{Language: "hun"}}}},
				{Episode: "S01E04", Tracks: NFOTracks{Audio: []string{"pol"}}},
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
			episodes: []NFOEpisode{
				{Episode: "S01E02", Tracks: NFOTracks{Audio: []string{"eng"}}},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := parseReleaseNFO(tc.text)
			want := ReleaseNFO{Text: tc.text, Release: tc.release, Episodes: tc.episodes}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("got tracks %+v and episodes %+v; want %+v and %+v", got.Release, got.Episodes, want.Release, want.Episodes)
			}
		})
	}
}

type nfoTestStore struct {
	store.Store
}

func (nfoTestStore) GetIndexer(id uint) (*store.Indexer, error) {
	return &store.Indexer{ID: id, Enabled: true, DefinitionID: "ncore"}, nil
}

type nfoWaitContext struct {
	context.Context
	waiting chan struct{}
}

func (ctx nfoWaitContext) Done() <-chan struct{} {
	select {
	case ctx.waiting <- struct{}{}:
	default:
	}
	return ctx.Context.Done()
}

func TestGetReleaseNFOCancelsWhileWaitingForEngine(t *testing.T) {
	entry := newEngineEntry(nil)
	if err := entry.gate.Acquire(t.Context(), 1); err != nil {
		t.Fatal(err)
	}
	defer entry.gate.Release(1)
	svc := &Service{store: nfoTestStore{}, engines: map[uint]*engineEntry{1: entry}}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	waiting := make(chan struct{}, 1)
	done := make(chan error, 1)
	go func() {
		_, err := svc.GetReleaseNFO(nfoWaitContext{Context: ctx, waiting: waiting}, 1, "12")
		done <- err
	}()
	select {
	case <-waiting:
	case <-time.After(time.Second):
		t.Fatal("lookup did not start acquiring the engine")
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("waiting lookup returned %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("canceled lookup waited for the active engine operation")
	}
}
