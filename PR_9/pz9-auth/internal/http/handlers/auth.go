package handlers

import (
    "context"
    "encoding/json"
    "errors"
    "io"
    "mime"
    "net/http"
    "net/mail"
    "strings"
    "time"
    "unicode/utf8"

    "golang.org/x/crypto/bcrypt"
    "example.com/pz9-auth/internal/core"
    "example.com/pz9-auth/internal/repo"
)

type UserStore interface{
    Create(context.Context,*core.User)error
    ByEmail(context.Context,string)(core.User,error)
}
type AuthHandler struct{ Users UserStore; BcryptCost int; dummyHash []byte }
func New(users UserStore,cost int)(*AuthHandler,error){
    dummy,err:=bcrypt.GenerateFromPassword([]byte("dummy-not-a-user-password"),cost)
    if err!=nil{return nil,err}
    return &AuthHandler{Users:users,BcryptCost:cost,dummyHash:dummy},nil
}
type credentials struct{Email string `json:"email"`;Password string `json:"password"`}
type publicUser struct{ID int64 `json:"id"`;Email string `json:"email"`}
type authResp struct{Status string `json:"status"`;User publicUser `json:"user"`}

func normalizeEmail(raw string)(string,bool){
    email:=strings.ToLower(strings.TrimSpace(raw));a,err:=mail.ParseAddress(email)
    return email,err==nil && a!=nil && a.Address==email && len(email)<=255
}
func readCredentials(w http.ResponseWriter,r *http.Request)(*credentials,bool){
    mt,_,err:=mime.ParseMediaType(r.Header.Get("Content-Type"))
    if err!=nil || mt!="application/json"{writeErr(w,400,"application_json_required");return nil,false}
    r.Body=http.MaxBytesReader(w,r.Body,8<<10)
    dec:=json.NewDecoder(r.Body);dec.DisallowUnknownFields()
    var in *credentials;err=dec.Decode(&in)
    if err==nil{var extra any;err=dec.Decode(&extra);if errors.Is(err,io.EOF) && in!=nil{return in,true}}
    var large *http.MaxBytesError
    if errors.As(err,&large){writeErr(w,413,"body_too_large")}else{writeErr(w,400,"invalid_json")};return nil,false
}
func(h *AuthHandler)Register(w http.ResponseWriter,r *http.Request){
    in,ok:=readCredentials(w,r);if !ok{return}
    email,valid:=normalizeEmail(in.Email)
    if !valid || utf8.RuneCountInString(in.Password)<8 || len(in.Password)>72{
        writeErr(w,400,"valid_email_and_password_8_chars_max_72_bytes_required");return
    }
    // Never trim, normalize, log or silently truncate the password.
    hash,err:=bcrypt.GenerateFromPassword([]byte(in.Password),h.BcryptCost)
    if err!=nil{writeErr(w,500,"hash_failed");return}
    ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
    u:=core.User{Email:email,PasswordHash:string(hash)}
    if err:=h.Users.Create(ctx,&u);err!=nil{
        if errors.Is(err,repo.ErrEmailTaken){writeErr(w,409,"email_taken");return}
        writeErr(w,500,"db_error");return
    }
    writeJSON(w,201,authResp{Status:"ok",User:publicUser{ID:u.ID,Email:u.Email}})
}
func(h *AuthHandler)Login(w http.ResponseWriter,r *http.Request){
    in,ok:=readCredentials(w,r);if !ok{return}
    email,valid:=normalizeEmail(in.Email)
    if !valid || in.Password==""{writeErr(w,400,"email_and_password_required");return}
    if len(in.Password)>72{writeErr(w,401,"invalid_credentials");return}
    ctx,cancel:=context.WithTimeout(r.Context(),5*time.Second);defer cancel()
    u,err:=h.Users.ByEmail(ctx,email)
    if errors.Is(err,repo.ErrUserNotFound){
        // Reduces the trivial fast-exit difference; not a timing-equality guarantee.
        _ = bcrypt.CompareHashAndPassword(h.dummyHash,[]byte(in.Password))
        writeErr(w,401,"invalid_credentials");return
    }
    if err!=nil{writeErr(w,500,"db_error");return}
    err=bcrypt.CompareHashAndPassword([]byte(u.PasswordHash),[]byte(in.Password))
    if errors.Is(err,bcrypt.ErrMismatchedHashAndPassword){writeErr(w,401,"invalid_credentials");return}
    if err!=nil{writeErr(w,500,"credential_store_error");return}
    writeJSON(w,200,authResp{Status:"ok",User:publicUser{ID:u.ID,Email:u.Email}})
}
func writeJSON(w http.ResponseWriter,code int,v any){
    data,err:=json.Marshal(v);if err!=nil{code=500;data=[]byte(`{"error":"internal_error"}`)}
    w.Header().Set("Cache-Control","no-store")
    w.Header().Set("Content-Type","application/json; charset=utf-8");w.WriteHeader(code);_,_=w.Write(append(data,'\n'))
}
func writeErr(w http.ResponseWriter,code int,msg string){writeJSON(w,code,map[string]string{"error":msg})}
