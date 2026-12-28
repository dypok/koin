package bot

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"koin/server/internal/accounts"
	"koin/server/internal/analytics"
	"koin/server/internal/budgets"
	"koin/server/internal/categories"
	"koin/server/internal/goals"
	"koin/server/internal/models"
	"koin/server/internal/profiles"
	"koin/server/internal/recurring"
	"koin/server/internal/transactions"
)

const otpAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

type Service struct {
	repo         *Repository
	profilesSvc  *profiles.Service
	accountsSvc  *accounts.Service
	categoriesSvc *categories.Service
	txSvc        *transactions.Service
	budgetsSvc   *budgets.Service
	goalsSvc     *goals.Service
	recurringSvc *recurring.Service
	analyticsSvc *analytics.Service
	telegram     *TelegramClient
	whatsapp     *WhatsAppClient
	stt          *STTClient
}

func NewService(
	repo *Repository,
	profilesSvc *profiles.Service,
	accountsSvc *accounts.Service,
	categoriesSvc *categories.Service,
	txSvc *transactions.Service,
	budgetsSvc *budgets.Service,
	goalsSvc *goals.Service,
	recurringSvc *recurring.Service,
	analyticsSvc *analytics.Service,
	telegram *TelegramClient,
	whatsapp *WhatsAppClient,
	stt *STTClient,
) *Service {
	return &Service{
		repo:          repo,
		profilesSvc:   profilesSvc,
		accountsSvc:   accountsSvc,
		categoriesSvc: categoriesSvc,
		txSvc:         txSvc,
		budgetsSvc:    budgetsSvc,
		goalsSvc:      goalsSvc,
		recurringSvc:  recurringSvc,
		analyticsSvc:  analyticsSvc,
		telegram:      telegram,
		whatsapp:      whatsapp,
		stt:           stt,
	}
}

func generateOTP(length int) (string, error) {
	b := make([]byte, length)
	max := big.NewInt(int64(len(otpAlphabet)))
	for i := range b {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		b[i] = otpAlphabet[n.Int64()]
	}
	return string(b), nil
}

func (s *Service) Status(ctx context.Context, userID uuid.UUID) (*BotStatusResponse, error) {
	links, err := s.repo.ListByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	// Hide internal simulator pseudo-link from external channels list
	visible := make([]BotLink, 0, len(links))
	for _, l := range links {
		if l.ExternalChatID != nil && strings.HasPrefix(*l.ExternalChatID, "sim:") {
			continue
		}
		if l.Provider == "telegram" && l.OTPCode != nil && s.telegram.Username != "" {
			l.DeepLink = fmt.Sprintf("https://t.me/%s?start=%s", s.telegram.Username, *l.OTPCode)
		}
		visible = append(visible, l)
	}
	return &BotStatusResponse{
		TelegramConfigured:  s.telegram.IsConfigured(),
		TelegramBotUsername: s.telegram.Username,
		WhatsAppConfigured:  s.whatsapp.IsConfigured(),
		STTConfigured:       s.stt.IsConfigured(),
		Links:               visible,
	}, nil
}

func (s *Service) CreateLinkCode(ctx context.Context, userID, profileID uuid.UUID, provider string) (*BotLink, error) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	if provider != "telegram" && provider != "whatsapp" {
		return nil, errors.New("proveedor inválido: usa 'telegram' o 'whatsapp'")
	}
	otp, err := generateOTP(6)
	if err != nil {
		return nil, err
	}
	expiresAt := time.Now().UTC().Add(15 * time.Minute)
	link, err := s.repo.CreatePendingLink(ctx, userID, profileID, provider, otp, expiresAt)
	if err != nil {
		return nil, err
	}
	if provider == "telegram" && s.telegram.Username != "" {
		link.DeepLink = fmt.Sprintf("https://t.me/%s?start=%s", s.telegram.Username, otp)
	}
	return link, nil
}

func (s *Service) UpdateLink(ctx context.Context, linkID, userID uuid.UUID, req UpdateLinkRequest) (*BotLink, error) {
	return s.repo.UpdateLink(ctx, linkID, userID, req)
}

func (s *Service) Unlink(ctx context.Context, linkID, userID uuid.UUID) error {
	return s.repo.RevokeLink(ctx, linkID, userID)
}

// Simulate executes the full interactive bot pipeline for an authenticated web user without external tokens.
func (s *Service) Simulate(ctx context.Context, userID, profileID uuid.UUID, req SimulateMessageRequest) (BotReply, error) {
	link, err := s.repo.EnsureSimulatorLink(ctx, userID, profileID)
	if err != nil {
		return BotReply{}, err
	}
	if strings.TrimSpace(req.CallbackData) != "" {
		return s.handleCallback(ctx, link, strings.TrimSpace(req.CallbackData)), nil
	}
	return s.handleText(ctx, link, strings.TrimSpace(req.Text), "text"), nil
}

