package mathx

import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestSum_Table(t *testing.T){
    cases:=[]struct{name string;a,b,want int}{
        {"positive",2,3,5},
        {"mixed",10,-5,5},
        {"negative",-4,-6,-10},
        {"zeros",0,0,0},
        {"identity",7,0,7},
    }
    for _,tc:=range cases{
        t.Run(tc.name,func(t *testing.T){
            got:=Sum(tc.a,tc.b)
            if got!=tc.want{t.Errorf("Sum(%d,%d)=%d; want %d",tc.a,tc.b,got,tc.want)}
        })
    }
}

func TestDivide_OkAndError(t *testing.T){
    t.Run("success_testing",func(t *testing.T){
        got,err:=Divide(10,2)
        if err!=nil{t.Fatal(err)}
        if got!=5{t.Errorf("got=%d want=5",got)}
    })
    t.Run("success_testify",func(t *testing.T){
        got,err:=Divide(10,2)
        require.NoError(t,err)
        assert.Equal(t,5,got)
    })
    cases:=[]struct{name string;a,b,want int;wantErr bool}{
        {"truncate",7,2,3,false},
        {"negative_dividend",-7,2,-3,false},
        {"negative_divisor",7,-2,-3,false},
        {"both_negative",-7,-2,3,false},
        {"zero_dividend",0,3,0,false},
        {"division_by_zero",10,0,0,true},
        {"zero_by_zero",0,0,0,true},
    }
    for _,tc:=range cases{
        t.Run(tc.name,func(t *testing.T){
            got,err:=Divide(tc.a,tc.b)
            if tc.wantErr{
                require.Error(t,err)
                assert.ErrorIs(t,err,ErrDivideByZero)
                assert.Equal(t,0,got)
                return
            }
            require.NoError(t,err)
            assert.Equal(t,tc.want,got)
        })
    }
}

func TestMustDivide(t *testing.T){
    t.Run("success",func(t *testing.T){
        require.NotPanics(t,func(){assert.Equal(t,3,MustDivide(6,2))})
    })
    t.Run("panic",func(t *testing.T){
        require.PanicsWithError(t,"divide by zero",func(){MustDivide(6,0)})
    })
}

var sumSink int
func BenchmarkSum(b *testing.B){
    a,other:=123,456
    b.ReportAllocs()
    for b.Loop(){sumSink=Sum(a,other)}
}
