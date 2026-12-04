package repo

import (
    "context"
    "database/sql"
    "time"

    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

func Open(ctx context.Context,dsn string)(*gorm.DB,*sql.DB,error){
    d,err:=gorm.Open(postgres.Open(dsn),&gorm.Config{
        TranslateError:true,DisableAutomaticPing:true,
        // No SQL values or model contents in logs, including hashes.
        Logger:logger.Default.LogMode(logger.Silent),
        NowFunc:func()time.Time{return time.Now().UTC()},
    })
    if err!=nil{return nil,nil,err}
    pool,err:=d.DB();if err!=nil{return nil,nil,err}
    pool.SetMaxOpenConns(10);pool.SetMaxIdleConns(5);pool.SetConnMaxLifetime(30*time.Minute)
    ping,cancel:=context.WithTimeout(ctx,3*time.Second);defer cancel()
    if err:=pool.PingContext(ping);err!=nil{_ = pool.Close();return nil,nil,err}
    return d,pool,nil
}
