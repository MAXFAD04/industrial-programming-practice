package notes

import (
    "context"
    "encoding/json"
    "errors"
    "io"
    "log"
    "mime"
    "net/http"
    "strconv"
    "strings"
    "time"
    "unicode/utf8"

    "github.com/go-chi/chi/v5"
    "go.mongodb.org/mongo-driver/v2/bson"
    "go.mongodb.org/mongo-driver/v2/mongo"
)

type Handler struct{repo *Repo}
func NewHandler(r *Repo)*Handler{return &Handler{repo:r}}
func(h *Handler)Routes()chi.Router{
    r:=chi.NewRouter()
    r.Get("/",h.list);r.Post("/",h.create)
    r.Get("/stats",h.stats)
    r.Get("/{id}",h.get);r.Patch("/{id}",h.patch);r.Delete("/{id}",h.del)
    return r
}
func reqCtx(r *http.Request)(context.Context,context.CancelFunc){return context.WithTimeout(r.Context(),5*time.Second)}
func writeJSON(w http.ResponseWriter,code int,v any){
    data,err:=json.Marshal(v)
    if err!=nil{log.Print(err);code=500;data=[]byte(`{"error":"internal error"}`)}
    w.Header().Set("Content-Type","application/json; charset=utf-8");w.WriteHeader(code)
    _,_=w.Write(append(data,'\n'))
}
func fail(w http.ResponseWriter,code int,msg string){writeJSON(w,code,map[string]string{"error":msg})}
func dbError(w http.ResponseWriter,err error){
    switch{
    case errors.Is(err,ErrNotFound):fail(w,404,"not_found")
    case mongo.IsDuplicateKeyError(err):fail(w,409,"title_already_exists")
    case errors.Is(err,context.DeadlineExceeded),mongo.IsTimeout(err):fail(w,504,"database_timeout")
    default:log.Printf("Mongo operation: %v",err);fail(w,500,"database_error")
    }
}
func decode(w http.ResponseWriter,r *http.Request,v any)bool{
    mt,_,err:=mime.ParseMediaType(r.Header.Get("Content-Type"))
    if err!=nil || mt!="application/json"{fail(w,400,"application_json_required");return false}
    r.Body=http.MaxBytesReader(w,r.Body,1<<20)
    d:=json.NewDecoder(r.Body);d.DisallowUnknownFields();err=d.Decode(v)
    if err==nil{var extra any;err=d.Decode(&extra);if errors.Is(err,io.EOF){return true}}
    var size *http.MaxBytesError
    if errors.As(err,&size){fail(w,413,"body_too_large")}else{fail(w,400,"invalid_json")};return false
}
func validTitle(s string)bool{return strings.TrimSpace(s)!="" && utf8.RuneCountInString(s)<=200}
func(h *Handler)create(w http.ResponseWriter,r *http.Request){
    var in *struct{Title string `json:"title"`;Content string `json:"content"`}
    if !decode(w,r,&in){return}
    if in==nil{fail(w,400,"object_required");return};in.Title=strings.TrimSpace(in.Title)
    if !validTitle(in.Title){fail(w,400,"title_required_max_200");return}
    ctx,cancel:=reqCtx(r);defer cancel();n,err:=h.repo.Create(ctx,in.Title,in.Content)
    if err!=nil{dbError(w,err);return};w.Header().Set("Location","/api/v1/notes/"+n.ID.Hex());writeJSON(w,201,n)
}
func(h *Handler)get(w http.ResponseWriter,r *http.Request){
    ctx,cancel:=reqCtx(r);defer cancel();n,err:=h.repo.ByID(ctx,chi.URLParam(r,"id"))
    if err!=nil{dbError(w,err);return};writeJSON(w,200,n)
}
func number(w http.ResponseWriter,r *http.Request,key string,def,min,max int64)(int64,bool){
    raw:=r.URL.Query().Get(key);if raw==""{return def,true}
    n,err:=strconv.ParseInt(raw,10,64);if err!=nil || n<min || n>max{fail(w,400,"invalid_"+key);return 0,false};return n,true
}
func(h *Handler)list(w http.ResponseWriter,r *http.Request){
    limit,ok:=number(w,r,"limit",20,1,200);if !ok{return}
    skip,ok:=number(w,r,"skip",0,0,1000000);if !ok{return}
    after:=r.URL.Query().Get("after")
    if after!=""{if _,err:=bson.ObjectIDFromHex(after);err!=nil || skip!=0{fail(w,400,"invalid_after_or_skip");return}}
    q:=strings.TrimSpace(r.URL.Query().Get("q"))
    if utf8.RuneCountInString(q)>200{fail(w,400,"q_too_long");return}
    // cursor=1 selects ObjectID sort for the first cursor page as well.
    cursorMode:=after!="" || r.URL.Query().Get("cursor")=="1"
    if cursorMode && skip!=0{fail(w,400,"cursor_cannot_use_skip");return}
    ctx,cancel:=reqCtx(r);defer cancel()
    if cursorMode && after==""{after="ffffffffffffffffffffffff"}
    items,err:=h.repo.List(ctx,q,limit,skip,after)
    if err!=nil{dbError(w,err);return}
    if cursorMode && len(items)>0{w.Header().Set("X-Next-After",items[len(items)-1].ID.Hex())}
    writeJSON(w,200,items)
}
func(h *Handler)patch(w http.ResponseWriter,r *http.Request){
    var in *struct{Title *string `json:"title"`;Content *string `json:"content"`}
    if !decode(w,r,&in){return}
    if in==nil || (in.Title==nil && in.Content==nil){fail(w,400,"no_update_fields");return}
    if in.Title!=nil{s:=strings.TrimSpace(*in.Title);in.Title=&s;if !validTitle(s){fail(w,400,"title_required_max_200");return}}
    ctx,cancel:=reqCtx(r);defer cancel();n,err:=h.repo.Update(ctx,chi.URLParam(r,"id"),in.Title,in.Content)
    if err!=nil{dbError(w,err);return};writeJSON(w,200,n)
}
func(h *Handler)del(w http.ResponseWriter,r *http.Request){
    ctx,cancel:=reqCtx(r);defer cancel();if err:=h.repo.Delete(ctx,chi.URLParam(r,"id"));err!=nil{dbError(w,err);return};w.WriteHeader(204)
}
func(h *Handler)stats(w http.ResponseWriter,r *http.Request){
    ctx,cancel:=reqCtx(r);defer cancel();s,err:=h.repo.Statistics(ctx);if err!=nil{dbError(w,err);return};writeJSON(w,200,s)
}
