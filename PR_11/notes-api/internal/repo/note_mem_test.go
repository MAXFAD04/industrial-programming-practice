package repo

import (
	"context"
	"errors"
	"example.com/notes-api/internal/core"
	"sync"
	"testing"
	"time"
)

func TestConcurrentCreateAndCopy(t *testing.T) {
	r := NewNoteRepoMem()
	ctx := context.Background()
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := r.Create(ctx, core.Note{Title: "X", CreatedAt: time.Now()}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	list, err := r.List(ctx)
	if err != nil || len(list) != 64 {
		t.Fatal("concurrent create lost notes")
	}
	for i, n := range list {
		if n.ID != int64(i+1) {
			t.Fatal("ids are not unique and sorted")
		}
	}
	title := "Updated"
	got, err := r.Patch(ctx, 1, core.PatchNote{Title: &title}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	*got.UpdatedAt = time.Time{}
	fresh, err := r.ByID(ctx, 1)
	if err != nil || fresh.UpdatedAt.IsZero() {
		t.Fatal("caller modified stored time through alias")
	}
}
func TestCancelledContext(t *testing.T) {
	r := NewNoteRepoMem()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := r.Create(ctx, core.Note{Title: "X"}); !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation ignored")
	}
}
