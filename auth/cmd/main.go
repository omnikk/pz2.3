package main

import (
	"net/http"

	"github.com/omnikk/pz3/auth/internal/handler"
	"github.com/omnikk/pz3/shared/logger"
	"github.com/omnikk/pz3/shared/middleware"
)

func main() {
	log := logger.New("auth")
	h := handler.New(log)

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/auth/verify", h.Verify)

	chain := middleware.RequestID(middleware.AccessLog(log)(mux))

	log.Info("auth service starting on :8081")
	if err := http.ListenAndServe(":8081", chain); err != nil {
		log.WithField("error", err.Error()).Fatal("server failed")
	}
}