// HandleIncoming processes real Telegram/WhatsApp webhook messages, audio notes and inline callbacks.
func (s *Service) HandleIncoming(ctx context.Context, provider, chatID, username, text, callbackData string, audioBytes []byte, audioFilename string) (BotReply, error) {
	text = strings.TrimSpace(text)
	callbackData = strings.TrimSpace(callbackData)

	// 1. Check if the user is trying to bind their chat via /start <OTP> or VINCULAR <OTP>
	if callbackData == "" && text != "" {
		intent := ParseNaturalLanguage(text, time.Now())
		if intent.Kind == "command" && intent.Command == "start" && len(intent.CommandArg) == 6 {
			otp := strings.ToUpper(strings.TrimSpace(intent.CommandArg))
			bound, err := s.repo.BindByOTP(ctx, provider, otp, chatID, username)
			if err != nil {
				return BotReply{Text: "Código inválido o expirado. Genera uno nuevo en Koin > Configuración > Bot Mensajería."}, nil
			}
			reply := s.buildWelcomeReply(ctx, bound)
			s.sendOutbound(ctx, provider, chatID, reply)
			return reply, nil
		}
	}

	// 2. Resolve existing link
	link, err := s.repo.FindLinkedByChat(ctx, provider, chatID)
	if err != nil {
		reply := BotReply{
			Text: "Aún no tienes vinculado este chat con Koin.\n\n1. Abre Koin > Configuración > Bot Mensajería.\n2. Genera tu código de 6 caracteres.\n3. Envíame `/start CODIGO` o solo el código aquí.",
		}
		s.sendOutbound(ctx, provider, chatID, reply)
		return reply, nil
	}
	s.repo.TouchInteraction(ctx, link.ID)

	// 3. Handle interactive callback buttons
	if callbackData != "" {
		reply := s.handleCallback(ctx, link, callbackData)
		s.sendOutbound(ctx, provider, chatID, reply)
		return reply, nil
	}

	// 4. Handle voice notes via STT
	source := "text"
	if len(audioBytes) > 0 {
		if !s.stt.IsConfigured() {
			reply := BotReply{
				Text: "Recibí tu nota de voz, pero el servidor aún no tiene configurada la transcripción STT (`STT_API_URL` para Whisper local o `STT_API_KEY`). Envíame el movimiento en texto por ahora, por ejemplo: `gasté 35 mil en almuerzo con Nu`.",
			}
			s.sendOutbound(ctx, provider, chatID, reply)
			return reply, nil
		}
		transcript, err := s.stt.Transcribe(ctx, audioBytes, audioFilename)
		if err != nil || strings.TrimSpace(transcript) == "" {
			reply := BotReply{Text: "No pude transcribir la nota de voz. Intenta hablar más claro o escríbeme el movimiento."}
			s.sendOutbound(ctx, provider, chatID, reply)
			return reply, nil
		}
		text = transcript
		source = "audio"
	}

	reply := s.handleText(ctx, link, text, source)
	if source == "audio" {
		reply.Text = fmt.Sprintf("Audio transcrito: \"%s\"\n\n%s", text, reply.Text)
	}
	s.sendOutbound(ctx, provider, chatID, reply)
	return reply, nil
}

func (s *Service) sendOutbound(ctx context.Context, provider, chatID string, reply BotReply) {
	if strings.HasPrefix(chatID, "sim:") {
		return
	}
	var err error
	if provider == "telegram" {
		err = s.telegram.SendReply(ctx, chatID, reply)
	} else if provider == "whatsapp" {
		err = s.whatsapp.SendReply(ctx, chatID, reply)
	}
	if err != nil {
		log.Printf("[Koin Bot] Error sending %s reply to %s: %v", provider, chatID, err)
	}
}

func (s *Service) buildWelcomeReply(ctx context.Context, link *BotLink) BotReply {
	profName := link.ActiveProfileName
	if profName == "" {
		if p, err := s.profilesSvc.GetByID(ctx, link.ActiveProfileID); err == nil {
			profName = p.Name
		}
	}
	return BotReply{
		Text: fmt.Sprintf("*Chat vinculado con éxito*\nPerfil activo: *%s*\n\nPuedes escribir o enviar una nota de voz como:\n- `gasté 35 mil en almuerzo con Nu`\n- `recibí 1.2 millones de salario en Bancolombia`\n- `pasé 200 mil de Bancolombia a Efectivo`\n\nO usa los comandos rápidos:", profName),
		Buttons: [][]BotButton{
			{{Label: "Saldos", Data: "cmd:saldos"}, {Label: "Resumen", Data: "cmd:resumen"}},
			{{Label: "Presupuestos", Data: "cmd:presupuestos"}, {Label: "Próximos", Data: "cmd:proximos"}},
		},
	}
}

