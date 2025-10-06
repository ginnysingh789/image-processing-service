package helpers

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

func CheckUserCredential(username string, password string) string {
	var result struct {
		Password string `bson:"password"`
	}

	err := SignUpCollection.FindOne(
		context.TODO(),
		bson.M{"username": username},
		options.FindOne().SetProjection(bson.M{"password": 1, "_id": 0}),
	).Decode(&result)
	if err != nil {
		return "User does not exist -> first go and sign up"
	}

	storedHash := result.Password
	err = bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password))
	if err != nil {
		return "Password is INCORRECT"
	}
	//Genreate and return JWT
	token, err := GenerateToken(username)
	if err != nil {
		fmt.Println("Error in generating the token ")
		return err.Error()
	}
	return token
}
