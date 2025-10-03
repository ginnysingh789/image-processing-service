package endpoints

import (
	"context"
	"encoding/json"
	"fmt"
	"image-processing-service/mypackages/contextPackage"
	"image-processing-service/mypackages/databases/models"
	"io"
	"log"
	"net/http"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"
)

type Signupstructrue struct {
	Username string
	Password string
}

var SignUpCollection *mongo.Collection

func SignUpEndpoint(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := contextPackage.CreateContext()
	defer cancel()
	fmt.Println("Signup request is made ...")
	if r.Method == http.MethodPost {

		//If this the post method
		//Read the body
		body, err := io.ReadAll(r.Body)
		if err != nil {
			fmt.Println("Error in reading the body of reques", err)
			return
		}

		defer r.Body.Close()
		var recievedbody Signupstructrue
		jsonErr := json.Unmarshal(body, &recievedbody)
		if jsonErr != nil {
			fmt.Println("Error in the unmarshal of data", jsonErr)
			return

		}
		//check the request body is empty or not
		if recievedbody.Username == "" || recievedbody.Password == "" {
			http.Error(w, "Missing parameter", http.StatusBadRequest)
			return
		}

		//Put data in the database
		SignUpCollection = models.CreateCollection("signup-data")
		//Hash the password before storing in the database
		hash, err := bcrypt.GenerateFromPassword([]byte(recievedbody.Password), bcrypt.DefaultCost)
		if err != nil {
			fmt.Println("Error in the hash function ...", err)
		}
		newUser := models.SignUpData{
			UserName: recievedbody.Username,
			Password: string(hash),
		}
		//Before putting data in the database check user already exist or not
		filterUser := bson.M{"username": recievedbody.Username}
		err = SignUpCollection.FindOne(ctx, filterUser).Err()
		if err == mongo.ErrNoDocuments {
			_, err := SignUpCollection.InsertOne(context.TODO(), newUser)
			fmt.Fprintf(w, "Sign-up successfully...")

			if err != nil {
				fmt.Println("Error in putting the data in the database", err)
				return
			}

		} else if err != nil {
			log.Fatal("Error in finding the entry in the database \n ", err)
		} else {

			fmt.Fprintf(w, "User already present in the database")
			return

		}

	}

}
