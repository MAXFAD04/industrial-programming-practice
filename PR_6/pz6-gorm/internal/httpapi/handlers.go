package httpapi

import (
    "encoding/json"
    "errors"
    "io"
    "log"
    "mime"
    "net/http"
    "net/mail"
    "strconv"
    "strings"
    "unicode/utf8"

    "github.com/go-chi/chi/v5"
    "gorm.io/gorm"
    "gorm.io/gorm/clause"
    "example.com/pz6-gorm/internal/models"
)

var errUserNotFound = errors.New("user not found")

type Handlers struct { db *gorm.DB }
func NewHandlers(d *gorm.DB) *Handlers { return &Handlers{db: d} }

func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
    // Liveness only; startup already checks the database connection.
    writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func decodeBody(w http.ResponseWriter, r *http.Request, dst any) bool {
    mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
    if err != nil || mt != "application/json" {
        writeErr(w, http.StatusBadRequest, "Content-Type must be application/json")
        return false
    }
    r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
    dec := json.NewDecoder(r.Body)
    dec.DisallowUnknownFields()
    err = dec.Decode(dst)
    if err == nil {
        var extra any
        err = dec.Decode(&extra)
        if errors.Is(err, io.EOF) { return true }
        if err == nil { err = errors.New("multiple JSON values") }
    }
    var tooLarge *http.MaxBytesError
    if errors.As(err, &tooLarge) { writeErr(w, http.StatusRequestEntityTooLarge, "body exceeds 1 MiB")
    } else { writeErr(w, http.StatusBadRequest, "invalid JSON body") }
    return false
}

type createUserReq struct {
    Name string `json:"name"`
    Email string `json:"email"`
}

func (h *Handlers) CreateUser(w http.ResponseWriter, r *http.Request) {
    var in *createUserReq
    if !decodeBody(w, r, &in) { return }
    if in == nil { writeErr(w, 400, "JSON object is required"); return }
    in.Name, in.Email = strings.TrimSpace(in.Name), strings.ToLower(strings.TrimSpace(in.Email))
    if in.Name == "" || in.Email == "" { writeErr(w, 400, "name and email are required"); return }
    address, err := mail.ParseAddress(in.Email)
    if err != nil || address.Address != in.Email || utf8.RuneCountInString(in.Name) > 100 || utf8.RuneCountInString(in.Email) > 200 {
        writeErr(w, 400, "invalid name or email"); return
    }
    u := models.User{Name: in.Name, Email: in.Email}
    if err := h.db.WithContext(r.Context()).Create(&u).Error; err != nil {
        if errors.Is(err, gorm.ErrDuplicatedKey) { writeErr(w, 409, "email already exists"); return }
        log.Printf("create user: %v", err)
        writeErr(w, 500, "database error"); return
    }
    // Only actual user fields, never nested association placeholders.
    writeJSON(w, http.StatusCreated, u)
}

type createNoteReq struct {
    Title string `json:"title"`
    Content string `json:"content"`
    UserID uint `json:"userId"`
    Tags []string `json:"tags"`
}

func (h *Handlers) CreateNote(w http.ResponseWriter, r *http.Request) {
    var in *createNoteReq
    if !decodeBody(w, r, &in) { return }
    if in == nil { writeErr(w, 400, "JSON object is required"); return }
    in.Title = strings.TrimSpace(in.Title)
    if in.Title == "" || in.UserID == 0 || utf8.RuneCountInString(in.Title) > 200 {
        writeErr(w, 400, "title (1..200) and userId are required"); return
    }
    names := make([]string, 0)
    seen := make(map[string]bool)
    for _, raw := range in.Tags {
        name := strings.TrimSpace(raw)
        if name == "" { continue }
        if utf8.RuneCountInString(name) > 50 { writeErr(w, 400, "tag length exceeds 50"); return }
        if !seen[name] { names = append(names, name); seen[name] = true }
    }
    var note models.Note
    err := h.db.WithContext(r.Context()).Transaction(func(tx *gorm.DB) error {
        var author models.User
        if err := tx.First(&author, "id = ?", in.UserID).Error; err != nil {
            if errors.Is(err, gorm.ErrRecordNotFound) { return errUserNotFound }
            return err
        }
        tags := make([]models.Tag, 0, len(names))
        for _, name := range names {
            t := models.Tag{Name: name}
            // Unique index + ON CONFLICT handles concurrent reuse of a tag.
            if err := tx.Clauses(clause.OnConflict{
                Columns: []clause.Column{{Name: "name"}}, DoNothing: true,
            }).Create(&t).Error; err != nil { return err }
            if err := tx.First(&t, "name = ?", name).Error; err != nil { return err }
            tags = append(tags, t)
        }
        note = models.Note{Title: in.Title, Content: in.Content, UserID: in.UserID, Tags: tags}
        if err := tx.Create(&note).Error; err != nil { return err }
        return tx.Preload("User").Preload("Tags", func(d *gorm.DB) *gorm.DB {
            return d.Order("tags.id ASC")
        }).First(&note, "notes.id = ?", note.ID).Error
    })
    if err != nil {
        if errors.Is(err, errUserNotFound) { writeErr(w, 404, "user not found"); return }
        if errors.Is(err, gorm.ErrForeignKeyViolated) { writeErr(w, 409, "related record changed"); return }
        log.Printf("create note transaction: %v", err)
        writeErr(w, 500, "database error"); return
    }
    if note.Tags == nil { note.Tags = make([]models.Tag, 0) }
    w.Header().Set("Location", "/notes/"+strconv.FormatUint(uint64(note.ID), 10))
    writeJSON(w, http.StatusCreated, note)
}

func (h *Handlers) GetNoteByID(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.ParseUint(chi.URLParam(r, "id"), 10, 63)
    if err != nil || id == 0 { writeErr(w, 400, "bad id"); return }
    var note models.Note
    err = h.db.WithContext(r.Context()).Preload("User").Preload("Tags", func(d *gorm.DB) *gorm.DB {
        return d.Order("tags.id ASC")
    }).First(&note, "notes.id = ?", id).Error
    if err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) { writeErr(w, 404, "note not found"); return }
        log.Printf("get note: %v", err)
        writeErr(w, 500, "database error"); return
    }
    if note.Tags == nil { note.Tags = make([]models.Tag, 0) }
    writeJSON(w, http.StatusOK, note)
}
