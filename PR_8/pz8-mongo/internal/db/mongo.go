package db

import (
    "context"
    "errors"
    "time"

    "go.mongodb.org/mongo-driver/v2/mongo"
    "go.mongodb.org/mongo-driver/v2/mongo/options"
    "go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

type MongoDeps struct {
    Client *mongo.Client
    Database *mongo.Database
}

func ConnectMongo(ctx context.Context, uri, name string) (*MongoDeps,error) {
    if uri=="" || name=="" { return nil,errors.New("MONGO_URI and MONGO_DB are required") }
    cli,err:=mongo.Connect(options.Client().ApplyURI(uri).
        SetServerSelectionTimeout(5*time.Second).SetConnectTimeout(5*time.Second))
    if err!=nil{return nil,err}
    ping,cancel:=context.WithTimeout(ctx,5*time.Second);defer cancel()
    if err:=cli.Ping(ping,readpref.Primary());err!=nil{
        closeCtx,closeCancel:=context.WithTimeout(context.Background(),3*time.Second)
        defer closeCancel();_ = cli.Disconnect(closeCtx)
        return nil,err
    }
    return &MongoDeps{Client:cli,Database:cli.Database(name)},nil
}