func (s *Service) handleText(ctx context.Context, link *BotLink, text, source string) BotReply {
	intent := ParseNaturalLanguage(text, time.Now())
	switch intent.Kind {
	case "command":
		return s.handleCommand(ctx, link, intent.Command)
	case "transaction":
		return s.buildDraftReply(ctx, link, intent, text, source)
	default:
		return BotReply{
			Text: "No entendí ese mensaje. Ejemplos:\n- `gasté 35 mil en almuerzo con Nu`\n- `compré café 12000 efectivo`\n- `recibí 500 usd freelance`\n- `pasé 100 mil de Bancolombia a Efectivo`\n\nO pulsa un comando rápido:",
			Buttons: [][]BotButton{
				{{Label: "Saldos", Data: "cmd:saldos"}, {Label: "Presupuestos", Data: "cmd:presupuestos"}},
				{{Label: "Metas", Data: "cmd:metas"}, {Label: "Ayuda", Data: "cmd:ayuda"}},
			},
		}
	}
}

func (s *Service) handleCommand(ctx context.Context, link *BotLink, cmd string) BotReply {
	switch cmd {
	case "start", "ayuda", "help", "menu":
		return s.buildWelcomeReply(ctx, link)
	case "saldos":
		accs, err := s.accountsSvc.List(ctx, link.ActiveProfileID)
		if err != nil {
			return BotReply{Text: "No pude consultar tus cuentas en este momento."}
		}
		if len(accs) == 0 {
			return BotReply{Text: "Aún no tienes cuentas creadas en este perfil."}
		}
		var sb strings.Builder
		sb.WriteString("*Saldos de tus cuentas*\n")
		for _, a := range accs {
			if a.IsArchived {
				continue
			}
			sb.WriteString(fmt.Sprintf("- %s (%s): *%s %s*\n", a.Name, accountTypeLabel(a.Type), formatDecimal(a.CurrentBalance, a.Currency), a.Currency))
		}
		return BotReply{
			Text: sb.String(),
			Buttons: [][]BotButton{
				{{Label: "Resumen del mes", Data: "cmd:resumen"}, {Label: "Presupuestos", Data: "cmd:presupuestos"}},
			},
		}

	case "resumen":
		month := time.Now().UTC().Format("2006-01")
		sum, err := s.analyticsSvc.GetSummary(ctx, link.ActiveProfileID, month)
		if err != nil {
			return BotReply{Text: "No pude calcular tu resumen mensual."}
		}
		return BotReply{
			Text: fmt.Sprintf("*Resumen %s (%s)*\n- Patrimonio neto: *%s*\n- Ingresos: *%s*\n- Gastos: *%s*\n- Ahorro neto: *%s* (%s%%)",
				month, sum.Currency,
				formatDecimal(sum.NetWorth, sum.Currency),
				formatDecimal(sum.MonthIncome, sum.Currency),
				formatDecimal(sum.MonthExpense, sum.Currency),
				formatDecimal(sum.NetSavings, sum.Currency),
				sum.SavingsRatePercent.StringFixed(1),
			),
			Buttons: [][]BotButton{
				{{Label: "Saldos", Data: "cmd:saldos"}, {Label: "Presupuestos", Data: "cmd:presupuestos"}},
			},
		}

	case "presupuestos":
		month := time.Now().UTC().Format("2006-01")
		items, err := s.budgetsSvc.List(ctx, link.ActiveProfileID, month)
		if err != nil {
			return BotReply{Text: "No pude consultar tus presupuestos."}
		}
		if len(items) == 0 {
			return BotReply{Text: "No tienes presupuestos configurados para este mes."}
		}
		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("*Presupuestos %s*\n", month))
		for _, b := range items {
			cat := "Categoría"
			if b.CategoryName != nil {
				cat = *b.CategoryName
			}
			state := "En orden"
			if b.Status == "exceeded" {
				state = "EXCEDIDO"
			} else if b.Status == "warning" {
				state = "Alerta"
			}
			sb.WriteString(fmt.Sprintf("- %s: %s / %s (%s%% - %s)\n",
				cat, b.SpentAmount.StringFixed(0), b.LimitAmount.StringFixed(0), b.PercentageUsed.StringFixed(0), state))
		}
		return BotReply{Text: sb.String()}

	case "metas":
		items, err := s.goalsSvc.List(ctx, link.ActiveProfileID)
		if err != nil {
			return BotReply{Text: "No pude consultar tus metas de ahorro."}
		}
		if len(items) == 0 {
			return BotReply{Text: "No tienes metas de ahorro activas."}
		}
		var sb strings.Builder
		sb.WriteString("*Metas de ahorro*\n")
		for _, g := range items {
			sb.WriteString(fmt.Sprintf("- %s: %s / %s %s (%.0f%%)\n",
				g.Name, formatDecimal(g.CurrentAmount, g.Currency), formatDecimal(g.TargetAmount, g.Currency), g.Currency, g.Percentage))
		}
		return BotReply{Text: sb.String()}

	case "proximos":
		proj, err := s.recurringSvc.GetProjection(ctx, link.ActiveProfileID, 15)
		if err != nil {
			return BotReply{Text: "No pude consultar tus compromisos próximos."}
		}
		if len(proj.Items) == 0 {
			return BotReply{Text: "No tienes compromisos ni cuotas programadas en los próximos 15 días."}
		}
		var sb strings.Builder
		sb.WriteString("*Próximos 15 días*\n")
		btns := make([][]BotButton, 0)
		limit := len(proj.Items)
		if limit > 5 {
			limit = 5
		}
		for i := 0; i < limit; i++ {
			it := proj.Items[i]
			sb.WriteString(fmt.Sprintf("- %s (%s): %s %s\n", it.Name, it.DueDate, formatDecimal(it.Amount, it.Currency), it.Currency))
			if i < 3 && it.Type == "expense" {
				label := fmt.Sprintf("Pagar %s", it.Name)
				if len(label) > 20 {
					label = label[:20]
				}
				btns = append(btns, []BotButton{{Label: label, Data: "pay_rec:" + it.RuleID.String()}})
			}
		}
		return BotReply{Text: sb.String(), Buttons: btns}

	case "perfil":
		profs, err := s.profilesSvc.List(ctx, link.UserID)
		if err != nil || len(profs) == 0 {
			return BotReply{Text: "No pude cargar tus perfiles."}
		}
		btns := make([][]BotButton, 0)
		var sb strings.Builder
		sb.WriteString("*Selecciona el perfil activo:*\n")
		for _, p := range profs {
			marker := ""
			if p.ID == link.ActiveProfileID {
				marker = " (actual)"
			}
			sb.WriteString(fmt.Sprintf("- %s (%s)%s\n", p.Name, p.BaseCurrency, marker))
			btns = append(btns, []BotButton{{Label: p.Name, Data: "switch_prof:" + p.ID.String()}})
		}
		return BotReply{Text: sb.String(), Buttons: btns}

	case "ultimo":
		res, err := s.txSvc.List(ctx, models.TransactionFilter{ProfileID: link.ActiveProfileID, Limit: 1, Offset: 0})
		if err != nil || res == nil || len(res.Items) == 0 {
			return BotReply{Text: "No hay movimientos recientes para mostrar."}
		}
		tx := res.Items[0]
		note := "Sin nota"
		if tx.Note != nil && *tx.Note != "" {
			note = *tx.Note
		}
		return BotReply{
			Text: fmt.Sprintf("*Último movimiento*\n- Tipo: %s\n- Monto: *%s %s*\n- Nota: %s\n- Fecha: %s",
				txTypeLabel(tx.Type), formatDecimal(tx.Amount, tx.Currency), tx.Currency, note, tx.Date.Format("2006-01-02")),
			Buttons: [][]BotButton{
				{{Label: "Eliminar último", Data: "undo_tx:" + tx.ID.String()}},
			},
		}

	default:
		return s.buildWelcomeReply(ctx, link)
	}
}

