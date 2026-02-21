package routes

import (
	"github.com/Rituraj-13/workout-tracker/internal/app"
	"github.com/go-chi/chi/v5"
)

func SetupRoutes(app *app.Application) *chi.Mux {
	r := chi.NewRouter()

	// Protected routes - require authentication
	// All routes in this group will require a valid token in the Authorization header
	r.Group(func(r chi.Router){
		// Apply the authentication middleware to all routes in this group
		r.Use(app.Middleware.Authenticate)

		r.Get("/workouts/{id}", app.Middleware.RequireUser(app.WorkoutHandler.HandleGetWorkoutById))
		r.Post("/workouts", app.Middleware.RequireUser(app.WorkoutHandler.HandleCreateWorkout))
		r.Put("/workouts/{id}", app.Middleware.RequireUser(app.WorkoutHandler.HandleUpdateWorkoutById))
		r.Delete("/workouts/{id}", app.Middleware.RequireUser(app.WorkoutHandler.HandleDeleteWorkout))
	})

	// Public routes
	r.Get("/health", app.HealthCheck)
	r.Post("/users/register", app.UserHandler.HandleRegisterUser)
	r.Post("/users/authentication", app.TokenHandler.HandleCreateToken)
	return r 
}
