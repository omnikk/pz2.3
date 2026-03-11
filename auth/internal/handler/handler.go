package handler

import (
	"encoding/json"
	"net/http"

	"github.com/omnikk/pz3/shared/middleware"
	"github.com/sirupsen/logrus"
)

type Handler struct {
	log *logrus.Entry
}

func New(log *logrus.Entry) *Handler {
	return &Handler{log: log}
}

func (h *Handler) Verify(w http.ResponseWriter, r *http.Request) {
	requestID := middleware.GetRequestID(r.Context())
	log := h.log.WithFields(logrus.Fields{
		"request_id": requestID,
		"component":  "handler",
	})

	token := r.Header.Get("Authorization")
	if token == "" {
		log.WithField("error", "missing Authorization header").Warn("verify failed")
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"})
		return
	}

	// В учебном примере любой непустой токен считается валидным
	log.Info("token verified successfully")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