func (s *Service) buildDraftReply(ctx context.Context, link *BotLink, intent ParsedIntent, rawText, source string) BotReply {
	accs, err := s.accountsSvc.List(ctx, link.ActiveProfileID)
	if err != nil || len(accs) == 0 {
		return BotReply{Text: "Primero crea al menos una cuenta en Koin para registrar movimientos desde el bot."}
	}

	activeAccs := make([]models.AccountWithRole, 0, len(accs))
	for _, a := range accs {
		if !a.IsArchived {
			activeAccs = append(activeAccs, a)
		}
	}
	if len(activeAccs) == 0 {
		activeAccs = accs
	}

	matchedAcc := matchAccount(activeAccs, intent.AccountHint)
	if matchedAcc == nil {
		matchedAcc = &activeAccs[0]
	}

	currency := matchedAcc.Currency
	if intent.Currency != "" {
		currency = intent.Currency
	}

	draft := TransactionDraft{
		Type:        intent.Type,
		Amount:      intent.Amount,
		Currency:    currency,
		AccountID:   &matchedAcc.ID,
		AccountName: matchedAcc.Name,
		Note:        intent.Note,
		Date:        intent.Date.Format("2006-01-02"),
		RawText:     rawText,
		Source:      source,
	}

	if intent.Type == "transfer" {
		toAcc := matchAccount(activeAccs, intent.ToAccountHint)
		if toAcc == nil || toAcc.ID == matchedAcc.ID {
			for i := range activeAccs {
				if activeAccs[i].ID != matchedAcc.ID {
					toAcc = &activeAccs[i]
					break
				}
			}
		}
		if toAcc != nil {
			draft.ToAccountID = &toAcc.ID
			draft.ToAccountName = toAcc.Name
		}
	} else {
		cats, _ := s.categoriesSvc.List(ctx, link.ActiveProfileID)
		matchedCat := matchCategory(cats, intent.Type, intent.CategoryHint, rawText)
		if matchedCat != nil {
			draft.CategoryID = &matchedCat.ID
			draft.CategoryName = matchedCat.Name
		}
	}

	action, err := s.repo.CreatePendingAction(ctx, link.ID, "confirm_tx", draft, 30*time.Minute)
	if err != nil {
		return BotReply{Text: "No pude preparar el borrador del movimiento. Intenta de nuevo."}
	}

	return s.formatDraftReply(action.ID, draft)
}

