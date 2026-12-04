package benchapi
import "testing"
func TestIDs(t *testing.T){
    ids,err:=IDs("3,1,3,2");if err!=nil || len(ids)!=3 || ids[0]!=1 || ids[2]!=3{t.Fatal(ids,err)}
    for _,raw:=range []string{"","0","1,x","-1"}{if _,err:=IDs(raw);err==nil{t.Fatalf("accepted %q",raw)}}
}
