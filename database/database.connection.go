package database

import (
	"fmt"
	"log"
	"os"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func DBInstance() *mongo.Client {
	err := godotenv.Load(".env")

	if err != nil {
		log.Println("Warning : could not load env")
	}

	mongodbUri := os.Getenv("MONGODB_URI")

	if mongodbUri == ""  { 
		log.Fatal("Mongodb_URI not set !")
	}

	fmt.Println("Mongodb URL:" , mongodbUri)

	clientOptions := options.Client().ApplyURI(mongodbUri)

	client, err := mongo.Connect(clientOptions)

	if err != nil {
		return  nil
	}
	return client;
}

var Client *mongo.Client = DBInstance()

func OpenCollection(collectionName string) *mongo.Collection {
	err := godotenv.Load(".env")

    fmt.Println(err)

	if err != nil {
		log.Println("Warning : could not load env")
	}

	databaseName := os.Getenv("DATABASE_NAME")

	fmt.Println("DATABASE_NAME" , databaseName)

	collection := Client.Database(databaseName).Collection(collectionName)

	if collection == nil {
		return nil;
	}

	return collection
}