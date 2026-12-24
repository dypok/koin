package bot

import (
	"regexp"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

var accentReplacer = strings.NewReplacer(
	"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u",
	"à", "a", "è", "e", "ì", "i", "ò", "o", "ù", "u",
	"ä", "a", "ë", "e", "ï", "i", "ö", "o", "ü", "u",
	"ñ", "n",
)

var (
	commandRegex  = regexp.MustCompile(`^/([a-zA-Z_]+)(?:@\w+)?(?:\s+(.*))?$`)
	amountRegex   = regexp.MustCompile(`(?i)(?:^|\s)\$?\s*(\d{1,3}(?:[.,]\d{3})+|\d+(?:[.,]\d{1,2})?)\s*(mil|k|m|millones?|millon|lucas?)?(?:\s*(usd|cop|eur|mxn|brl|ars|clp|pen|gbp|cad|dolares?|dólares?|pesos?|euros?))?\b`)
	currencyWords = map[string]string{
		"usd":     "USD",
		"dolar":   "USD",
		"dolares": "USD",
		"cop":     "COP",
		"peso":    "COP",
		"pesos":   "COP",
		"eur":     "EUR",
		"euro":    "EUR",
		"euros":   "EUR",
		"mxn":     "MXN",
		"brl":     "BRL",
		"ars":     "ARS",
		"clp":     "CLP",
		"pen":     "PEN",
		"gbp":     "GBP",
		"cad":     "CAD",
	}
	transferFromToRegex = regexp.MustCompile(`(?i)\bde\s+([a-z0-9\s\-áéíóúñ]{2,30}?)\s+(?:a|hacia|para)\s+([a-z0-9\s\-áéíóúñ]{2,30})`)
	accountPreposition  = regexp.MustCompile(`(?i)\b(?:con|desde|en\s+cuenta|por|tarjeta|cuenta)\s+([a-z0-9\-áéíóúñ]+(?:\s+[a-z0-9\-áéíóúñ]+)?)`)
	notePreposition     = regexp.MustCompile(`(?i)\b(?:en|por|de)\s+([a-záéíóúñ0-9][a-záéíóúñ0-9\s]{1,40})`)
	otpRegex            = regexp.MustCompile(`(?i)^(?:vincular\s+)?([A-Z0-9]{6})$`)
)

// NormalizeText lowercases and removes diacritics for resilient Spanish matching.
func NormalizeText(s string) string {
	return accentReplacer.Replace(strings.ToLower(strings.TrimSpace(s)))
}

// ParseNaturalLanguage extracts commands or structured financial intents from Spanish text or audio transcripts.
func ParseNaturalLanguage(raw string, now time.Time) ParsedIntent {
	text := strings.TrimSpace(raw)
	intent := ParsedIntent{
		Kind: "unknown",
		Date: now.UTC(),
	}
	if text == "" {
		return intent
	}

	// 1. Check slash commands
	if m := commandRegex.FindStringSubmatch(text); len(m) >= 2 {
		intent.Kind = "command"
		intent.Command = strings.ToLower(m[1])
		if len(m) >= 3 {
			intent.CommandArg = strings.TrimSpace(m[2])
		}
		return intent
	}

	// 2. Check OTP binding phrase
	if m := otpRegex.FindStringSubmatch(strings.ToUpper(text)); len(m) == 2 {
		intent.Kind = "command"
		intent.Command = "start"
		intent.CommandArg = m[1]
		return intent
	}

	normText := NormalizeText(text)

	// Quick natural aliases for commands
	switch normText {
	case "saldos", "saldo", "cuentas", "balance":
		return ParsedIntent{Kind: "command", Command: "saldos", Date: now.UTC()}
	case "resumen", "reporte", "estadisticas":
		return ParsedIntent{Kind: "command", Command: "resumen", Date: now.UTC()}
	case "presupuestos", "presupuesto":
		return ParsedIntent{Kind: "command", Command: "presupuestos", Date: now.UTC()}
	case "metas", "ahorros", "bolsillos":
		return ParsedIntent{Kind: "command", Command: "metas", Date: now.UTC()}
	case "proximos", "compromisos", "cuotas", "pendientes":
		return ParsedIntent{Kind: "command", Command: "proximos", Date: now.UTC()}
	case "perfil", "perfiles":
		return ParsedIntent{Kind: "command", Command: "perfil", Date: now.UTC()}
	case "ayuda", "menu", "hola":
		return ParsedIntent{Kind: "command", Command: "ayuda", Date: now.UTC()}
	case "ultimo", "deshacer":
		return ParsedIntent{Kind: "command", Command: "ultimo", Date: now.UTC()}
	}

	// 3. Extract monetary amount
	amountMatch := amountRegex.FindStringSubmatch(text)
	if len(amountMatch) < 2 {
		return intent
	}
	amount, ok := parseAmountToken(amountMatch[1], amountMatch[2])
	if !ok || amount.LessThanOrEqual(decimal.Zero) {
		return intent
	}
	intent.Kind = "transaction"
	intent.Amount = amount

	if len(amountMatch) >= 4 && amountMatch[3] != "" {
		if code, found := currencyWords[NormalizeText(amountMatch[3])]; found {
			intent.Currency = code
		}
	}

	// 4. Relative date detection
	if strings.Contains(normText, "anteayer") || strings.Contains(normText, "antier") {
		intent.Date = now.UTC().AddDate(0, 0, -2)
	} else if strings.Contains(normText, "ayer") {
		intent.Date = now.UTC().AddDate(0, 0, -1)
	}

	// 5. Transaction type detection
	intent.Type = detectTransactionType(normText)

	// 6. Transfer account hints ("de Bancolombia a Efectivo")
	if intent.Type == "transfer" {
		if tm := transferFromToRegex.FindStringSubmatch(normText); len(tm) == 3 {
			intent.AccountHint = strings.TrimSpace(tm[1])
			intent.ToAccountHint = strings.TrimSpace(tm[2])
		}
	} else {
		if am := accountPreposition.FindStringSubmatch(normText); len(am) == 2 {
			intent.AccountHint = cleanTrailingWords(am[1])
		}
	}

	// 7. Category hint & note
	intent.CategoryHint = detectCategoryKeyword(normText)
	intent.Note = buildCleanNote(text, intent.Type)
	if intent.Note == "" {
		if intent.Type == "income" {
			intent.Note = "Ingreso por bot"
		} else if intent.Type == "transfer" {
			intent.Note = "Transferencia por bot"
		} else {
			intent.Note = "Gasto por bot"
		}
	}

	return intent
}

func parseAmountToken(numStr, multiplier string) (decimal.Decimal, bool) {
	cleaned := strings.TrimSpace(numStr)
	mult := strings.ToLower(strings.TrimSpace(multiplier))

	// Handle thousand separators vs decimal separator:
	// e.g. "45.000" -> 45000, "1.200,50" -> 1200.50, "25,50" -> 25.50, "1.2" -> 1.2
	dotCount := strings.Count(cleaned, ".")
	commaCount := strings.Count(cleaned, ",")
	if dotCount > 0 && commaCount > 0 {
		lastDot := strings.LastIndex(cleaned, ".")
		lastComma := strings.LastIndex(cleaned, ",")
		if lastComma > lastDot {
			cleaned = strings.ReplaceAll(cleaned, ".", "")
			cleaned = strings.ReplaceAll(cleaned, ",", ".")
		} else {
			cleaned = strings.ReplaceAll(cleaned, ",", "")
		}
	} else if dotCount > 0 {
		parts := strings.Split(cleaned, ".")
		if len(parts[len(parts)-1]) == 3 && (mult == "" || dotCount > 1) {
			cleaned = strings.ReplaceAll(cleaned, ".", "")
		}
	} else if commaCount > 0 {
		parts := strings.Split(cleaned, ",")
		if len(parts[len(parts)-1]) == 3 && (mult == "" || commaCount > 1) {
			cleaned = strings.ReplaceAll(cleaned, ",", "")
		} else {
			cleaned = strings.ReplaceAll(cleaned, ",", ".")
		}
	}

	val, err := decimal.NewFromString(cleaned)
	if err != nil {
		return decimal.Zero, false
	}

	switch mult {
	case "k", "mil", "luca", "lucas":
		val = val.Mul(decimal.NewFromInt(1000))
	case "m", "millon", "millones":
		val = val.Mul(decimal.NewFromInt(1000000))
	}
	return val.Round(2), true
}

func detectTransactionType(norm string) string {
	transferWords := []string{"pase ", "transferi", "transferencia", "movi ", "abone a", "pague la tarjeta", "pago tarjeta"}
	for _, w := range transferWords {
		if strings.Contains(norm, w) {
			return "transfer"
		}
	}
	incomeWords := []string{"recibi", "me pagaron", "ingreso", "cobre", "salario", "sueldo", "nomina", "venta", "freelance", "abono recibido", "gane "}
	for _, w := range incomeWords {
		if strings.Contains(norm, w) {
			return "income"
		}
	}
	return "expense"
}

func detectCategoryKeyword(norm string) string {
	keywords := []struct {
		terms    []string
		category string
	}{
		{[]string{"almuerzo", "cena", "desayuno", "comida", "restaurante", "cafe", "pizza", "hamburguesa", "super", "supermercado", "mercado", "rappi", "domicilio", "panaderia", "bebida"}, "alimentacion comida restaurantes mercado"},
		{[]string{"uber", "didi", "taxi", "bus", "transmilenio", "metro", "gasolina", "tanqueo", "parqueadero", "peaje", "pasaje", "vuelo", "carro", "moto"}, "transporte movilidad"},
		{[]string{"arriendo", "alquiler", "administracion", "luz", "energia", "agua", "gas", "internet", "wifi", "celular", "plan", "servicios", "hogar", "casa"}, "vivienda servicios hogar"},
		{[]string{"netflix", "spotify", "disney", "hbo", "cine", "juego", "salida", "bar", "cerveza", "concierto", "suscripcion", "entretenimiento", "ocio"}, "entretenimiento ocio suscripciones"},
		{[]string{"farmacia", "drogueria", "medico", "doctor", "cita", "salud", "gimnasio", "gym", "dentista", "examen"}, "salud deporte"},
		{[]string{"ropa", "zapatos", "amazon", "tienda", "compra", "compras", "regalo", "electronica"}, "compras ropa"},
		{[]string{"curso", "libro", "universidad", "colegio", "educacion", "platzi", "udemy"}, "educacion"},
		{[]string{"salario", "sueldo", "nomina", "pago trabajo", "quincena"}, "salario nomina"},
		{[]string{"freelance", "cliente", "proyecto", "honorarios", "venta"}, "freelance negocios ventas"},
	}
	for _, entry := range keywords {
		for _, t := range entry.terms {
			if strings.Contains(norm, t) {
				return entry.category
			}
		}
	}
	return ""
}

func cleanTrailingWords(s string) string {
	stop := map[string]bool{
		"ayer": true, "hoy": true, "antier": true, "anteayer": true,
		"para": true, "por": true, "en": true, "el": true, "la": true,
	}
	parts := strings.Fields(strings.TrimSpace(s))
	if len(parts) == 0 {
		return ""
	}
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if stop[p] {
			break
		}
		out = append(out, p)
	}
	return strings.Join(out, " ")
}

func buildCleanNote(raw string, txType string) string {
	// Keep the concise natural message capped at 80 chars for readability
	cleaned := strings.TrimSpace(raw)
	if len(cleaned) > 80 {
		cleaned = cleaned[:80]
	}
	if m := notePreposition.FindStringSubmatch(cleaned); len(m) == 2 && txType != "transfer" {
		candidate := strings.TrimSpace(m[1])
		candidate = regexp.MustCompile(`(?i)\s+(con|desde|por|ayer|hoy|antier)\b.*$`).ReplaceAllString(candidate, "")
		if len(candidate) >= 3 && len(candidate) <= 50 {
			return strings.ToUpper(candidate[:1]) + candidate[1:]
		}
	}
	return cleaned
}