func (s *Service) formatDraftReply(actionID uuid.UUID, draft TransactionDraft) BotReply {
	var text string
	var buttons [][]BotButton
	if draft.Type == "transfer" {
		text = fmt.Sprintf("*Confirmar transferencia*\n- Monto: *%s %s*\n- Origen: %s\n- Destino: %s\n- Fecha: %s\n- Nota: %s",
			formatDecimal(draft.Amount, draft.Currency), draft.Currency,
			draft.AccountName, draft.ToAccountName, draft.Date, draft.Note)
		buttons = [][]BotButton{
			{{Label: "Confirmar", Data: "confirm:" + actionID.String()}, {Label: "Cancelar", Data: "cancel:" + actionID.String()}},
			{{Label: "Cambiar origen", Data: "ch_acc:" + actionID.String()}},
		}
	} else {
		cat := draft.CategoryName
		if cat == "" {
			cat = "Sin categoría"
		}
		text = fmt.Sprintf("*Confirmar %s*\n- Monto: *%s %s*\n- Cuenta: %s\n- Categoría: %s\n- Fecha: %s\n- Nota: %s",
			strings.ToLower(txTypeLabel(draft.Type)),
			formatDecimal(draft.Amount, draft.Currency), draft.Currency,
			draft.AccountName, cat, draft.Date, draft.Note)
		buttons = [][]BotButton{
			{{Label: "Confirmar", Data: "confirm:" + actionID.String()}, {Label: "Cancelar", Data: "cancel:" + actionID.String()}},
			{{Label: "Cambiar cuenta", Data: "ch_acc:" + actionID.String()}, {Label: "Cambiar categoría", Data: "ch_cat:" + actionID.String()}},
		}
	}
	return BotReply{Text: text, Buttons: buttons, Draft: &draft}
}

