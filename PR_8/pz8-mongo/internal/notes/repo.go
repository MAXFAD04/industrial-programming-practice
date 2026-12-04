package notes

import (
    "context"
    "errors"
    "regexp"
    "time"

    "go.mongodb.org/mongo-driver/v2/bson"
    "go.mongodb.org/mongo-driver/v2/mongo"
    "go.mongodb.org/mongo-driver/v2/mongo/options"
)

var ErrNotFound=errors.New("note not found")

type Repo struct {col *mongo.Collection}

func NewRepo(ctx context.Context,d *mongo.Database)(*Repo,error){
    col:=d.Collection("notes")
    _,err:=col.Indexes().CreateMany(ctx,[]mongo.IndexModel{
        {Keys:bson.D{{Key:"title",Value:1}},Options:options.Index().SetUnique(true).SetName("title_unique")},
        {Keys:bson.D{{Key:"createdAt",Value:-1},{Key:"_id",Value:-1}},Options:options.Index().SetName("created_desc")},
    })
    if err!=nil{return nil,err}
    return &Repo{col:col},nil
}

func(r *Repo)Create(ctx context.Context,title,content string)(Note,error){
    now:=time.Now().UTC()
    n:=Note{ID:bson.NewObjectID(),Title:title,Content:content,CreatedAt:now,UpdatedAt:now}
    _,err:=r.col.InsertOne(ctx,n)
    return n,err
}
func(r *Repo)ByID(ctx context.Context,id string)(Note,error){
    oid,err:=bson.ObjectIDFromHex(id);if err!=nil{return Note{},ErrNotFound}
    var n Note
    err=r.col.FindOne(ctx,bson.M{"_id":oid}).Decode(&n)
    if errors.Is(err,mongo.ErrNoDocuments){return Note{},ErrNotFound}
    return n,err
}
func(r *Repo)List(ctx context.Context,q string,limit,skip int64,after string)([]Note,error){
    filter:=bson.M{}
    if q!=""{filter["title"]=bson.M{"$regex":regexp.QuoteMeta(q),"$options":"i"}}
    sort:=bson.D{{Key:"createdAt",Value:-1},{Key:"_id",Value:-1}}
    if after!=""{
        oid,err:=bson.ObjectIDFromHex(after);if err!=nil{return nil,err}
        filter["_id"]=bson.M{"$lt":oid}
        sort=bson.D{{Key:"_id",Value:-1}}
    }
    cur,err:=r.col.Find(ctx,filter,options.Find().SetLimit(limit).SetSkip(skip).SetSort(sort))
    if err!=nil{return nil,err}
    defer cur.Close(ctx)
    items:=make([]Note,0)
    for cur.Next(ctx){var n Note;if err:=cur.Decode(&n);err!=nil{return nil,err};items=append(items,n)}
    return items,cur.Err()
}
func(r *Repo)Update(ctx context.Context,id string,title,content *string)(Note,error){
    oid,err:=bson.ObjectIDFromHex(id);if err!=nil{return Note{},ErrNotFound}
    set:=bson.M{"updatedAt":time.Now().UTC()}
    if title!=nil{set["title"]=*title};if content!=nil{set["content"]=*content}
    var n Note
    err=r.col.FindOneAndUpdate(ctx,bson.M{"_id":oid},bson.M{"$set":set},
        options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&n)
    if errors.Is(err,mongo.ErrNoDocuments){return Note{},ErrNotFound}
    return n,err
}
func(r *Repo)Delete(ctx context.Context,id string)error{
    oid,err:=bson.ObjectIDFromHex(id);if err!=nil{return ErrNotFound}
    result,err:=r.col.DeleteOne(ctx,bson.M{"_id":oid});if err!=nil{return err}
    if result.DeletedCount==0{return ErrNotFound};return nil
}
func(r *Repo)Statistics(ctx context.Context)(Stats,error){
    pipeline:=mongo.Pipeline{
        bson.D{{Key:"$group",Value:bson.M{"_id":nil,"count":bson.M{"$sum":1},
            "avgContentLength":bson.M{"$avg":bson.M{"$strLenCP":bson.M{"$ifNull":bson.A{"$content",""}}}}}}},
    }
    cur,err:=r.col.Aggregate(ctx,pipeline);if err!=nil{return Stats{},err};defer cur.Close(ctx)
    var s Stats
    if cur.Next(ctx){if err:=cur.Decode(&s);err!=nil{return Stats{},err}}
    return s,cur.Err()
}
