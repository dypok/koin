package goals

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"koin/server/internal/auth"
	"koin/server/internal/models"
	"koin/server/internal/response"
)

type ClaimsGetter func(r *http.Request) *auth.JWTClaims

type Handler struct {
	service      *Service
	pool         *pgxpool.Pool
	claimsGetter ClaimsGetter
}

func NewHandler(service *Service, pool *pgxpool.Pool, claimsGetter ClaimsGetter) *Handler {
	return &Handler{service: service, pool: pool, claimsGetter: claimsGetter}
}

func (h *Handler) resolveProfileID(r *http.Request, userID uuid.UUID) (uuid.UUID, error) {
	if hStr := r.Header.Get("X-Profile-ID"); hStr != "" {
		if pID, err := uuid.Parse(strings.TrimSpace(hStr)); err == nil {
			var count int
			if err := h.pool.QueryRow(r.Context(), `SELECT COUNT(*) FROM koin_auth.profiles WHERE id = $1 AND user_id = $2`, pID, userID).Scan(&count); err == nil && count > 0 {
				return pID, nil
			}
		}
	}
	if qStr := r.URL.Query().Get("profileId"); qStr != "" {
		if pID, err := uuid.Parse(strings.TrimSpace(qStr)); err == nil {
			var count int
			if err := h.pool.QueryRow(r.Context(), `SELECT COUNT(*) FROM koin_auth.profiles WHERE id = $1 AND user_id = $2`, pID, userID).Scan(&count); err == nil && count > 0 {
				return pID, nil
			}
		}
	}
	var first uuid.UUID
	if err := h.pool.QueryRow(r.Context(), `SELECT id FROM koin_auth.profiles WHERE user_id = $1 ORDER BY created_at ASC LIMIT 1`, userID).Scan(&first); err == nil {
		return first, nil
	}
	return uuid.Nil, errors.New("no se encontró un perfil activo válido")
}

func (h *Handler) getAuthenticatedProfile(r *http.Request) (uuid.UUID, error) {
	claims := h.claimsGetter(r)
	if claims == nil || claims.UserID == "" {
		return uuid.Nil, errors.New("no autenticado")
	}
	userID, err := uuid.Parse(claims.UserID)
	if err != nil {
		return uuid.Nil, errors.New("token inválido")
	}
	return h.resolveProfileID(r, userID)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	profileID, err := h.getAuthenticatedProfile(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, err.Error())
		return
	}
	items, err := h.service.List(r.Context(), profileID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error al consultar metas de ahorro")
		return
	}
	response.JSON(w, http.StatusOK, items)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	profileID, err := h.getAuthenticatedProfile(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, err.Error())
		return
	}
	var req models.CreateSavingsGoalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Cuerpo de solicitud inválido")
		return
	}
	g, err := h.service.Create(r.Context(), profileID, req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusCreated, "Meta de ahorro creada", g)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	profileID, err := h.getAuthenticatedProfile(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, err.Error())
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID de meta inválido")
		return
	}
	var req models.UpdateSavingsGoalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Cuerpo de solicitud inválido")
		return
	}
	g, err := h.service.Update(r.Context(), id, profileID, req)
	if err != nil {
		if errors.Is(err, ErrGoalNotFound) {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Meta actualizada", g)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	profileID, err := h.getAuthenticatedProfile(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, err.Error())
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID de meta inválido")
		return
	}
	if err := h.service.Delete(r.Context(), id, profileID); err != nil {
		if errors.Is(err, ErrGoalNotFound) {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.Error(w, http.StatusInternalServerError, "Error al eliminar la meta")
		return
	}
	response.Success(w, http.StatusOK, "Meta eliminada", nil)
}

func (h *Handler) Contribute(w http.ResponseWriter, r *http.Request) {
	profileID, err := h.getAuthenticatedProfile(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, err.Error())
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID de meta inválido")
		return
	}
	var req models.GoalContributionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Cuerpo de solicitud inválido")
		return
	}
	goal, contrib, err := h.service.Contribute(r.Context(), id, profileID, req)
	if err != nil {
		if errors.Is(err, ErrGoalNotFound) {
			response.Error(w, http.StatusNotFound, err.Error())
			return
		}
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.Success(w, http.StatusOK, "Movimiento de meta registrado", map[string]any{
		"goal":         goal,
		"contribution": contrib,
	})
}

func (h *Handler) ListContributions(w http.ResponseWriter, r *http.Request) {
	profileID, err := h.getAuthenticatedProfile(r)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, err.Error())
		return
	}
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID de meta inválido")
		return
	}
	items, err := h.service.ListContributions(r.Context(), id, profileID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error al consultar historial de aportes")
		return
	}
	response.JSON(w, http.StatusOK, items)
}
