package bot

import (
	"testing"
	"time"
)

func TestParseNaturalLanguage(t *testing.T) {
	now := time.Date(2026, 12, 24, 15, 0, 0, 0, time.UTC)

	tests := []struct {
		name     string
		input    string
		wantKind string
		wantType string
		wantAmt  string
		wantCurr string
		wantCmd  string
		wantAcc  string
		wantTo   string
	}{
		{
			name:     "Expense with mil slang and account",
			input:    "gasté 35 mil en almuerzo con Nu",
			wantKind: "transaction",
			wantType: "expense",
			wantAmt:  "35000",
			wantAcc:  "nu",
		},
		{
			name:     "Income with millones",
			input:    "recibí 1.2 millones de salario en Bancolombia",
			wantKind: "transaction",
			wantType: "income",
			wantAmt:  "1200000",
		},
		{
			name:     "Transfer between accounts",
			input:    "pasé 200 mil de Bancolombia a Efectivo",
			wantKind: "transaction",
			wantType: "transfer",
			wantAmt:  "200000",
			wantAcc:  "bancolombia",
			wantTo:   "efectivo",
		},
		{
			name:     "USD decimal amount",
			input:    "compré café 12.50 usd ayer",
			wantKind: "transaction",
			wantType: "expense",
			wantAmt:  "12.5",
			wantCurr: "USD",
		},
		{
			name:     "Command saldos",
			input:    "/saldos",
			wantKind: "command",
			wantCmd:  "saldos",
		},
		{
			name:     "Natural alias presupuestos",
			input:    "presupuestos",
			wantKind: "command",
			wantCmd:  "presupuestos",
		},
		{
			name:     "OTP linking code",
			input:    "A7K9M2",
			wantKind: "command",
			wantCmd:  "start",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ParseNaturalLanguage(tc.input, now)
			if got.Kind != tc.wantKind {
				t.Fatalf("Kind = %q, want %q", got.Kind, tc.wantKind)
			}
			if tc.wantKind == "command" {
				if got.Command != tc.wantCmd {
					t.Fatalf("Command = %q, want %q", got.Command, tc.wantCmd)
				}
				return
			}
			if got.Type != tc.wantType {
				t.Fatalf("Type = %q, want %q", got.Type, tc.wantType)
			}
			if got.Amount.String() != tc.wantAmt {
				t.Fatalf("Amount = %s, want %s", got.Amount.String(), tc.wantAmt)
			}
			if tc.wantCurr != "" && got.Currency != tc.wantCurr {
				t.Fatalf("Currency = %q, want %q", got.Currency, tc.wantCurr)
			}
			if tc.wantAcc != "" && got.AccountHint != tc.wantAcc {
				t.Fatalf("AccountHint = %q, want %q", got.AccountHint, tc.wantAcc)
			}
			if tc.wantTo != "" && got.ToAccountHint != tc.wantTo {
				t.Fatalf("ToAccountHint = %q, want %q", got.ToAccountHint, tc.wantTo)
			}
		})
	}
}
