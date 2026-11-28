package db

import (
	"bytes"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestDocumentCountryOf(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name        string
		country     *string
		countryCode *string
		want        string
	}{
		{"country name", ptr("Tunisia"), nil, "TN"},
		{"country name untrimmed and cased", ptr(" tunisia "), nil, "TN"},
		{"country code in Country", ptr("TN"), nil, "TN"},
		{"CountryCode wins over Country", ptr("Germany"), ptr("tn"), "TN"},
		{"Germany by name", ptr("Germany"), nil, "DE"},
		{"Germany by code", ptr("DE"), nil, "DE"},
		{"Deutschland", ptr("Deutschland"), nil, "DE"},
		{"France by name", ptr("France"), nil, "FR"},
		{"France by code", ptr("fr"), nil, "FR"},
		{"unset", nil, nil, ""},
		{"unknown", ptr("Spain"), nil, ""},
		{"unknown CountryCode falls back to Country", ptr("Tunisia"), ptr("ES"), "TN"},
		{"unknown CountryCode and Country", ptr("Spain"), ptr("ES"), ""},
		{"blank CountryCode falls back to Country", ptr("Tunisia"), ptr("  "), "TN"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			org := Organization{Country: tc.country, CountryCode: tc.countryCode}
			if got := documentCountryOf(org); got != tc.want {
				t.Fatalf("documentCountryOf = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestTaxIDLabel(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		org  Organization
		want string
	}{
		{"Tunisia", Organization{Country: ptr("Tunisia")}, "Matricule fiscal"},
		{"Tunisia by code", Organization{CountryCode: ptr("TN")}, "Matricule fiscal"},
		{"Germany", Organization{Country: ptr("Germany")}, "USt-IdNr."},
		{"France", Organization{Country: ptr("France")}, "N° TVA intracommunautaire"},
		{"unset", Organization{}, "VAT ID"},
		{"unknown", Organization{Country: ptr("Spain")}, "VAT ID"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := taxIDLabel(tc.org); got != tc.want {
				t.Fatalf("taxIDLabel = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLabelledLineAndJoinNonEmpty(t *testing.T) {
	t.Parallel()
	if got := labelledLine("VAT ID", "  DE123  "); got != "VAT ID: DE123" {
		t.Fatalf("labelledLine = %q, want %q", got, "VAT ID: DE123")
	}
	if got := labelledLine("VAT ID", "   "); got != "" {
		t.Fatalf("labelledLine with blank value = %q, want empty", got)
	}

	cases := []struct {
		name  string
		parts []string
		want  string
	}{
		{"both", []string{"a@b", "+49"}, "a@b | +49"},
		{"first only", []string{"a@b", ""}, "a@b"},
		{"second only", []string{" ", "+49"}, "+49"},
		{"none", []string{"", "   "}, ""},
		{"trims each part", []string{" a@b ", " +49 "}, "a@b | +49"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := joinNonEmpty(" | ", tc.parts...); got != tc.want {
				t.Fatalf("joinNonEmpty = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestFiscalStampLine(t *testing.T) {
	t.Parallel()
	enabled := int64(1)
	disabled := int64(0)

	cases := []struct {
		name    string
		org     Organization
		invoice Invoice
		want    string
	}{
		{
			name:    "enabled with a zero amount still prints",
			org:     Organization{FiscalStampEnabled: &enabled},
			invoice: Invoice{},
			want:    "Fiscal stamp: 0.00 EUR",
		},
		{
			name:    "disabled with a zero amount prints nothing",
			org:     Organization{FiscalStampEnabled: &disabled},
			invoice: Invoice{},
			want:    "",
		},
		{
			name:    "disabled but a non-zero amount prints",
			org:     Organization{FiscalStampEnabled: &disabled},
			invoice: Invoice{FiscalStampAmount: 100},
			want:    "Fiscal stamp: 1.00 EUR",
		},
		{
			name:    "Tunisian organization uses the Tunisian term",
			org:     Organization{Country: ptr("Tunisia"), FiscalStampEnabled: &enabled},
			invoice: Invoice{},
			want:    "Timbre fiscal: 0.00 EUR",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			amount := formatMoneyCents(tc.invoice.FiscalStampAmount, "EUR", nil, nil)
			if got := fiscalStampLine(tc.org, tc.invoice, amount); got != tc.want {
				t.Fatalf("fiscalStampLine = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestDefaultInvoiceTemplateCountryLabels fills the embedded default invoice
// template (F209): a Tunisian organization's tax ids carry "Matricule fiscal"
// even though country stores the free-text name "Tunisia" (what the New
// Organization form writes), and an invoice whose stamp is off and whose
// contact/bank fields are empty leaves no stray label or "|" behind.
func TestDefaultInvoiceTemplateCountryLabels(t *testing.T) {
	t.Parallel()

	t.Run("Tunisia without optional fields", func(t *testing.T) {
		t.Parallel()
		org := Organization{
			Name:               ptr("Société Tunisienne"),
			Country:            ptr("Tunisia"),
			Currency:           ptr("EUR"),
			DateFormat:         ptr("YYYY-MM-DD"),
			Vatin:              ptr("MF123456"),
			FiscalStampEnabled: new(int64), // off
		}
		client := Client{Name: ptr("Client SARL"), Vatin: ptr("CL987654")}
		rows := fillDefaultInvoiceRows(t, org, client, testInvoice())

		assertCellExactly(t, rows, "A11", "Matricule fiscal: CL987654")
		assertCellExactly(t, rows, "A4", "Matricule fiscal: MF123456")
		for _, row := range rows {
			for _, cell := range row {
				trimmed := strings.TrimSpace(cell)
				if trimmed == "|" {
					t.Fatalf("stray separator cell %q", cell)
				}
				for _, unwanted := range []string{"IBAN:", "Fiscal stamp", "Timbre fiscal", "{{"} {
					if strings.Contains(cell, unwanted) {
						t.Fatalf("cell %q still contains %q", cell, unwanted)
					}
				}
			}
		}
	})

	t.Run("Germany with stamp on", func(t *testing.T) {
		t.Parallel()
		enabled := int64(1)
		org := Organization{
			Name:               ptr("Muster GmbH"),
			Country:            ptr("Germany"),
			Currency:           ptr("EUR"),
			DateFormat:         ptr("YYYY-MM-DD"),
			Vatin:              ptr("DE123456789"),
			Email:              ptr("a@b"),
			Phone:              ptr("+49 30 123"),
			FiscalStampEnabled: &enabled,
		}
		client := Client{Name: ptr("Kunde AG"), Vatin: ptr("DE999")}
		invoice := testInvoice()
		invoice.FiscalStampAmount = 150
		rows := fillDefaultInvoiceRows(t, org, client, invoice)

		assertCellExactly(t, rows, "A4", "USt-IdNr.: DE123456789")
		assertCellExactly(t, rows, "A5", "a@b | +49 30 123")
		assertCellExactly(t, rows, "A11", "USt-IdNr.: DE999")
		if !anyCellContains(rows, "Fiscal stamp: 1.50 EUR") {
			t.Fatalf("filled invoice has no %q cell; rows: %v", "Fiscal stamp: 1.50 EUR", rows)
		}
	})
}

// fillDefaultInvoiceRows fills the embedded default invoice template and
// returns the content sheet's cells, failing on any unresolved placeholder.
func fillDefaultInvoiceRows(t *testing.T, org Organization, client Client, invoice Invoice) [][]string {
	t.Helper()
	lineItems := []InvoiceLineItem{{Description: ptr("Widget"), Quantity: 1, UnitPrice: 10000}}
	out, unresolved, err := FillInvoiceTemplate(invoiceDefaultTemplate, invoice, lineItems, org, client, nil, nil, "")
	if err != nil {
		t.Fatalf("FillInvoiceTemplate: %v", err)
	}
	if len(unresolved) != 0 {
		t.Fatalf("unresolved placeholders: %v", unresolved)
	}
	f, err := excelize.OpenReader(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("open filled output: %v", err)
	}
	defer f.Close()
	rows, err := f.GetRows(f.GetSheetName(0))
	if err != nil {
		t.Fatalf("read rows: %v", err)
	}
	return rows
}

func assertCellExactly(t *testing.T, rows [][]string, axis, want string) {
	t.Helper()
	col, row, err := excelize.CellNameToCoordinates(axis)
	if err != nil {
		t.Fatalf("bad axis %q: %v", axis, err)
	}
	if row < 1 || row > len(rows) || col < 1 || col > len(rows[row-1]) {
		t.Fatalf("cell %s is outside the filled sheet", axis)
	}
	if got := rows[row-1][col-1]; got != want {
		t.Fatalf("%s = %q, want %q", axis, got, want)
	}
}

func anyCellContains(rows [][]string, want string) bool {
	for _, row := range rows {
		for _, cell := range row {
			if cell == want {
				return true
			}
		}
	}
	return false
}
