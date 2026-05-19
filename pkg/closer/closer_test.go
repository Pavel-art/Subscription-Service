package closer

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/rs/zerolog"
)

func TestCloser_LIFOOrder(t *testing.T) {
	log := zerolog.Nop()
	c := New(&log)

	var order []string
	c.Add("first", func(context.Context) error {
		order = append(order, "first")
		return nil
	})
	c.Add("second", func(context.Context) error {
		order = append(order, "second")
		return nil
	})

	if err := c.Close(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(order) != 2 || order[0] != "second" || order[1] != "first" {
		t.Fatalf("unexpected order: %v", order)
	}
}

func TestCloser_ContinuesOnError(t *testing.T) {
	log := zerolog.Nop()
	c := New(&log)

	var closed int32
	c.Add("fail", func(context.Context) error {
		return errors.New("boom")
	})
	c.Add("ok", func(context.Context) error {
		atomic.AddInt32(&closed, 1)
		return nil
	})

	err := c.Close(context.Background())
	if err == nil {
		t.Fatal("expected aggregate error")
	}
	if atomic.LoadInt32(&closed) != 1 {
		t.Fatal("second step should still run")
	}
}
