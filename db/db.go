package db

import (
	"context"
	"log"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	clientInstance *mongo.Client
	clientOnce     sync.Once
)

func GetMongoClient() *mongo.Client {
	clientOnce.Do(func() {
		clientOptions := options.Client().ApplyURI("mongodb://localhost:27017")

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		client, err := mongo.Connect(ctx, clientOptions)

		if err != nil {
			log.Fatal(err)
		}

		if err := client.Ping(ctx, nil); err != nil {
			log.Fatal("Mongo ping error:", err)
		}

		clientInstance = client
		log.Println("✅ MongoDB connected successfully")
	})

	return clientInstance
}
