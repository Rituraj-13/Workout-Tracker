package app

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/Rituraj-13/workout-tracker/internal/api"
	"github.com/Rituraj-13/workout-tracker/internal/middleware"
	"github.com/Rituraj-13/workout-tracker/internal/store"
	"github.com/Rituraj-13/workout-tracker/migrations"
)

type Application struct {
	Logger         *log.Logger
	WorkoutHandler *api.WorkoutHandler
	UserHandler    *api.UserHandler
	TokenHandler   *api.TokenHandler
	Middleware     middleware.UserMiddleware
	DB             *sql.DB
}

func NewApplication() (*Application, error) {
	pgDb, err := store.Open()
	if err != nil {
		return nil, err
	}

	err = store.MigrateFS(pgDb, migrations.FS, ".")
	if err != nil {
		panic(err)
	}

	Logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	// Stores - DB Layer
	workoutStore := store.NewPostgresWorkoutStore(pgDb)
	userStore := store.NewPostgresUserStore(pgDb)
	tokenStore := store.NewPostgresTokenStore(pgDb)
	// Handlers - API Layer
	workoutHandler := api.NewWorkoutHandler(workoutStore, Logger)
	userHandler := api.NewUserHandler(userStore, Logger)
	tokenHandler := api.NewTokenHandler(tokenStore, userStore, Logger)
	middlewareHandler := middleware.UserMiddleware{UserStore: userStore}
	return &Application{
		Logger:         Logger,
		WorkoutHandler: workoutHandler,
		UserHandler:    userHandler,
		TokenHandler:   tokenHandler,
		Middleware:     middlewareHandler,
		DB:             pgDb,
	}, nil
}

func (a *Application) HealthCheck(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Status is available !\n")
}
