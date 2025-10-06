package helpers

import (
	"image-processing-service/mypackages/databases"

	"go.mongodb.org/mongo-driver/mongo"
)

var SignUpCollection *mongo.Collection

func CreateCollection(collectionName string) *mongo.Collection {
	collection := databases.NewClient.Database("image-processing-service").Collection(collectionName)
	SignUpCollection = collection
	return collection

}
