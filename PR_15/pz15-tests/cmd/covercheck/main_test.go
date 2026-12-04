package main

import (
    "strings"
    "testing"
)

func TestParse(t *testing.T){
    // Synthetic profile for parser testing only, NOT actual coverage results.
    input:="mode: set\nexample/internal/mathx/a.go:1.1,2.2 3 1\nexample/internal/mathx/a.go:3.1,4.2 1 0\nexample/internal/stringsx/b.go:1.1,2.2 2 1\nexample/internal/service/c.go:1.1,2.2 5 1\n"
    got,err:=parse(strings.NewReader(input));if err!=nil{t.Fatal(err)}
    if got["mathx"]!=(Counts{Covered:3,Total:4}){t.Fatal(got)}
    if got["stringsx"].Total!=2 || got["service"].Covered!=5{t.Fatal(got)}
}
func TestParse_Invalid(t *testing.T){
    for _,input:=range []string{"","wrong\n","mode: set\nbad row\n","mode: set\nx x 1\n","mode: set\nx 1 x\n"}{
        if _,err:=parse(strings.NewReader(input));err==nil{t.Fatalf("accepted %q",input)}
    }
}
