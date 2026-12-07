// Package benchapi exposes local-only educational query probes, not a replacement for CRUD.
package benchapi

import (
    "context"
    "encoding/json"
    "errors"
    "net/http"
    "sort"
    "strconv"
    "strings"
    "time"

    "github.com/go-chi/chi/v5"
    "github.com/jackc/pgx/v5/pgxpool"
    "example.com/notes-api/internal/repo"
)
func reply(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json; charset=utf-8");w.Header().Set("Cache-Control","no-store");w.WriteHeader(status);_ = json.NewEncoder(w).Encode(v)}
func number(r *http.Request,key string,def,min,max int)(int,bool){
    s:=r.URL.Query().Get(key);if s==""{return def,true};n,err:=strconv.Atoi(s);return n,err==nil && n>=min && n<=max
}
func bad(w http.ResponseWriter){reply(w,400,map[string]string{"error":"invalid_parameters"})}
func result(w http.ResponseWriter,v any,err error){
    if err!=nil{status:=500;if errors.Is(err,context.DeadlineExceeded){status=504};reply(w,status,map[string]string{"error":"database_operation_failed"});return};reply(w,200,v)
}
func IDs(raw string)([]int64,error){
    parts:=strings.Split(raw,",");if len(parts)>100{return nil,errors.New("too many ids")}
    set:=map[int64]bool{};out:=make([]int64,0,len(parts))
    for _,s:=range parts{n,err:=strconv.ParseInt(strings.TrimSpace(s),10,64);if err!=nil || n<=0{return nil,errors.New("bad id")};if !set[n]{out=append(out,n);set[n]=true}}
    sort.Slice(out,func(i,j int)bool{return out[i]<out[j]});return out,nil
}
func Mount(r chi.Router,store *repo.NoteRepoPG,pool *pgxpool.Pool){
    r.Get("/api/v1/lab/offset",func(w http.ResponseWriter,r *http.Request){
        off,ok:=number(r,"offset",0,0,1000000);limit,ok2:=number(r,"limit",50,1,100);if !ok || !ok2{bad(w);return}
        items,err:=store.Offset(r.Context(),off,limit);result(w,items,err)
    })
    r.Get("/api/v1/lab/anchor",func(w http.ResponseWriter,r *http.Request){
        off,ok:=number(r,"offset",89999,0,1000000);if !ok{bad(w);return}
        items,err:=store.Offset(r.Context(),off,1);if err!=nil{result(w,nil,err);return};if len(items)==0{reply(w,404,map[string]string{"error":"anchor_not_found"});return}
        reply(w,200,repo.Cursor{CreatedAt:items[0].CreatedAt,ID:items[0].ID})
    })
    r.Get("/api/v1/lab/keyset",func(w http.ResponseWriter,r *http.Request){
        limit,ok:=number(r,"limit",50,1,100);if !ok{bad(w);return}
        q:=r.URL.Query();var cursor *repo.Cursor
        if q.Get("after_time")!="" || q.Get("after_id")!=""{
            t,err:=time.Parse(time.RFC3339Nano,q.Get("after_time"));id,err2:=strconv.ParseInt(q.Get("after_id"),10,64)
            if err!=nil || err2!=nil || id<=0{bad(w);return};cursor=&repo.Cursor{CreatedAt:t,ID:id}
        }
        items,err:=store.Keyset(r.Context(),cursor,limit);result(w,items,err)
    })
    for _,mode:=range []string{"many","batch"}{
        mode:=mode
        r.Get("/api/v1/lab/"+mode,func(w http.ResponseWriter,r *http.Request){
            ids,err:=IDs(r.URL.Query().Get("ids"));if err!=nil{bad(w);return}
            if mode=="many"{items,err:=store.Many(r.Context(),ids);result(w,items,err)}else{items,err:=store.Batch(r.Context(),ids);result(w,items,err)}
        })
    }
    r.Get("/api/v1/lab/search",func(w http.ResponseWriter,r *http.Request){
        q:=strings.TrimSpace(r.URL.Query().Get("q"));limit,ok:=number(r,"limit",50,1,100)
        if q=="" || len(q)>200 || !ok{bad(w);return};items,err:=store.Search(r.Context(),q,limit);result(w,items,err)
    })
    r.Get("/debug/dbpool",func(w http.ResponseWriter,r *http.Request){
        s:=pool.Stat();reply(w,200,map[string]any{"max":s.MaxConns(),"total":s.TotalConns(),"acquired":s.AcquiredConns(),"idle":s.IdleConns(),"acquire_count":s.AcquireCount(),"acquire_duration_ns":s.AcquireDuration().Nanoseconds(),"empty_acquire_count":s.EmptyAcquireCount(),"canceled_acquire_count":s.CanceledAcquireCount()})
    })
}
