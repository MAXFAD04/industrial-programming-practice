package service

import (
    "context"
    "fmt"
    "strings"
    "time"
    "unicode/utf8"

    "example.com/notes-api/internal/core"
)

// Repository is the port needed by the business layer, not a concrete DB.
type Repository interface {
    Create(context.Context, core.Note) (core.Note, error)
    List(context.Context) ([]core.Note, error)
    ByID(context.Context, int64) (core.Note, error)
    Patch(context.Context, int64, core.PatchNote, time.Time) (core.Note, error)
    Delete(context.Context, int64) error
}

type NoteService struct {
    repo Repository
    now func() time.Time
}

func New(repo Repository, now func() time.Time) *NoteService {
    if now == nil { now = time.Now }
    return &NoteService{repo: repo, now: now}
}

func titleOK(s string) bool { return s != "" && utf8.RuneCountInString(s) <= 200 }

func (s *NoteService) Create(ctx context.Context, in core.CreateNote) (core.Note, error) {
    title := strings.TrimSpace(in.Title)
    if !titleOK(title) { return core.Note{}, fmt.Errorf("%w: title must contain 1..200 code points", core.ErrValidation) }
    return s.repo.Create(ctx, core.Note{Title: title, Content: in.Content, CreatedAt: s.now().UTC()})
}

func (s *NoteService) List(ctx context.Context) ([]core.Note, error) { return s.repo.List(ctx) }
func (s *NoteService) ByID(ctx context.Context, id int64) (core.Note, error) { return s.repo.ByID(ctx, id) }

func (s *NoteService) Patch(ctx context.Context, id int64, in core.PatchNote) (core.Note, error) {
    if in.Title == nil && in.Content == nil { return core.Note{}, fmt.Errorf("%w: no update fields", core.ErrValidation) }
    if in.Title != nil {
        title := strings.TrimSpace(*in.Title)
        if !titleOK(title) { return core.Note{}, fmt.Errorf("%w: title must contain 1..200 code points", core.ErrValidation) }
        in.Title = &title
    }
    return s.repo.Patch(ctx, id, in, s.now().UTC())
}

func (s *NoteService) Delete(ctx context.Context, id int64) error { return s.repo.Delete(ctx, id) }
