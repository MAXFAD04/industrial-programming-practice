const d = db.getSiblingDB("pz8");
print("Collections:");printjson(d.getCollectionNames());
print("Indexes:");printjson(d.notes.getIndexes());
print("Documents:");printjson(d.notes.find().sort({createdAt:-1,_id:-1}).toArray());
print("Statistics:");printjson(d.notes.aggregate([
  {$group:{_id:null,count:{$sum:1},avgContentLength:{$avg:{$strLenCP:{$ifNull:["$content",""]}}}}}
]).toArray());
