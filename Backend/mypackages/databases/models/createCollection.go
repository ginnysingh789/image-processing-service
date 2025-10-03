package models

import (
	"image-processing-service/mypackages/databases"

	"go.mongodb.org/mongo-driver/mongo"
)

func CreateCollection(collectionName string) *mongo.Collection {
	collection := databases.NewClient.Database("image-processing-service").Collection(collectionName)
	return collection

}
