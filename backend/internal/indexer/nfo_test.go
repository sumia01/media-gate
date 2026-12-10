package indexer

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sumia01/media-gate/internal/store"
)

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
