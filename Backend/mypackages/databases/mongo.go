package databases

import (
	"fmt"
	"image-processing-service/mypackages/contextPackage"
	"os"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var NewClient *mongo.Client
var err error

func ConnectMongoDB() {

	fmt.Println("Inside the  mongodb Function")
	//Create cilent
	NewClient, err = mongo.NewClient(options.Client().ApplyURI(os.Getenv("MONGO_URI")))
	if err != nil {
		fmt.Println("Error in generating the mongo cilent ... ", err)
		return
	}
	ctx, cancel := contextPackage.CreateContext()
	defer cancel()
	err = NewClient.Connect(ctx)
	if err != nil {
		fmt.Println("Error in connecting the database ...", err)
		return
	}
	err = NewClient.Ping(ctx, nil)
	if err != nil {
		fmt.Println("error in pinging the database ...", err)
		return
	}
	fmt.Println("Database connected")

}
