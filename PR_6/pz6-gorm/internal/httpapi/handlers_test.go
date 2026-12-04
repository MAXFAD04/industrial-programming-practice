package httpapi

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
    "net/http/httptest"
    "os"
    "testing"
    "time"

    "gorm.io/gorm"
    dbconn "example.com/pz6-gorm/internal/db"
    "example.com/pz6-gorm/internal/models"
)

func req(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
    t.Helper()
    data, err := json.Marshal(body)
    if err != nil { t.Fatal(err) }
    r := httptest.NewRequest(method, path, bytes.NewReader(data))
    if body != nil { r.Header.Set("Content-Type", "application/json") }
    w := httptest.NewRecorder()
    h.ServeHTTP(w, r)
    return w
}
func wantCode(t *testing.T, w *httptest.ResponseRecorder, code int) {
    t.Helper()
    if w.Code != code { t.Fatalf("want %d got %d: %s", code, w.Code, w.Body.String()) }
}

func TestHealthAndValidation(t *testing.T) {
    h := BuildRouter(nil) // These paths must not query the database.
    wantCode(t, req(t,h,"GET","/health",nil),200)
    wantCode(t, req(t,h,"POST","/users",map[string]any{}),400)
    wantCode(t, req(t,h,"POST","/notes",map[string]any{}),400)
    wantCode(t, req(t,h,"GET","/notes/abc",nil),400)
}

func TestRelationsIntegration(t *testing.T) {
    dsn := os.Getenv("TEST_DB_DSN")
    if dsn == "" { t.Skip("set TEST_DB_DSN to a separate test database") }
    d, pool, err := dbconn.Connect(dsn)
    if err != nil { t.Fatal(err) }
    t.Cleanup(func() { _ = pool.Close() })
    if err := d.AutoMigrate(&models.User{},&models.Note{},&models.Tag{}); err != nil { t.Fatal(err) }
    suffix := fmt.Sprintf("%d",time.Now().UnixNano())
    email := "pz6-test-"+suffix+"@example.com"
    tagA,tagB,tagC := "pz6-a-"+suffix,"pz6-b-"+suffix,"pz6-c-"+suffix
    var user models.User
    noteIDs := make([]uint,0)
    t.Cleanup(func() {
        // Only test-owned records are removed; no TRUNCATE or database reset.
        err := d.Transaction(func(tx *gorm.DB) error {
            if len(noteIDs)>0 {
                if err := tx.Exec("DELETE FROM note_tags WHERE note_id IN ?",noteIDs).Error; err != nil { return err }
                if err := tx.Delete(&models.Note{},noteIDs).Error; err != nil { return err }
            }
            if user.ID!=0 { if err := tx.Delete(&models.User{},user.ID).Error; err != nil { return err } }
            return tx.Where("name IN ?",[]string{tagA,tagB,tagC}).Delete(&models.Tag{}).Error
        })
        if err != nil { t.Logf("cleanup: %v",err) }
    })
    h := BuildRouter(d)
    w := req(t,h,"POST","/users",map[string]any{"name":"Test author","email":email})
    wantCode(t,w,201)
    if err := json.Unmarshal(w.Body.Bytes(),&user); err != nil { t.Fatal(err) }
    wantCode(t,req(t,h,"POST","/users",map[string]any{"name":"Duplicate","email":email}),409)
    var notes []models.Note
    for _, names := range [][]string{{tagA,tagB,tagA},{tagA,tagC}} {
        w=req(t,h,"POST","/notes",map[string]any{"title":"Test note","content":"body","userId":user.ID,"tags":names})
        wantCode(t,w,201)
        var note models.Note
        if err := json.Unmarshal(w.Body.Bytes(),&note); err != nil { t.Fatal(err) }
        noteIDs=append(noteIDs,note.ID)
        notes=append(notes,note)
        if note.User.ID!=user.ID || len(note.Tags)!=2 { t.Fatalf("bad preload: %+v",note) }
        wantCode(t,req(t,h,"GET",fmt.Sprintf("/notes/%d",note.ID),nil),200)
    }
    var loaded models.User
    if err := d.Preload("Notes").First(&loaded,user.ID).Error; err != nil { t.Fatal(err) }
    if len(loaded.Notes)!=2 { t.Fatalf("want 2 notes got %d",len(loaded.Notes)) }
    var count int64
    if err := d.Model(&models.Tag{}).Where("name = ?",tagA).Count(&count).Error; err != nil { t.Fatal(err) }
    if count!=1 { t.Fatalf("duplicate common tag: %d",count) }
    if err := d.Table("note_tags").Where("note_id IN ?",noteIDs).Count(&count).Error; err != nil { t.Fatal(err) }
    if count!=4 { t.Fatalf("want 4 join rows got %d",count) }
    wantCode(t,req(t,h,"GET","/notes/9223372036854775807",nil),404)
    wantCode(t,req(t,h,"POST","/notes",map[string]any{"title":"No author","userId":9223372036854775807,"tags":[]string{"must-not-be-created"}}),404)
}
