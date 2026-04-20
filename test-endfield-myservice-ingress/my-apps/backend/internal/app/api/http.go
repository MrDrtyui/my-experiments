package api

import (
	"context"
	"encoding/json"
	"main/ent"
	"main/ent/pong"
	"net/http"

	_ "github.com/lib/pq"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/labstack/gommon/log"
)

func Run() {
	app := NewApp()

	log.Info("Starting api server on port", app.Config.Http.Port)

	r := chi.NewRouter()
	r.Use(middleware.Logger)

	client, err := ent.Open(
		"postgres",
		app.Config.DataBase.Url,
	)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	ctx := context.Background()

	if err := client.Schema.Create(ctx); err != nil {
		log.Fatal(err)
	}

	r.Get("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("pong"))
	})

	r.Post("/pong", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Message string `json:"message"`
		}

		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		p, err := client.Pong.
			Create().
			SetMessage(body.Message).
			Save(ctx)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(p)
	})

	r.Get("/pong", func(w http.ResponseWriter, r *http.Request) {
		pongs, err := client.Pong.
			Query().
			Order(ent.Desc(pong.FieldID)).
			All(ctx)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(pongs)
	})

	http.ListenAndServe(app.Config.Http.Port, r)
}
