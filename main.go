package main

import (
	"flag"
	"fmt"
	"net/http"
	"time"

	"github.com/Rituraj-13/workout-tracker/internal/app"
	"github.com/Rituraj-13/workout-tracker/internal/routes"
)

func main() {
	var port int
	flag.IntVar(&port, "port", 8080, "Backend Server port")
	flag.Parse()

	app, err := app.NewApplication()
	if err != nil {
		panic(err)
	}
	defer app.DB.Close() // ! Calling the close function at last to avoid loose connections

	app.Logger.Printf("Running on port : %d", port)
	routes := routes.SetupRoutes(app)

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      routes,
		IdleTimeout:  time.Minute,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
	}

	err = server.ListenAndServe()
	if err != nil {
		app.Logger.Fatal(err)
	}
}
