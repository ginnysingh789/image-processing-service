package main

import (
	"fmt"
	"image-processing-service/mypackages/databases"
	"image-processing-service/mypackages/endpoints"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func main() {

	//Before loading/start the project load the environment variable
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file", err)
	}
	databases.ConnectMongoDB()
	//Create a simple http server
	http.HandleFunc("/", endpoints.RootEndpoint)
	http.HandleFunc("/signup", endpoints.SignUpEndpoint)
	http.HandleFunc("/health", endpoints.HealthEndpoint)
	fmt.Println("Server running at ->http://localhost:3000")
	err = http.ListenAndServe(":3000", nil)
	if err != nil {
		fmt.Println("Error in starting the server ", err)
	}

}
