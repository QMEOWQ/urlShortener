package main

import "github.com/QMEOWQ/urlShortener/application"

func main() {
	// var app *application.Application
	// var err error

	app, err := application.InitApp("./config/config.yaml")
	if err != nil {
		panic(err)
	}

	app.Start()
}
