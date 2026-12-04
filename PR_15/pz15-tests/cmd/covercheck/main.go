// Command covercheck validates statement coverage per target package.
package main

import (
    "bufio"
    "errors"
    "flag"
    "fmt"
    "io"
    "os"
    "strconv"
    "strings"
)

type Counts struct{Covered,Total int64}
var targets=[]string{"mathx","stringsx","service"}

func parse(r io.Reader)(map[string]Counts,error){
    scanner:=bufio.NewScanner(r)
    if !scanner.Scan(){return nil,errors.New("empty coverage profile")}
    header:=scanner.Text()
    if header!="mode: set" && header!="mode: count" && header!="mode: atomic"{return nil,errors.New("invalid profile mode")}
    totals:=make(map[string]Counts)
    for scanner.Scan(){
        line:=scanner.Text();if strings.TrimSpace(line)==""{continue}
        fields:=strings.Fields(line)
        if len(fields)!=3{return nil,fmt.Errorf("invalid coverage row: %q",line)}
        statements,err:=strconv.ParseInt(fields[1],10,64);if err!=nil || statements<0{return nil,errors.New("invalid statement count")}
        hits,err:=strconv.ParseInt(fields[2],10,64);if err!=nil || hits<0{return nil,errors.New("invalid execution count")}
        file:=strings.ReplaceAll(fields[0],"\\","/")
        for _,name:=range targets{
            if strings.Contains(file,"/internal/"+name+"/"){
                c:=totals[name];c.Total+=statements;if hits>0{c.Covered+=statements};totals[name]=c
            }
        }
    }
    if err:=scanner.Err();err!=nil{return nil,err}
    return totals,nil
}

func run()error{
    profile:=flag.String("profile","coverage.out","Coverage profile")
    threshold:=flag.Float64("min",70,"Minimum coverage percentage per package")
    flag.Parse()
    if *threshold<0 || *threshold>100{return errors.New("min must be in 0..100")}
    file,err:=os.Open(*profile);if err!=nil{return err};defer file.Close()
    totals,err:=parse(file);if err!=nil{return err}
    failed:=false
    for _,name:=range targets{
        c:=totals[name]
        if c.Total==0{fmt.Printf("%s: missing coverage data\n",name);failed=true;continue}
        percent:=100*float64(c.Covered)/float64(c.Total)
        fmt.Printf("%s: %.1f%% (%d/%d statements)\n",name,percent,c.Covered,c.Total)
        if percent<*threshold{failed=true}
    }
    if failed{return fmt.Errorf("at least one target package is below %.1f%% or missing",*threshold)}
    return nil
}
func main(){if err:=run();err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}}
