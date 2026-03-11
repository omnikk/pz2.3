package main

import (
	"net/http"

	"github.com/omnikk/pz3/shared/logger"
	"github.com/omnikk/pz3/shared/middleware"
	"github.com/omnikk/pz3/tasks/internal/handler"
)

func main() {
	log := logger.New("tasks")
	h := handler.New(log, "http://localhost:8081")

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/tasks", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.ListTasks(w, r)
		case http.MethodPost:
			h.CreateTask(w, r)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	})

	chain := middleware.RequestID(middleware.AccessLog(log)(mux))

	log.Info("tasks service starting on :8082")
	if err := http.ListenAndServe(":8082", chain); err != nil {
		log.WithField("error", err.Error()).Fatal("server failed")
	}
}
