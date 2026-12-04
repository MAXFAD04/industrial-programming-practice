package repo

import (
    "context"
    "sort"
    "sync"
    "time"

    "example.com/notes-api/internal/core"
)

type NoteRepoMem struct {
    mu sync.RWMutex
    notes map[int64]core.Note
    next int64
}

func NewNoteRepoMem() *NoteRepoMem { return &NoteRepoMem{notes: make(map[int64]core.Note)} }

func clone(n core.Note) core.Note {
    if n.UpdatedAt != nil { t := *n.UpdatedAt; n.UpdatedAt = &t }
    return n
}

func (r *NoteRepoMem) Create(ctx context.Context, n core.Note) (core.Note, error) {
    r.mu.Lock(); defer r.mu.Unlock()
    if err := ctx.Err(); err != nil { return core.Note{}, err }
    r.next++
    n.ID = r.next
    r.notes[n.ID] = clone(n)
    return clone(n), nil
}

func (r *NoteRepoMem) List(ctx context.Context) ([]core.Note, error) {
    r.mu.RLock(); defer r.mu.RUnlock()
    if err := ctx.Err(); err != nil { return nil, err }
    items := make([]core.Note, 0, len(r.notes))
    for _, n := range r.notes { items = append(items, clone(n)) }
    sort.Slice(items, func(i,j int) bool { return items[i].ID < items[j].ID })
    return items, nil
}

func (r *NoteRepoMem) ByID(ctx context.Context, id int64) (core.Note, error) {
    r.mu.RLock(); defer r.mu.RUnlock()
    if err := ctx.Err(); err != nil { return core.Note{}, err }
    n, ok := r.notes[id]
    if !ok { return core.Note{}, core.ErrNotFound }
    return clone(n), nil
}

func (r *NoteRepoMem) Patch(ctx context.Context, id int64, in core.PatchNote, now time.Time) (core.Note, error) {
    r.mu.Lock(); defer r.mu.Unlock()
    if err := ctx.Err(); err != nil { return core.Note{}, err }
    n, ok := r.notes[id]
    if !ok { return core.Note{}, core.ErrNotFound }
    if in.Title != nil { n.Title = *in.Title }
    if in.Content != nil { n.Content = *in.Content }
    n.UpdatedAt = &now
    r.notes[id] = clone(n)
    return clone(n), nil
}

func (r *NoteRepoMem) Delete(ctx context.Context, id int64) error {
    r.mu.Lock(); defer r.mu.Unlock()
    if err := ctx.Err(); err != nil { return err }
    if _, ok := r.notes[id]; !ok { return core.ErrNotFound }
    delete(r.notes, id)
    return nil
}
