package core

import (
    "errors"
    "time"
)

var (
    ErrNotFound = errors.New("note not found")
    ErrValidation = errors.New("invalid note")
)

type Note struct {
    ID int64 `json:"id"`
    Title string `json:"title"`
    Content string `json:"content"`
    CreatedAt time.Time `json:"createdAt"`
    UpdatedAt *time.Time `json:"updatedAt,omitempty"`
}

type CreateNote struct {
    Title string `json:"title"`
    Content string `json:"content"`
}

type PatchNote struct {
    Title *string `json:"title"`
    Content *string `json:"content"`
}
