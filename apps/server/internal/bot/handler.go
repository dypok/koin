package bot

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"koin/server/internal/auth"
	"koin/server/internal/response"
)

type ClaimsGetter func(r *http.Request) *auth.JWTClaims

type Handler struct {
	service      *Service
	pool         *pgxpool.Pool
	claimsGetter ClaimsGetter
}

func NewHandler(service *Service, pool *pgxpool.Pool, claimsGetter ClaimsGetter) *Handler {
	return &Handler{
		service:      service,
		pool:         pool,
		claimsGetter: claimsGetter,
	}
}

func (h *Handler) resolveProfileID(r *http.Request, userID uuid.UUID) (uuid.UUID, error) {
	if hStr := r.Header.Get("X-Profile-ID"); hStr != "" {
		if pID, err := uuid.Parse(strings.TrimSpace(hStr)); err == nil {
			var owns bool
			_ = h.pool.QueryRow(r.Context(), `SELECT EXISTS (SELECT 1 FROM koin_auth.profiles WHERE id = $1 AND user_id = $2)`, pID, userID).Scan(&owns)
			if owns {
				return pID, nil
			}
		}
	}
	var pID uuid.UUID
	err := h.pool.QueryRow(r.Context(), `SELECT id FROM koin_auth.profiles WHERE user_id = $1 ORDER BY created_at ASC LIMIT 1`, userID).Scan(&pID)
	return pID, err
}

func (h *Handler) parseUserID(r *http.Request) (uuid.UUID, bool) {
	claims := h.claimsGetter(r)
	if claims == nil {
		return uuid.Nil, false
	}
	userID, err := uuid.Parse(strings.TrimSpace(claims.UserID))
	if err != nil {
		return uuid.Nil, false
	}
	return userID, true
}

func (h *Handler) Status(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.parseUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "No autenticado")
		return
	}
	st, err := h.service.Status(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error al obtener estado del bot")
		return
	}
	response.JSON(w, http.StatusOK, st)
}

func (h *Handler) CreateLinkCode(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.parseUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "No autenticado")
		return
	}
	profileID, err := h.resolveProfileID(r, userID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Perfil no encontrado")
		return
	}
	var req CreateLinkCodeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload inválido")
		return
	}
	link, err := h.service.CreateLinkCode(r.Context(), userID, profileID, req.Provider)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.JSON(w, http.StatusCreated, link)
}

func (h *Handler) ListLinks(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.parseUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "No autenticado")
		return
	}
	st, err := h.service.Status(r.Context(), userID)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Error al listar vínculos")
		return
	}
	response.JSON(w, http.StatusOK, st.Links)
}

func (h *Handler) UpdateLink(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.parseUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "No autenticado")
		return
	}
	linkID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID inválido")
		return
	}
	var req UpdateLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload inválido")
		return
	}
	link, err := h.service.UpdateLink(r.Context(), linkID, userID, req)
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, link)
}

func (h *Handler) Unlink(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.parseUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "No autenticado")
		return
	}
	linkID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "ID inválido")
		return
	}
	if err := h.service.Unlink(r.Context(), linkID, userID); err != nil {
		response.Error(w, http.StatusNotFound, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, map[string]bool{"unlinked": true})
}

func (h *Handler) Simulate(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.parseUserID(r)
	if !ok {
		response.Error(w, http.StatusUnauthorized, "No autenticado")
		return
	}
	profileID, err := h.resolveProfileID(r, userID)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Perfil no encontrado")
		return
	}
	var req SimulateMessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Payload inválido")
		return
	}
	reply, err := h.service.Simulate(r.Context(), userID, profileID, req)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	response.JSON(w, http.StatusOK, reply)
}

