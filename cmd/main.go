package main

import (
	"log"
	"github/berryboylb/repelio/app"
)

func main() {
	app := app.InitializeApp()
	port := ":3000"
	log.Fatal(app.Listen(port))
}


//TODO: use oauth to request for user repos
//TODO: add a simple ui to display the data