package stringsx

import (
    "strings"
    "testing"
    "unicode/utf8"

    "github.com/stretchr/testify/assert"
)

func TestClip(t *testing.T){
    cases:=[]struct{name,s string;max int;want string}{
        {"empty","",3,""},
        {"empty_negative","",-2,""},
        {"zero","abc",0,""},
        {"negative","abc",-1,""},
        {"equal_length","abc",3,"abc"},
        {"greater_than_length","abc",10,"abc"},
        {"cut","abcdef",3,"abc"},
        {"utf8_full_character","ЯБ",2,"Я"},
        {"utf8_split_is_allowed","ЯБ",1,"\xd0"},
    }
    for _,tc:=range cases{
        t.Run(tc.name,func(t *testing.T){assert.Equal(t,tc.want,Clip(tc.s,tc.max))})
    }
}

func TestClip_ByteContract(t *testing.T){
    got:=Clip("ЯБ",1)
    assert.Len(t,got,1)
    assert.False(t,utf8.ValidString(got),"byte clipping is intentionally not UTF-8 safe")
}

func FuzzClip(f *testing.F){
    f.Add("abc",2)
    f.Add("",-1)
    f.Add("ЯБ",1)
    f.Fuzz(func(t *testing.T,s string,max int){
        got:=Clip(s,max)
        wantLen:=max
        if wantLen<0{wantLen=0}
        if wantLen>len(s){wantLen=len(s)}
        if len(got)!=wantLen{t.Fatalf("length=%d want=%d",len(got),wantLen)}
        if !strings.HasPrefix(s,got){t.Fatal("not a prefix")}
        if Clip(got,max)!=got{t.Fatal("not idempotent")}
    })
}
