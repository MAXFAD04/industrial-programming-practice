package config

import (
    "errors"
    "os"
    "strconv"
)

type Config struct { DBDSN string; BcryptCost int; Addr string }
func Load()(Config,error){
    cost:=12
    if raw:=os.Getenv("BCRYPT_COST");raw!=""{
        n,err:=strconv.Atoi(raw);if err!=nil || n<10 || n>14{return Config{},errors.New("BCRYPT_COST must be an integer from 10 to 14 for this lab")};cost=n
    }
    dsn:=os.Getenv("DB_DSN");if dsn==""{return Config{},errors.New("DB_DSN is required")}
    addr:=os.Getenv("APP_ADDR");if addr==""{addr="127.0.0.1:8080"}
    return Config{DBDSN:dsn,BcryptCost:cost,Addr:addr},nil
}
