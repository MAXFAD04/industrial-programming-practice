//go:build integration

package integration

import (
    "encoding/json"
    "strings"
    "strconv"
    "testing"
)

func TestValidation_NoDatabaseWrites(t *testing.T){
    t.Parallel();e:=newEnvironment(t)
    cases:=[]struct{name,body,contentType string;want int}{
        {"malformed",`{`,"application/json",400},
        {"null_object",`null`,"application/json",400},
        {"empty_object",`{}`,"application/json",400},
        {"blank_title",`{"title":"   "}`,"application/json",400},
        {"too_long_title",`{"title":"`+strings.Repeat("я",201)+`"}`,"application/json",400},
        {"server_field",`{"title":"X","id":123}`,"application/json",400},
        {"two_objects",`{"title":"X"}{}`,"application/json",400},
        {"wrong_content_type",`{"title":"X"}`,"text/plain",415},
        {"oversize",`{"title":"X","content":"`+strings.Repeat("x",1<<20)+`"}`,"application/json",413},
    }
    for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){
        r:=e.raw(t,"POST","/api/v1/notes",[]byte(tc.body),tc.contentType);status(t,r,tc.want)
        var body struct{Error string `json:"error"`};if err:=json.Unmarshal(r.Body,&body);err!=nil || body.Error==""{t.Fatal("error response lacks error code",err)}
        if got:=count(t,e);got!=0{t.Fatalf("invalid request wrote %d rows",got)}
    })}
    status(t,e.request(t,"GET","/api/v1/notes/abc",nil),400)
    status(t,e.request(t,"GET","/api/v1/notes/0",nil),400)
    status(t,e.request(t,"GET","/api/v1/notes/99999",nil),404)
    status(t,e.request(t,"PATCH","/api/v1/notes/99999",map[string]string{"content":"X"}),404)
    status(t,e.request(t,"DELETE","/api/v1/notes/99999",nil),404)
    status(t,e.request(t,"PUT","/api/v1/notes/99999",map[string]string{"title":"X"}),405)
}

func TestInvalidPatch_DoesNotChangeRow(t *testing.T){
    t.Parallel();e:=newEnvironment(t)
    created:=create(t,e,"Original","Keep")
    path:="/api/v1/notes/"+strconv.FormatInt(created.ID,10)
    for _,payload:=range []map[string]any{{},{"title":" "},{"content":nil}}{
        status(t,e.request(t,"PATCH",path,payload),400)
        var title,content string;var updated any
        if err:=e.Pool.QueryRow(testContext(t),"SELECT title,content,updated_at FROM notes WHERE id=$1",created.ID).Scan(&title,&content,&updated);err!=nil{t.Fatal(err)}
        if title!="Original" || content!="Keep" || updated!=nil{t.Fatal("invalid PATCH changed persisted row")}
    }
}
