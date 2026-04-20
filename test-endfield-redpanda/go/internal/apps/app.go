package apps

import (
	"context"
	"log/slog"
	"main/internal/config"
	"main/internal/transport/kafka"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/twmb/franz-go/pkg/kgo"
)

type App struct {
	Cfg    *config.Config
	Logger *slog.Logger
}

func NewApp(cfg *config.Config, logger *slog.Logger) *App {
	return &App{
		Cfg:    cfg,
		Logger: logger,
	}
}

func (a *App) Run() {
	a.Logger.Info("Starting application", "app_name", a.Cfg.App.Name, "port", a.Cfg.App.Port)

	kafkacl, err := kafka.NewClient(a.Cfg.Kafka, a.Logger)
	if err != nil {
		a.Logger.Error("Failed to create Kafka client", "error", err)
		return
	}

	produce := kafka.NewProducer(kafkacl)

	consumer := kafka.NewConsumer(kafkacl, func(ctx context.Context, record *kgo.Record) error {
		a.Logger.Info("message", "topic", record.Topic, "value", string(record.Value), "offset", record.Offset)
		return nil
	})

	ctx := context.Background()

	go func() {
		if err := consumer.Run(ctx); err != nil {
			a.Logger.Error("Failed to run Kafka consumer", "error", err)
			return
		}
	}()

	if err := produce.Send(ctx, a.Cfg.Kafka.Topic, []byte("piska")); err != nil {
		a.Logger.Error(err.Error())
	}

	chi := chi.NewRouter()
	chi.Get("/test/", func(w http.ResponseWriter, r *http.Request) {
		err := produce.Send(ctx, a.Cfg.Kafka.Topic, []byte("test"))
		if err != nil {
			a.Logger.Error(err.Error())
			http.Error(w, "Failed to send message", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Message sent"))
	})

	http.ListenAndServe(a.Cfg.App.Port, chi)
}
