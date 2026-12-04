package main

import (
    "encoding/json"
    "errors"
    "fmt"
    "os"
)

type document struct{
    Swagger string `json:"swagger"`
    BasePath string `json:"basePath"`
    Host string `json:"host"`
    Definitions map[string]json.RawMessage `json:"definitions"`
    Paths map[string]map[string]operation `json:"paths"`
}
type operation struct{
    Responses map[string]json.RawMessage `json:"responses"`
    Parameters []struct{ Name string `json:"name"`;In string `json:"in"` } `json:"parameters"`
}
func check(path string)error{
    b,err:=os.ReadFile(path);if err!=nil{return err}
    var d document;if err:=json.Unmarshal(b,&d);err!=nil{return err}
    if d.Swagger!="2.0" || d.BasePath!="/api/v1" || d.Host!=""{return errors.New("expected Swagger 2.0, /api/v1, and same-origin host (empty host)")}
    for _,name:=range []string{"core.Note","core.NoteCreate","core.NoteUpdate","core.ErrorResponse"}{if _,ok:=d.Definitions[name];!ok{return fmt.Errorf("missing schema %s",name)}}
    for _,tc:=range []struct{path,method,status string}{
        {"/notes","get","200"},{"/notes","post","201"},
        {"/notes/{id}","get","200"},{"/notes/{id}","patch","200"},{"/notes/{id}","delete","204"},
    }{
        op,ok:=d.Paths[tc.path][tc.method];if !ok{return fmt.Errorf("missing %s %s",tc.method,tc.path)}
        if _,ok:=op.Responses[tc.status];!ok{return fmt.Errorf("missing response %s",tc.status)}
        if tc.method=="delete"{var body map[string]json.RawMessage;if err:=json.Unmarshal(op.Responses["204"],&body);err!=nil{return err};if _,ok:=body["schema"];ok{return errors.New("204 must not have response schema")}}
    }
    for _,p:=range d.Paths["/notes"]["get"].Parameters{if p.In=="query"{return errors.New("list query parameters are not implemented; remove annotation or add functionality")}}
    var root any;if err:=json.Unmarshal(b,&root);err!=nil{return err}
    return refs(root,d.Definitions)
}
func refs(v any,defs map[string]json.RawMessage)error{
    switch x:=v.(type){
    case map[string]any:
        for k,v:=range x{
            if k=="$ref"{s,ok:=v.(string);if !ok{return errors.New("non-string reference")};const pre="#/definitions/";if len(s)<len(pre) || s[:len(pre)]!=pre{return fmt.Errorf("unexpected reference %s",s)};if _,ok:=defs[s[len(pre):]];!ok{return fmt.Errorf("unresolved reference %s",s)}}
            if err:=refs(v,defs);err!=nil{return err}
        }
    case []any:for _,v:=range x{if err:=refs(v,defs);err!=nil{return err}}
    }
    return nil
}
func main(){path:="docs/swagger.json";if len(os.Args)>1{path=os.Args[1]};if err:=check(path);err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)};fmt.Println("Contract structure checks passed (not a complete Swagger schema validator)")}
