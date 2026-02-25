package handler

import (
	"net/http"
	"strconv"

	"github.com/domain-watcher/api/internal/model"
	"github.com/domain-watcher/api/internal/repo"
)

type DomainHandler struct {
	domains    *repo.DomainRepo
	subdomains *repo.SubdomainRepo
}

func NewDomainHandler(d *repo.DomainRepo, s *repo.SubdomainRepo) *DomainHandler {
	return &DomainHandler{domains: d, subdomains: s}
}

func (h *DomainHandler) List(w http.ResponseWriter, _ *http.Request) {
	domains, err := h.domains.List()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, model.ErrorResponse{Error: "internal error"})
		return
	}
	if domains == nil {
		domains = []model.RootDomain{}
	}
	writeJSON(w, http.StatusOK, domains)
}

func (h *DomainHandler) Records(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, model.ErrorResponse{Error: "invalid id"})
		return
	}

	exists, err := h.domains.Exists(id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, model.ErrorResponse{Error: "internal error"})
		return
	}
	if !exists {
		writeJSON(w, http.StatusNotFound, model.ErrorResponse{Error: "domain not found"})
		return
	}

	records, err := h.subdomains.ListByDomainID(id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, model.ErrorResponse{Error: "internal error"})
		return
	}
	if records == nil {
		records = []model.Subdomain{}
	}
	writeJSON(w, http.StatusOK, records)
}