func (s *Service) handleCallback(ctx context.Context, link *BotLink, data string) BotReply {
	parts := strings.Split(data, ":")
	if len(parts) < 2 {
		return BotReply{Text: "Acción no reconocida."}
	}
	op := parts[0]

	switch op {
	case "cmd":
		return s.handleCommand(ctx, link, parts[1])

	case "switch_prof":
		profID, err := uuid.Parse(parts[1])
		if err != nil {
			return BotReply{Text: "Perfil inválido."}
		}
		profs, _ := s.profilesSvc.List(ctx, link.UserID)
		var target *models.Profile
		for i := range profs {
			if profs[i].ID == profID {
				target = &profs[i]
				break
			}
		}
		if target == nil {
			return BotReply{Text: "Perfil no autorizado."}
		}
		_ = s.repo.SwitchActiveProfile(ctx, link.ID, profID)
		link.ActiveProfileID = profID
		return BotReply{Text: fmt.Sprintf("Perfil activo cambiado a *%s* (%s).", target.Name, target.BaseCurrency)}

	case "pay_rec":
		ruleID, err := uuid.Parse(parts[1])
		if err != nil {
			return BotReply{Text: "Compromiso inválido."}
		}
		tx, rule, err := s.recurringSvc.ApplyNow(ctx, ruleID, link.ActiveProfileID)
		if err != nil {
			return BotReply{Text: fmt.Sprintf("No pude registrar el pago: %v", err)}
		}
		return BotReply{
			Text: fmt.Sprintf("Pago registrado: *%s* (%s %s).", rule.Name, formatDecimal(tx.Amount, tx.Currency), tx.Currency),
			Buttons: [][]BotButton{
				{{Label: "Deshacer", Data: "undo_tx:" + tx.ID.String()}},
			},
		}

	case "undo_tx":
		txID, err := uuid.Parse(parts[1])
		if err != nil {
			return BotReply{Text: "Movimiento inválido."}
		}
		if err := s.txSvc.Delete(ctx, txID, link.ActiveProfileID); err != nil {
			return BotReply{Text: "No se pudo eliminar el movimiento (tal vez ya fue borrado)."}
		}
		return BotReply{Text: "Movimiento eliminado y saldo revertido."}

	case "cancel":
		actionID, err := uuid.Parse(parts[1])
		if err != nil {
			return BotReply{Text: "Acción inválida."}
		}
		_ = s.repo.MarkPendingResolved(ctx, actionID, "cancelled", nil, nil)
		return BotReply{Text: "Registro cancelado."}

	case "ch_acc":
		actionID, err := uuid.Parse(parts[1])
		if err != nil {
			return BotReply{Text: "Acción inválida."}
		}
		accs, err := s.accountsSvc.List(ctx, link.ActiveProfileID)
		if err != nil || len(accs) == 0 {
			return BotReply{Text: "No hay cuentas disponibles."}
		}
		btns := make([][]BotButton, 0)
		for _, a := range accs {
			if a.IsArchived {
				continue
			}
			btns = append(btns, []BotButton{{
				Label: fmt.Sprintf("%s (%s)", a.Name, a.Currency),
				Data:  fmt.Sprintf("set_acc:%s:%s", actionID.String(), a.ID.String()),
			}})
		}
		return BotReply{Text: "Elige la cuenta:", Buttons: btns}

	case "set_acc":
		if len(parts) < 3 {
			return BotReply{Text: "Datos incompletos."}
		}
		actionID, err1 := uuid.Parse(parts[1])
		accID, err2 := uuid.Parse(parts[2])
		if err1 != nil || err2 != nil {
			return BotReply{Text: "Identificadores inválidos."}
		}
		action, err := s.repo.GetPendingAction(ctx, actionID, link.ID)
		if err != nil {
			return BotReply{Text: "El borrador expiró. Envíame el movimiento de nuevo."}
		}
		acc, err := s.accountsSvc.GetByID(ctx, accID, link.ActiveProfileID)
		if err != nil {
			return BotReply{Text: "Cuenta no encontrada."}
		}
		action.Payload.AccountID = &acc.ID
		action.Payload.AccountName = acc.Name
		action.Payload.Currency = acc.Currency
		_ = s.repo.UpdatePendingDraft(ctx, actionID, action.Payload)
		return s.formatDraftReply(actionID, action.Payload)

	case "ch_cat":
		actionID, err := uuid.Parse(parts[1])
		if err != nil {
			return BotReply{Text: "Acción inválida."}
		}
		action, err := s.repo.GetPendingAction(ctx, actionID, link.ID)
		if err != nil {
			return BotReply{Text: "El borrador expiró."}
		}
		cats, err := s.categoriesSvc.List(ctx, link.ActiveProfileID)
		if err != nil || len(cats) == 0 {
			return BotReply{Text: "No hay categorías disponibles."}
		}
		btns := make([][]BotButton, 0)
		for _, c := range cats {
			if c.Type != action.Payload.Type {
				continue
			}
			btns = append(btns, []BotButton{{
				Label: c.Name,
				Data:  fmt.Sprintf("set_cat:%s:%s", actionID.String(), c.ID.String()),
			}})
		}
		return BotReply{Text: "Elige la categoría:", Buttons: btns}

	case "set_cat":
		if len(parts) < 3 {
			return BotReply{Text: "Datos incompletos."}
		}
		actionID, err1 := uuid.Parse(parts[1])
		catID, err2 := uuid.Parse(parts[2])
		if err1 != nil || err2 != nil {
			return BotReply{Text: "Identificadores inválidos."}
		}
		action, err := s.repo.GetPendingAction(ctx, actionID, link.ID)
		if err != nil {
			return BotReply{Text: "El borrador expiró."}
		}
		cat, err := s.categoriesSvc.GetByID(ctx, catID, link.ActiveProfileID)
		if err != nil {
			return BotReply{Text: "Categoría no encontrada."}
		}
		action.Payload.CategoryID = &cat.ID
		action.Payload.CategoryName = cat.Name
		_ = s.repo.UpdatePendingDraft(ctx, actionID, action.Payload)
		return s.formatDraftReply(actionID, action.Payload)

	case "confirm":
		actionID, err := uuid.Parse(parts[1])
		if err != nil {
			return BotReply{Text: "Acción inválida."}
		}
		action, err := s.repo.GetPendingAction(ctx, actionID, link.ID)
		if err != nil {
			return BotReply{Text: "El borrador expiró o no existe."}
		}
		if action.ResolvedAt != nil {
			return BotReply{Text: "Este borrador ya fue procesado."}
		}
		draft := action.Payload
		if draft.AccountID == nil {
			return BotReply{Text: "Falta seleccionar una cuenta."}
		}
		txDate, err := time.Parse("2006-01-02", draft.Date)
		if err != nil {
			txDate = time.Now().UTC()
		}
		note := draft.Note
		tags := []string{"bot"}
		if draft.Source == "audio" {
			tags = append(tags, "audio")
		}

		var created *models.Transaction
		if draft.Type == "transfer" {
			if draft.ToAccountID == nil {
				return BotReply{Text: "Falta la cuenta de destino para la transferencia."}
			}
			created, err = s.txSvc.CreateTransfer(ctx, link.ActiveProfileID, models.CreateTransferRequest{
				FromAccountID: *draft.AccountID,
				ToAccountID:   *draft.ToAccountID,
				Amount:        draft.Amount,
				Date:          &txDate,
				Note:          &note,
				Tags:          tags,
			})
		} else {
			if draft.CategoryID == nil {
				return BotReply{Text: "Selecciona una categoría antes de confirmar."}
			}
			curr := draft.Currency
			created, err = s.txSvc.Create(ctx, link.ActiveProfileID, models.CreateTransactionRequest{
				AccountID:  *draft.AccountID,
				CategoryID: draft.CategoryID,
				Type:       draft.Type,
				Amount:     draft.Amount,
				Currency:   &curr,
				Date:       &txDate,
				Note:       &note,
				Tags:       tags,
			})
		}
		if err != nil {
			return BotReply{Text: fmt.Sprintf("No se pudo guardar el movimiento: %v", err)}
		}

		undoTTL := 5 * time.Minute
		_ = s.repo.MarkPendingResolved(ctx, actionID, "undo_tx", &created.ID, &undoTTL)

		msg := fmt.Sprintf("*%s registrado*\n- Monto: *%s %s*\n- Cuenta: %s",
			txTypeLabel(draft.Type), formatDecimal(draft.Amount, draft.Currency), draft.Currency, draft.AccountName)
		if draft.Type == "transfer" {
			msg += fmt.Sprintf(" -> %s", draft.ToAccountName)
		} else if draft.CategoryName != "" {
			msg += fmt.Sprintf("\n- Categoría: %s", draft.CategoryName)
		}

		// Evaluate budget alert immediately for expenses
		if draft.Type == "expense" && draft.CategoryID != nil {
			if alert := s.checkBudgetAlertText(ctx, link.ActiveProfileID, *draft.CategoryID); alert != "" {
				msg += "\n\n" + alert
				// Push to any other linked chats for this profile
				go s.NotifyBudgetThresholds(context.Background(), link.ActiveProfileID, draft.CategoryID)
			}
		}

		return BotReply{
			Text: msg,
			Buttons: [][]BotButton{
				{{Label: "Deshacer (5 min)", Data: "undo:" + actionID.String()}},
			},
		}

	case "undo":
		actionID, err := uuid.Parse(parts[1])
		if err != nil {
			return BotReply{Text: "Acción inválida."}
		}
		action, err := s.repo.GetPendingAction(ctx, actionID, link.ID)
		if err != nil || action.CreatedTransactionID == nil {
			return BotReply{Text: "No encontré el movimiento a deshacer."}
		}
		if time.Now().UTC().After(action.ExpiresAt) {
			return BotReply{Text: "El plazo de 5 minutos para deshacer expiró. Puedes editarlo o borrarlo desde Koin."}
		}
		if err := s.txSvc.Delete(ctx, *action.CreatedTransactionID, link.ActiveProfileID); err != nil {
			return BotReply{Text: "No se pudo revertir el movimiento."}
		}
		_ = s.repo.MarkPendingResolved(ctx, actionID, "undone", nil, nil)
		return BotReply{Text: "Movimiento deshecho y saldo restaurado."}
	}

	return BotReply{Text: "Acción no soportada."}
}

