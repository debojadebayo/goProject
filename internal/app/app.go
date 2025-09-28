package app

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/debojadebayo/goProject/internal/api"
	"github.com/debojadebayo/goProject/internal/store"
)

type Application struct {
	Logger         *log.Logger
	WorkoutHandler *api.WorkoutHandler
	DB             *sql.DB
}

func NewApplication() (*Application, error) {

	pgDB, err := store.Open()
	if err != nil {
		return nil, err
	}

	Logger := log.New(os.Stdout, "", log.Ldate|log.Ltime|log.Lshortfile)

	app := &Application{
		Logger:         Logger,
		WorkoutHandler: api.NewWorkoutHandler(),
		DB:             pgDB,
	}

	return app, nil
}

func (app *Application) HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Status is Ok")
}
