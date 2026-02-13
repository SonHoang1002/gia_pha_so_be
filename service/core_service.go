package service

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func InsertOne(client *mongo.Client, ctx context.Context, database string, col string, doc interface{}) (*mongo.InsertOneResult, error) {
	collection := client.Database(database).Collection(col)
	result, err := collection.InsertOne(ctx, doc)
	return result, err
}

func InsertMany(client *mongo.Client, ctx context.Context, database string, col string, docs []interface{}) (*mongo.InsertManyResult, error) {
	collection := client.Database(database).Collection(col)

	result, err := collection.InsertMany(ctx, docs)
	return result, err
}
func FindOne(client *mongo.Client, ctx context.Context, dataBase, col string, filter interface{}) (*mongo.SingleResult, error) {
	collection := client.Database(dataBase).Collection(col)
	result := collection.FindOne(ctx, filter)

	if result.Err() != nil {
		return nil, result.Err()
	}
	return result, nil
}

// Find - Tìm nhiều document
func Find(client *mongo.Client, ctx context.Context, dataBase, col string, filter interface{}, projection interface{}) (*mongo.Cursor, error) {
	collection := client.Database(dataBase).Collection(col)

	opts := options.Find()
	if projection != nil {
		opts.SetProjection(projection)
	}

	return collection.Find(ctx, filter, opts)
}

//func Query(client *mongo.Client, ctx context.Context,
//	dataBase, col string, query, field interface{}) (result *mongo.Cursor, err error) {
//	collection := client.Database(dataBase).Collection(col)
//	result, err = collection.Find(ctx, query, options.Find().SetProjection(field))
//	return
//
//	//var filter, option interface{}
//	//// filter  gets all document,
//	//// with maths field greater that 70
//	//filter = bson.D{
//	//	{"maths", bson.D{{"$gt", 70}}},
//	//}
//	////  option remove id field from all documents
//	//option = bson.D{{"_id", 0}}
//	//// call the query method with client, context,
//	//// database name, collection  name, filter and option
//	//// This method returns momngo.cursor and error if any.
//	//cursor, err := query(client, ctx, "gfg",
//	//	"marks", filter, option)
//	//// handle the errors.
//	//if err != nil {
//	//	panic(err)
//	//var results []bson.D
//	//if err := cursor.All(ctx, &results); err != nil {
//	//	panic(err)
//	//}
//}

func UpdateDocument(client *mongo.Client, ctx context.Context, database string, col string, filter, update interface{}) (result *mongo.UpdateResult, err error) {
	collection := client.Database(database).Collection(col)
	result, err = collection.UpdateMany(ctx, filter, update)
	return result, err
}

func DeleteDocument(client *mongo.Client, ctx context.Context, database string, col string, filter interface{}) (result *mongo.DeleteResult, err error) {
	//query := bson.D{
	//	{"maths", bson.D{{"$gt", 60}}},
	//}
	//// Returns result of deletion and error
	//result, err := deleteOne(client, ctx, "gfg", "marks", query)

	collection := client.Database(database).Collection(col)
	result, err = collection.DeleteOne(ctx, filter)
	return result, err
}
