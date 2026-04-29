package main

import (
	"github.com/joho/godotenv"
	"github/berryboylb/repelio/app"
	"log"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	app := app.InitializeApp()
	port := ":3000"
	log.Fatal(app.Listen(port))
}

//TODO: use oauth to request for user repos
//TODO: add a simple ui to display the data
