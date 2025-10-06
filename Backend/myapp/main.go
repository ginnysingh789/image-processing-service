package main

import (
	"fmt"
	"image-processing-service/mypackages/databases"
	"image-processing-service/mypackages/endpoints"
	"log"

	"github.com/gofiber/fiber"
	"github.com/gofiber/fiber/v2"
	"github.com/joho/godotenv"
)

func main() {
	app := fiber.New()

	//Before loading/start the project load the environment variable
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file", err)
	}
	databases.ConnectMongoDB()

	//Create a simple http server
	app.Get("/", endpoints.RootEndpoint)
	app.Post("/signup", endpoints.SignUpEndpoint)
	app.Get("/health", endpoints.HealthEndpoint)
	app.Post("/login", endpoints.LoginEndPoint)
	fmt.Println("Server running at ->http://localhost:3000")
	if err := app.listen(":3000"); err != nil {

		log.Fatalf("Error in starting the server %s", &err)
	}

}
