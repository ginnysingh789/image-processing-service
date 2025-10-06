package helpers

import (
	"fmt"
	"image-processing-service/mypackages/contextPackage"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func CheckUserExit(username string) bool {

	//If the login hit first you have to handle
	ctx, cancel := contextPackage.CreateContext()
	defer cancel()
	filterUser := bson.M{"username": username}
	err := SignUpCollection.FindOne(ctx, filterUser).Err()
	if err == mongo.ErrNoDocuments {
		return false
	} else if err != nil {

		fmt.Println("Error in the finding the elemeent ...", err)
	}
	return true

}
