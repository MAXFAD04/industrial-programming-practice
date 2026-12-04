package notes

import (
    "context"
    "errors"
    "os"
    "testing"
    "time"

    dbconn "example.com/pz8-mongo/internal/db"
    "go.mongodb.org/mongo-driver/v2/bson"
    "go.mongodb.org/mongo-driver/v2/mongo"
)

func TestMongoCRUDIntegration(t *testing.T){
    uri:=os.Getenv("TEST_MONGO_URI");if uri==""{t.Skip("set TEST_MONGO_URI for real MongoDB integration test")}
    name:="pz8_test_"+bson.NewObjectID().Hex()
    ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
    deps,err:=dbconn.ConnectMongo(ctx,uri,name);if err!=nil{t.Fatal(err)}
    t.Cleanup(func(){
        cleanup,stop:=context.WithTimeout(context.Background(),10*time.Second);defer stop()
        if err:=deps.Database.Drop(cleanup);err!=nil{t.Logf("test database cleanup: %v",err)}
        _ = deps.Client.Disconnect(cleanup)
    })
    repo,err:=NewRepo(ctx,deps.Database);if err!=nil{t.Fatal(err)}
    first,err:=repo.Create(ctx,"First [literal]","абв");if err!=nil{t.Fatal(err)}
    got,err:=repo.ByID(ctx,first.ID.Hex());if err!=nil || got.Content!="абв"{t.Fatalf("got=%+v err=%v",got,err)}
    if _,err:=repo.Create(ctx,first.Title,"duplicate");!mongo.IsDuplicateKeyError(err){t.Fatalf("want duplicate, got %v",err)}
    second,err:=repo.Create(ctx,"Second note","12345");if err!=nil{t.Fatal(err)}
    list,err:=repo.List(ctx,"[literal]",20,0,"");if err!=nil || len(list)!=1{t.Fatalf("literal search: %v %v",list,err)}
    list,err=repo.List(ctx,"",1,0,second.ID.Hex());if err!=nil || len(list)!=1 || list[0].ID!=first.ID{t.Fatalf("cursor: %v %v",list,err)}
    stats,err:=repo.Statistics(ctx);if err!=nil || stats.Count!=2 || stats.AvgContentLength!=4{t.Fatalf("stats=%+v err=%v",stats,err)}
    title:=second.Title
    if _,err:=repo.Update(ctx,first.ID.Hex(),&title,nil);!mongo.IsDuplicateKeyError(err){t.Fatalf("want duplicate update, got %v",err)}
    empty:=""
    updated,err:=repo.Update(ctx,first.ID.Hex(),nil,&empty);if err!=nil || updated.Content!="" || updated.Title!=first.Title{t.Fatalf("patch=%+v err=%v",updated,err)}
    if err:=repo.Delete(ctx,first.ID.Hex());err!=nil{t.Fatal(err)}
    if _,err:=repo.ByID(ctx,first.ID.Hex());!errors.Is(err,ErrNotFound){t.Fatal(err)}
    if _,err:=repo.ByID(ctx,"invalid");!errors.Is(err,ErrNotFound){t.Fatal(err)}
}
