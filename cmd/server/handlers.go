package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"effective-mobile-test/cmd/server/docs"
	"effective-mobile-test/cmd/server/models"
	"effective-mobile-test/internal/business"
	bizmodels "effective-mobile-test/internal/business/models"
)

type subscriptionService interface {
	Create(ctx context.Context, sub bizmodels.Subscription) (bizmodels.Subscription, error)
	Get(ctx context.Context, id uuid.UUID) (bizmodels.Subscription, error)
	Update(ctx context.Context, id uuid.UUID, sub bizmodels.Subscription) (bizmodels.Subscription, error)
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, limit, offset int) ([]bizmodels.Subscription, error)
	TotalInPeriod(ctx context.Context, from, to bizmodels.Period, userID *uuid.UUID, serviceName *string) (int64, error)
}

type handler struct {
	log *slog.Logger
	svc subscriptionService
}

func newHandler(log *slog.Logger, svc subscriptionService) *handler {
	return &handler{log: log, svc: svc}
}

func (h *handler) health(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (h *handler) openAPISpec(w http.ResponseWriter, _ *http.Request) {
	data, err := docs.OpenAPIYAML()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "openapi not available")
		return
	}
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	_, _ = w.Write(data)
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	var d models.SubscriptionDTO
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	sub, err := models.DtoToSub(d, uuid.Nil)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	created, err := h.svc.Create(r.Context(), sub)
	if err != nil {
		h.log.Error("create subscription", "err", err)
		writeError(w, http.StatusInternalServerError, "could not create subscription")
		return
	}
	writeJSON(w, http.StatusCreated, models.SubToDTO(created))
}

func (h *handler) get(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	sub, err := h.svc.Get(r.Context(), id)
	if errors.Is(err, business.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		h.log.Error("get subscription", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, models.SubToDTO(sub))
}

func (h *handler) update(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var d models.SubscriptionDTO
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}
	sub, err := models.DtoToSub(d, id)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	updated, err := h.svc.Update(r.Context(), id, sub)
	if errors.Is(err, business.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}
	if err != nil {
		h.log.Error("update subscription", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, models.SubToDTO(updated))
}

func (h *handler) delete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		if errors.Is(err, business.ErrNotFound) {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		h.log.Error("delete subscription", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	limit := 50
	offset := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}
	subs, err := h.svc.List(r.Context(), limit, offset)
	if err != nil {
		h.log.Error("list subscriptions", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	out := make([]models.SubscriptionDTO, 0, len(subs))
	for _, s := range subs {
		out = append(out, models.SubToDTO(s))
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *handler) total(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	fromS, toS := q.Get("from"), q.Get("to")
	if fromS == "" || toS == "" {
		writeError(w, http.StatusBadRequest, "from and to query params (MM-YYYY) are required")
		return
	}
	from, err := bizmodels.ParsePeriod(fromS)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid from: "+err.Error())
		return
	}
	to, err := bizmodels.ParsePeriod(toS)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid to: "+err.Error())
		return
	}
	var userID *uuid.UUID
	if v := strings.TrimSpace(q.Get("user_id")); v != "" {
		u, err := uuid.Parse(v)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid user_id")
			return
		}
		userID = &u
	}
	var serviceName *string
	if v := strings.TrimSpace(q.Get("service_name")); v != "" {
		serviceName = &v
	}
	sum, err := h.svc.TotalInPeriod(r.Context(), from, to, userID, serviceName)
	if errors.Is(err, business.ErrInvalidPeriod) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		h.log.Error("total subscriptions", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, models.TotalResponse{Total: sum})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
