package service

import (
    "context"
    "fmt"
    "strings"
    "time"
    "unicode/utf8"
    "example.com/notes-api/internal/core"
)

type Repository interface {
    Create(context.Context,core.Note)(core.Note,error)
    List(context.Context)([]core.Note,error)
    ByID(context.Context,int64)(core.Note,error)
    Update(context.Context,int64,core.NoteUpdate,time.Time)(core.Note,error)
    Delete(context.Context,int64)error
}

type NoteService struct { repo Repository; now func()time.Time }
func New(r Repository)*NoteService{return &NoteService{repo:r,now:time.Now}}
func valid(title string)bool{return title!="" && utf8.RuneCountInString(title)<=200}
func(s *NoteService)Create(ctx context.Context,in core.NoteCreate)(core.Note,error){
    title:=strings.TrimSpace(in.Title)
    if !valid(title){return core.Note{},fmt.Errorf("%w: title must be 1..200 code points after trim",core.ErrValidation)}
    return s.repo.Create(ctx,core.Note{Title:title,Content:in.Content,CreatedAt:s.now().UTC()})
}
func(s *NoteService)List(ctx context.Context)([]core.Note,error){return s.repo.List(ctx)}
func(s *NoteService)ByID(ctx context.Context,id int64)(core.Note,error){return s.repo.ByID(ctx,id)}
func(s *NoteService)Update(ctx context.Context,id int64,in core.NoteUpdate)(core.Note,error){
    if in.Title==nil && in.Content==nil{return core.Note{},core.ErrValidation}
    if in.Title!=nil{t:=strings.TrimSpace(*in.Title);if !valid(t){return core.Note{},core.ErrValidation};in.Title=&t}
    return s.repo.Update(ctx,id,in,s.now().UTC())
}
func(s *NoteService)Delete(ctx context.Context,id int64)error{return s.repo.Delete(ctx,id)}