func (s *Service) checkBudgetAlertText(ctx context.Context, profileID, categoryID uuid.UUID) string {
	month := time.Now().UTC().Format("2006-01")
	items, err := s.budgetsSvc.List(ctx, profileID, month)
	if err != nil {
		return ""
	}
	for _, b := range items {
		if b.CategoryID != categoryID {
			continue
		}
		cat := "Categoría"
		if b.CategoryName != nil {
			cat = *b.CategoryName
		}
		if b.Status == "exceeded" {
			return fmt.Sprintf("*ALERTA DE PRESUPUESTO:* Superaste el 100%% de *%s* (%s%% usado: %s / %s).",
				cat, b.PercentageUsed.StringFixed(0), b.SpentAmount.StringFixed(0), b.LimitAmount.StringFixed(0))
		}
		if b.Status == "warning" {
			return fmt.Sprintf("*Aviso de presupuesto:* *%s* va al %s%% (%s / %s).",
				cat, b.PercentageUsed.StringFixed(0), b.SpentAmount.StringFixed(0), b.LimitAmount.StringFixed(0))
		}
	}
	return ""
}

// NotifyBudgetThresholds pushes proactive 80%/100% alerts to all linked chats for the given profile.
func (s *Service) NotifyBudgetThresholds(ctx context.Context, profileID uuid.UUID, categoryID *uuid.UUID) {
	if categoryID == nil {
		return
	}
	alertText := s.checkBudgetAlertText(ctx, profileID, *categoryID)
	if alertText == "" {
		return
	}
	targets, err := s.repo.ListAlertTargetsByProfile(ctx, profileID)
	if err != nil {
		return
	}
	for _, t := range targets {
		if t.ExternalChatID == nil || strings.HasPrefix(*t.ExternalChatID, "sim:") {
			continue
		}
		s.sendOutbound(ctx, t.Provider, *t.ExternalChatID, BotReply{
			Text: alertText,
			Buttons: [][]BotButton{
				{{Label: "Ver presupuestos", Data: "cmd:presupuestos"}},
			},
		})
	}
}

