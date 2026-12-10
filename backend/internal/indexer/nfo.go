package indexer

import (
	"context"
	"errors"

	"github.com/sumia01/media-gate/internal/indexer/cardigann"
	"github.com/sumia01/media-gate/internal/nfo"
)

var (
	ErrInvalidNFORequest = errors.New("invalid indexer or torrent ID")
	ErrNFOUnavailable    = cardigann.ErrNFOUnavailable
)

type ReleaseNFO struct {
	Text    string
	Summary nfo.Summary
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
	return ReleaseNFO{Text: text, Summary: nfo.Parse(text)}, nil
}
