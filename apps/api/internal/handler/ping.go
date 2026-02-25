package handler

import (
	"fmt"
	"math/rand"
	"net/http"
	"strconv"

	"github.com/domain-watcher/api/internal/model"
	"github.com/domain-watcher/api/internal/repo"
)

type PingHandler struct {
	subdomains *repo.SubdomainRepo
}

func NewPingHandler(s *repo.SubdomainRepo) *PingHandler {
	return &PingHandler{subdomains: s}
}

func (h *PingHandler) Ping(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "invalid id"})
		return
	}

	exists, err := h.subdomains.Exists(id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, model.ErrorResponse{Error: "internal error"})
		return
	}
	if !exists {
		writeJSON(w, http.StatusNotFound, model.ErrorResponse{Error: "record not found"})
		return
	}

	// ~70% chance of success
	if rand.Float64() < 0.7 {
		latency := rand.Intn(100) + 1
		writeJSON(w, http.StatusOK, model.PingResponse{
			Status:  "ok",
			Latency: fmt.Sprintf("%dms", latency),
		})
	} else {
		writeJSON(w, http.StatusOK, model.PingResponse{
			Status: "timeout",
		})
	}
}
