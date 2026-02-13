package config

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var DB_URI = "mongodb://localhost:27017"

func ConnectDB() (*mongo.Client, *context.Context, context.CancelFunc, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(DB_URI))
	if err != nil {
		log.Fatal(err)
	}
	errPing := client.Ping(ctx, nil)
	if errPing != nil {
		log.Fatal(errPing)
	}
	return client, &ctx, cancel, nil
}

func DisconnectDB(client *mongo.Client, ctx *context.Context, cancelFunc context.CancelFunc) {
	defer cancelFunc()
	defer func() {
		err := client.Disconnect(*ctx)
		if err != nil {
			log.Fatal(err)
		}
	}()
}

//func Ping(client *mongo.Client, ctx context.Context) error {
//	if err := client.Ping(ctx, readpref.Primary()); err != nil {
//		return err
//	}
//	fmt.Println("connected successfully")
//	return nil
//}