// SendUpcomingReminders pushes reminders for recurring commitments and subscriptions
// whose next charge falls within each rule's ReminderDaysBefore window (minimum 2 days).
func (s *Service) SendUpcomingReminders(ctx context.Context) (int, error) {
	targets, err := s.repo.ListAllLinkedWithAlerts(ctx)
	if err != nil {
		return 0, err
	}
	today := time.Now().UTC().Truncate(24 * time.Hour)
	activeStatus := "active"
	sent := 0
	for _, t := range targets {
		if t.ExternalChatID == nil || strings.HasPrefix(*t.ExternalChatID, "sim:") {
			continue
		}
		rules, err := s.recurringSvc.List(ctx, t.ActiveProfileID, &activeStatus)
		if err != nil || len(rules) == 0 {
			continue
		}
		due := make([]models.RecurringRule, 0)
		for _, r := range rules {
			window := r.ReminderDaysBefore
			if window < 2 {
				window = 2
			}
			runDate := r.NextRunDate.UTC().Truncate(24 * time.Hour)
			cutoff := today.AddDate(0, 0, window)
			if !runDate.After(cutoff) {
				due = append(due, r)
			}
		}
		if len(due) == 0 {
			continue
		}
		var sb strings.Builder
		sb.WriteString("*Recordatorio de próximos cobros y suscripciones*\n")
		btns := make([][]BotButton, 0)
		for i, r := range due {
			if i >= 5 {
				break
			}
			tag := ""
			if r.IsSubscription {
				tag = " [Suscripción]"
			}
			sb.WriteString(fmt.Sprintf("- %s%s (%s): %s %s\n", r.Name, tag, r.NextRunDate.Format("2006-01-02"), formatDecimal(r.Amount, r.Currency), r.Currency))
			if i < 3 && r.Type == "expense" {
				label := fmt.Sprintf("Pagar %s", r.Name)
				if len(label) > 20 {
					label = label[:20]
				}
				btns = append(btns, []BotButton{{Label: label, Data: "pay_rec:" + r.ID.String()}})
			}
		}
		s.sendOutbound(ctx, t.Provider, *t.ExternalChatID, BotReply{Text: sb.String(), Buttons: btns})
		sent++
	}
	return sent, nil
}

func matchAccount(accs []models.AccountWithRole, hint string) *models.AccountWithRole {
	if hint == "" {
		return nil
	}
	h := NormalizeText(hint)
	// Exact or contains match on name / institution
	for i := range accs {
		name := NormalizeText(accs[i].Name)
		inst := ""
		if accs[i].InstitutionName != nil {
			inst = NormalizeText(*accs[i].InstitutionName)
		}
		if name == h || inst == h || strings.Contains(name, h) || strings.Contains(h, name) {
			return &accs[i]
		}
		if inst != "" && (strings.Contains(inst, h) || strings.Contains(h, inst)) {
			return &accs[i]
		}
	}
	// Word token overlap
	words := strings.Fields(h)
	for _, w := range words {
		if len(w) < 2 {
			continue
		}
		for i := range accs {
			name := NormalizeText(accs[i].Name)
			if strings.Contains(name, w) {
				return &accs[i]
			}
		}
	}
	return nil
}

func matchCategory(cats []models.CategoryWithUsage, txType, hint, rawText string) *models.CategoryWithUsage {
	normRaw := NormalizeText(rawText)
	// 1. Direct name match inside raw message
	for i := range cats {
		if cats[i].Type != txType {
			continue
		}
		if strings.Contains(normRaw, NormalizeText(cats[i].Name)) {
			return &cats[i]
		}
	}
	// 2. Match against keyword hint
	if hint != "" {
		hintWords := strings.Fields(hint)
		for i := range cats {
			if cats[i].Type != txType {
				continue
			}
			cn := NormalizeText(cats[i].Name)
			for _, hw := range hintWords {
				if strings.Contains(cn, hw) || strings.Contains(hw, cn) {
					return &cats[i]
				}
			}
		}
	}
	// 3. Fallback to first category of same type
	for i := range cats {
		if cats[i].Type == txType {
			return &cats[i]
		}
	}
	return nil
}

func accountTypeLabel(t string) string {
	switch t {
	case "cash":
		return "Efectivo"
	case "bank":
		return "Banco"
	case "credit":
		return "Crédito"
	case "savings":
		return "Ahorros"
	case "investment":
		return "Inversión"
	default:
		return t
	}
}

func txTypeLabel(t string) string {
	switch t {
	case "income":
		return "Ingreso"
	case "transfer":
		return "Transferencia"
	default:
		return "Gasto"
	}
}

func formatDecimal(d decimal.Decimal, currency string) string {
	if currency == "COP" || currency == "CLP" || currency == "ARS" {
		return d.StringFixed(0)
	}
	return d.StringFixed(2)
}