// TelegramWebhook handles incoming Telegram Bot API updates.
func (h *Handler) TelegramWebhook(w http.ResponseWriter, r *http.Request) {
	if !h.service.telegram.VerifySecretHeader(r.Header.Get("X-Telegram-Bot-Api-Secret-Token")) {
		response.Error(w, http.StatusUnauthorized, "Firma de webhook Telegram inválida")
		return
	}

	var update struct {
		Message *struct {
			Chat struct {
				ID int64 `json:"id"`
			} `json:"chat"`
			From struct {
				Username string `json:"username"`
			} `json:"from"`
			Text  string `json:"text"`
			Voice *struct {
				FileID string `json:"file_id"`
			} `json:"voice"`
			Audio *struct {
				FileID string `json:"file_id"`
			} `json:"audio"`
		} `json:"message"`
		CallbackQuery *struct {
			ID   string `json:"id"`
			Data string `json:"data"`
			From struct {
				Username string `json:"username"`
			} `json:"from"`
			Message struct {
				Chat struct {
					ID int64 `json:"id"`
				} `json:"chat"`
			} `json:"message"`
		} `json:"callback_query"`
	}

	if err := json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(&update); err != nil {
		response.JSON(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}

	if update.CallbackQuery != nil {
		cb := update.CallbackQuery
		chatID := strconv.FormatInt(cb.Message.Chat.ID, 10)
		go func() {
			ctx := context.Background()
			h.service.telegram.AnswerCallback(ctx, cb.ID)
			if _, err := h.service.HandleIncoming(ctx, "telegram", chatID, cb.From.Username, "", cb.Data, nil, ""); err != nil {
				log.Printf("[Koin Telegram] callback error: %v", err)
			}
		}()
	} else if update.Message != nil {
		msg := update.Message
		chatID := strconv.FormatInt(msg.Chat.ID, 10)
		var fileID string
		if msg.Voice != nil {
			fileID = msg.Voice.FileID
		} else if msg.Audio != nil {
			fileID = msg.Audio.FileID
		}
		go func() {
			ctx := context.Background()
			var audioBytes []byte
			var filename string
			if fileID != "" {
				if data, fp, err := h.service.telegram.DownloadFile(ctx, fileID); err == nil {
					audioBytes = data
					filename = fp
				}
			}
			if _, err := h.service.HandleIncoming(ctx, "telegram", chatID, msg.From.Username, msg.Text, "", audioBytes, filename); err != nil {
				log.Printf("[Koin Telegram] message error: %v", err)
			}
		}()
	}

	response.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// WhatsAppVerifyWebhook answers Meta's GET verification challenge.
func (h *Handler) WhatsAppVerifyWebhook(w http.ResponseWriter, r *http.Request) {
	mode := r.URL.Query().Get("hub.mode")
	token := r.URL.Query().Get("hub.verify_token")
	challenge := r.URL.Query().Get("hub.challenge")

	if mode == "subscribe" && h.service.whatsapp.VerifyToken != "" && token == h.service.whatsapp.VerifyToken {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(challenge))
		return
	}
	response.Error(w, http.StatusForbidden, "Verificación de webhook WhatsApp inválida")
}

// WhatsAppWebhook processes Meta WhatsApp Cloud API messages, interactive replies and voice notes.
func (h *Handler) WhatsAppWebhook(w http.ResponseWriter, r *http.Request) {
	rawBody, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		response.JSON(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}
	if !h.service.whatsapp.VerifySignature(rawBody, r.Header.Get("X-Hub-Signature-256")) {
		response.Error(w, http.StatusUnauthorized, "Firma de webhook WhatsApp inválida")
		return
	}

	var payload struct {
		Entry []struct {
			Changes []struct {
				Value struct {
					Contacts []struct {
						Profile struct {
							Name string `json:"name"`
						} `json:"profile"`
					} `json:"contacts"`
					Messages []struct {
						From string `json:"from"`
						Type string `json:"type"`
						Text *struct {
							Body string `json:"body"`
						} `json:"text"`
						Audio *struct {
							ID string `json:"id"`
						} `json:"audio"`
						Interactive *struct {
							ButtonReply *struct {
								ID string `json:"id"`
							} `json:"button_reply"`
						} `json:"interactive"`
					} `json:"messages"`
				} `json:"value"`
			} `json:"changes"`
		} `json:"entry"`
	}

	if err := json.Unmarshal(rawBody, &payload); err == nil {
		for _, entry := range payload.Entry {
			for _, change := range entry.Changes {
				username := ""
				if len(change.Value.Contacts) > 0 {
					username = change.Value.Contacts[0].Profile.Name
				}
				for _, m := range change.Value.Messages {
					from := m.From
					text := ""
					cbData := ""
					audioID := ""
					if m.Text != nil {
						text = m.Text.Body
					}
					if m.Interactive != nil && m.Interactive.ButtonReply != nil {
						cbData = m.Interactive.ButtonReply.ID
					}
					if m.Audio != nil {
						audioID = m.Audio.ID
					}
					go func() {
						ctx := context.Background()
						var audioBytes []byte
						var ext string
						if audioID != "" {
							if data, fn, err := h.service.whatsapp.DownloadMedia(ctx, audioID); err == nil {
								audioBytes = data
								ext = fn
							}
						}
						if _, err := h.service.HandleIncoming(ctx, "whatsapp", from, username, text, cbData, audioBytes, ext); err != nil {
							log.Printf("[Koin WhatsApp] message error: %v", err)
						}
					}()
				}
			}
		}
	}

	response.JSON(w, http.StatusOK, map[string]bool{"ok": true})
}
