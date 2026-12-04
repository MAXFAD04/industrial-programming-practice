package core

import (
    "errors"
    "time"
)

var ErrNotFound = errors.New("note not found")
var ErrValidation = errors.New("invalid note")

type Note struct {
    ID int64 `json:"id" example:"1"`
    Title string `json:"title" example:"Первая заметка"`
    Content string `json:"content" example:"Это тест"`
    CreatedAt time.Time `json:"createdAt" example:"2026-01-01T12:00:00Z"`
    UpdatedAt *time.Time `json:"updatedAt,omitempty" example:"2026-01-01T12:01:00Z"`
}

type NoteCreate struct {
    Title string `json:"title" example:"Новая заметка" minLength:"1" maxLength:"200" binding:"required"`
    Content string `json:"content" example:"Текст заметки"`
}

type NoteUpdate struct {
    Title *string `json:"title,omitempty" example:"Обновлено" maxLength:"200"`
    Content *string `json:"content,omitempty" example:"Новый текст"`
}

type ErrorResponse struct {
    Error string `json:"error" example:"not_found"`
}
