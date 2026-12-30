package worker

import (
	"sync"
	"testing"
	"time"
)

func TestRepeatedPanicAfterServeReturns(t *testing.T) {
	t.Cleanup(func() {
		shutdown = make(chan struct{})
		shutdownOnce = sync.Once{}
	})
	done := make(chan struct{})
	go func() {
		Serve()
		close(done)
	}()

	stop := func() {
		t.Helper()
		returned := make(chan struct{})
		go func() {
			Panic()
			close(returned)
		}()
		select {
		case <-returned:
		case <-time.After(2 * time.Second):
			t.Fatal("Panic blocked waiting for a receiver")
		}
	}

	stop()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Serve did not stop")
	}
	stop()
	stop()
}
