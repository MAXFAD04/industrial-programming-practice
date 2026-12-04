package mathx

import "errors"

var ErrDivideByZero = errors.New("divide by zero")

func Sum(a,b int)int{return a+b}

// Divide performs integer division, truncating toward zero.
func Divide(a,b int)(int,error){
    if b==0{return 0,ErrDivideByZero}
    return a/b,nil
}

// MustDivide is only for the panic-testing exercise, not routine validation.
func MustDivide(a,b int)int{
    result,err:=Divide(a,b)
    if err!=nil{panic(err)}
    return result
}
