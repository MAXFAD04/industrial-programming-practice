package handlers

import (
    "context"
    "encoding/json"
    "errors"
    "io"
    "log"
    "mime"
    "net/http"
    "strconv"

    "github.com/go-chi/chi/v5"
    "example.com/notes-api/internal/core"
)

type Notes interface{
    Create(context.Context,core.NoteCreate)(core.Note,error)
    List(context.Context)([]core.Note,error)
    ByID(context.Context,int64)(core.Note,error)
    Update(context.Context,int64,core.NoteUpdate)(core.Note,error)
    Delete(context.Context,int64)error
}
type Handler struct{Notes Notes}
func New(s Notes)*Handler{return &Handler{Notes:s}}
func JSON(w http.ResponseWriter,code int,v any){
    data,err:=json.Marshal(v);if err!=nil{log.Print("encode failed");code=500;data=[]byte(`{"error":"internal_error"}`)}
    w.Header().Set("Content-Type","application/json; charset=utf-8");w.Header().Set("Cache-Control","no-store")
    w.WriteHeader(code);_,_=w.Write(append(data,'\n'))
}
func Error(w http.ResponseWriter,code int,msg string){JSON(w,code,core.ErrorResponse{Error:msg})}
func decode(w http.ResponseWriter,r *http.Request,v any)bool{
    mt,_,err:=mime.ParseMediaType(r.Header.Get("Content-Type"));if err!=nil || mt!="application/json"{Error(w,415,"application_json_required");return false}
    r.Body=http.MaxBytesReader(w,r.Body,1<<20);d:=json.NewDecoder(r.Body);d.DisallowUnknownFields();err=d.Decode(v)
    if err==nil{var extra any;err=d.Decode(&extra);if errors.Is(err,io.EOF){return true}}
    var large *http.MaxBytesError;if errors.As(err,&large){Error(w,413,"body_too_large")}else{Error(w,400,"invalid_json")};return false
}
func id(w http.ResponseWriter,r *http.Request)(int64,bool){
    n,err:=strconv.ParseInt(chi.URLParam(r,"id"),10,64);if err!=nil || n<=0{Error(w,400,"bad_id");return 0,false};return n,true
}
func fail(w http.ResponseWriter,err error){
    switch{
    case errors.Is(err,core.ErrNotFound):Error(w,404,"not_found")
    case errors.Is(err,core.ErrValidation):Error(w,400,"invalid_note")
    case errors.Is(err,context.DeadlineExceeded):Error(w,504,"operation_timeout")
    default:log.Printf("notes: %v",err);Error(w,500,"internal_error")
    }
}

// ListNotes godoc
// @Summary Список заметок по возрастанию id
// @Description Возвращает все заметки по id ASC. Пагинации, q и X-Total-Count нет. Пустой результат — [].
// @Tags notes
// @Produce json
// @Success 200 {array} core.Note
// @Failure 500 {object} core.ErrorResponse
// @Failure 504 {object} core.ErrorResponse
// @Router /notes [get]
func(h *Handler)ListNotes(w http.ResponseWriter,r *http.Request){
    items,err:=h.Notes.List(r.Context());if err!=nil{fail(w,err);return};JSON(w,200,items)
}

// CreateNote godoc
// @Summary Создать заметку
// @Description Title после TrimSpace содержит 1..200 кодовых точек. Content необязателен, null трактуется как пустая строка. ID и время задаёт сервер. Тело не более 1 MiB, неизвестные поля запрещены.
// @Tags notes
// @Accept json
// @Produce json
// @Param input body core.NoteCreate true "Новая заметка"
// @Success 201 {object} core.Note
// @Header 201 {string} Location "/api/v1/notes/{id}"
// @Failure 400 {object} core.ErrorResponse
// @Failure 413 {object} core.ErrorResponse
// @Failure 415 {object} core.ErrorResponse
// @Failure 500 {object} core.ErrorResponse
// @Failure 504 {object} core.ErrorResponse
// @Router /notes [post]
func(h *Handler)CreateNote(w http.ResponseWriter,r *http.Request){
    var in *core.NoteCreate;if !decode(w,r,&in){return};if in==nil{Error(w,400,"object_required");return}
    n,err:=h.Notes.Create(r.Context(),*in);if err!=nil{fail(w,err);return}
    w.Header().Set("Location","/api/v1/notes/"+strconv.FormatInt(n.ID,10));JSON(w,201,n)
}

// GetNote godoc
// @Summary Получить заметку по ID
// @Tags notes
// @Produce json
// @Param id path int64 true "Положительный ID" minimum(1)
// @Success 200 {object} core.Note
// @Failure 400 {object} core.ErrorResponse
// @Failure 404 {object} core.ErrorResponse
// @Failure 500 {object} core.ErrorResponse
// @Failure 504 {object} core.ErrorResponse
// @Router /notes/{id} [get]
func(h *Handler)GetNote(w http.ResponseWriter,r *http.Request){
    nID,ok:=id(w,r);if !ok{return};n,err:=h.Notes.ByID(r.Context(),nID);if err!=nil{fail(w,err);return};JSON(w,200,n)
}

// PatchNote godoc
// @Summary Обновить заметку частично
// @Description Требуется хотя бы одно non-null поле. Content пустой строкой очищает текст, null означает отсутствие изменения. Пустой/пробельный title запрещён. CreatedAt не меняется. Тело не более 1 MiB.
// @Tags notes
// @Accept json
// @Produce json
// @Param id path int64 true "Положительный ID" minimum(1)
// @Param input body core.NoteUpdate true "Поля для изменения"
// @Success 200 {object} core.Note
// @Failure 400 {object} core.ErrorResponse
// @Failure 404 {object} core.ErrorResponse
// @Failure 413 {object} core.ErrorResponse
// @Failure 415 {object} core.ErrorResponse
// @Failure 500 {object} core.ErrorResponse
// @Failure 504 {object} core.ErrorResponse
// @Router /notes/{id} [patch]
func(h *Handler)PatchNote(w http.ResponseWriter,r *http.Request){
    nID,ok:=id(w,r);if !ok{return};var in *core.NoteUpdate;if !decode(w,r,&in){return};if in==nil{Error(w,400,"object_required");return}
    n,err:=h.Notes.Update(r.Context(),nID,*in);if err!=nil{fail(w,err);return};JSON(w,200,n)
}

// DeleteNote godoc
// @Summary Удалить заметку
// @Tags notes
// @Produce json
// @Param id path int64 true "Положительный ID" minimum(1)
// @Success 204 "No Content"
// @Failure 400 {object} core.ErrorResponse
// @Failure 404 {object} core.ErrorResponse
// @Failure 500 {object} core.ErrorResponse
// @Failure 504 {object} core.ErrorResponse
// @Router /notes/{id} [delete]
func(h *Handler)DeleteNote(w http.ResponseWriter,r *http.Request){
    nID,ok:=id(w,r);if !ok{return};if err:=h.Notes.Delete(r.Context(),nID);err!=nil{fail(w,err);return};w.WriteHeader(204)
}
