package routes

import (
	"github.com/debojadebayo/goProject/internal/api"
	"github.com/debojadebayo/goProject/internal/app"
	"github.com/go-chi/chi/v5"
)

func SetupRoutes(app *app.Application) *chi.Mux {
	r := chi.NewRouter()
	r.Get("/health", app.HealthCheckHandler)

	workoutHandler := api.NewWorkoutHandler()
	r.Get("/workout/{id}", workoutHandler.HandleGetWorkoutByID)
	r.Post("/workout", workoutHandler.HandleCreateWorkout)

	return r
}
