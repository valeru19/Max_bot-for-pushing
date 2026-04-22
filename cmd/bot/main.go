package main

import (
	"context"
	"log"
	"net/http"

	"maxbot/internal/bot"
	"maxbot/internal/config"
	"maxbot/internal/platform/maxapi"
	"maxbot/internal/services/broadcast"
	"maxbot/internal/services/members"
)

func main() {
	cfg := config.MustLoad()

	client := maxapi.NewClient(cfg)
	memberService := members.NewService(client)
	broadcastService := broadcast.NewService(client, cfg.RequestDelay)

	app, err := bot.NewApp(
		client,
		memberService,
		broadcastService,
		cfg.CommandPolicies,
		cfg.WelcomeMessage,
		cfg.BroadcastMessage,
	)
	if err != nil {
		log.Fatalf("bot configuration error: %v", err)
	}

	startMetricsServer(cfg.MetricsAddr, app)

	if err = app.Run(context.Background()); err != nil {
		log.Fatalf("bot stopped with error: %v", err)
	}
}

func startMetricsServer(addr string, app *bot.App) {
	if addr == "" {
		return
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		_, _ = w.Write([]byte(app.RenderPrometheusMetrics()))
	})
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	go func() {
		log.Printf("metrics server listening on %s", addr)
		if err := http.ListenAndServe(addr, mux); err != nil {
			log.Printf("metrics server stopped: %v", err)
		}
	}()
}
