package postgres

import (
    "context"
    "errors"
    "os"
    "strconv"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"
)

func Open(ctx context.Context)(*pgxpool.Pool,error){
    dsn:=os.Getenv("DATABASE_URL");if dsn==""{return nil,errors.New("DATABASE_URL is required")}
    cfg,err:=pgxpool.ParseConfig(dsn);if err!=nil{return nil,err}
    max:=20
    if raw:=os.Getenv("POOL_MAX");raw!=""{max,err=strconv.Atoi(raw);if err!=nil || max<1 || max>100{return nil,errors.New("POOL_MAX must be 1..100")}}
    cfg.MaxConns=int32(max);cfg.MinConns=0
    cfg.MaxConnLifetime=30*time.Minute;cfg.MaxConnIdleTime=5*time.Minute;cfg.HealthCheckPeriod=30*time.Second
    cfg.ConnConfig.ConnectTimeout=5*time.Second
    cfg.ConnConfig.RuntimeParams["application_name"]="notes-pz14"
    pool,err:=pgxpool.NewWithConfig(ctx,cfg);if err!=nil{return nil,err}
    pingCtx,cancel:=context.WithTimeout(ctx,5*time.Second);defer cancel()
    if err:=pool.Ping(pingCtx);err!=nil{pool.Close();return nil,err}
    return pool,nil
}
