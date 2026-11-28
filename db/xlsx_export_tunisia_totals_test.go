package db

import (
	"bytes"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// readFilledRows reopens a filled workbook and returns the content sheet's
// rows, for exact cell-value assertions.
func readFilledRows(t *testing.T, filled []byte) [][]string {
	t.Helper()
	f, err := excelize.OpenReader(bytes.NewReader(filled))
	if err != nil {
		t.Fatalf("reopen filled: %v", err)
	}
	defer f.Close()
	rows, err := f.GetRows(f.GetSheetName(0))
	if err != nil {
		t.Fatalf("read rows: %v", err)
	}
	return rows
}

// countCellValue counts the cells whose trimmed text is exactly want.
func countCellValue(rows [][]string, want string) int {
	count := 0
	for _, row := range rows {
		for _, cell := range row {
			if strings.TrimSpace(cell) == want {
				count++
			}
		}
	}
	return count
}

// TestEmbeddedTunisiaTotalsRowsPrintOnceWithThreeVatRates is the F206 guard:
// the {{#taxLines}} recap row is duplicated once per VAT rate by fillTemplate
// (which copies the whole sheet row), so any totals row sharing that row is
// printed once per rate. Before the layout fix an invoice with three rates
// printed "Remise" three times, and a bill/PO printed "Total TVA" three times.
//
// The delivery note and goods receipt carry no {{#taxLines}} recap (and no
// totals block), and an order carries no recap, so their totals blocks cannot
// collide; they are still filled here (order) to prove every totals label
// prints exactly once. Invoice, incoming invoice and purchase order also
// assert that the three per-rate recap rows expanded.
func TestEmbeddedTunisiaTotalsRowsPrintOnceWithThreeVatRates(t *testing.T) {
	t.Parallel()

	taxRates := map[string]TaxRate{
		"t19": {ID: "t19", Name: "TVA 19", Percentage: 19},
		"t7":  {ID: "t7", Name: "TVA 7", Percentage: 7},
		"t0":  {ID: "t0", Name: "TVA 0", Percentage: 0},
	}

	invoiceLines := []InvoiceLineItem{
		{Description: ptr("Widget"), Quantity: 1, UnitPrice: 9000, TaxRate: ptr("t19")},
		{Description: ptr("Gadget"), Quantity: 1, UnitPrice: 9000, TaxRate: ptr("t7")},
		{Description: ptr("Gizmo"), Quantity: 1, UnitPrice: 9000, TaxRate: ptr("t0")},
	}
	purchaseOrderLines := []PurchaseOrderLineItem{
		{Description: "Widget", Quantity: 1, UnitPrice: 9000, TaxRate: ptr("t19")},
		{Description: "Gadget", Quantity: 1, UnitPrice: 9000, TaxRate: ptr("t7")},
		{Description: "Gizmo", Quantity: 1, UnitPrice: 9000, TaxRate: ptr("t0")},
	}
	incomingInvoiceLines := []IncomingInvoiceLineItem{
		{Description: "Widget", Quantity: 1, UnitPrice: 9000, TaxRate: ptr("t19")},
		{Description: "Gadget", Quantity: 1, UnitPrice: 9000, TaxRate: ptr("t7")},
		{Description: "Gizmo", Quantity: 1, UnitPrice: 9000, TaxRate: ptr("t0")},
	}
	orderLines := []OrderLineItem{
		{Description: "Widget", Quantity: 1, UnitPrice: 9000},
		{Description: "Gadget", Quantity: 1, UnitPrice: 9000},
		{Description: "Gizmo", Quantity: 1, UnitPrice: 9000},
	}

	// A non-zero discount is what made the invoice bug visible: "Remise" is
	// the totals row that shared the recap's repeat row.
	invoice := testInvoice()
	invoice.DiscountAmount = 3000

	allTotals := []string{"Total Brut HTVA", "Remise", "Total Net HTVA", "Total TVA", "D.Timbre", "Total TTC"}
	withoutDiscount := []string{"Total Brut HTVA", "Total TVA", "Total TTC"}

	cases := []struct {
		name     string
		fill     func() ([]byte, []string, error)
		labels   []string
		hasRecap bool
	}{
		{
			name:     "invoice",
			labels:   allTotals,
			hasRecap: true,
			fill: func() ([]byte, []string, error) {
				return FillInvoiceTemplate(invoiceTunisiaTemplate, invoice, invoiceLines, testOrg(), testClient(), taxRates, nil, "")
			},
		},
		{
			name:     "incoming invoice",
			labels:   withoutDiscount,
			hasRecap: true,
			fill: func() ([]byte, []string, error) {
				return FillIncomingInvoiceTemplate(incomingInvoiceTunisiaTemplate, testIncomingInvoice(), incomingInvoiceLines, testOrg(), testVendor(), taxRates, nil, "")
			},
		},
		{
			name:     "purchase order",
			labels:   withoutDiscount,
			hasRecap: true,
			fill: func() ([]byte, []string, error) {
				return FillPurchaseOrderTemplate(purchaseOrderTunisiaTemplate, testPurchaseOrder(), purchaseOrderLines, testOrg(), testVendor(), taxRates, nil, "")
			},
		},
		{
			name:   "order",
			labels: withoutDiscount,
			fill: func() ([]byte, []string, error) {
				return FillOrderTemplate(orderTunisiaTemplate, testOrder(), orderLines, testOrg(), testClient(), nil, "")
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			filled, unresolved, err := tc.fill()
			if err != nil {
				t.Fatalf("fill: %v", err)
			}
			if len(unresolved) > 0 {
				t.Errorf("unresolved placeholders: %v", unresolved)
			}
			rows := readFilledRows(t, filled)

			for _, label := range tc.labels {
				if n := countCellValue(rows, label); n != 1 {
					t.Errorf("totals label %q appears %d times, want exactly once", label, n)
				}
			}
			if tc.hasRecap {
				for _, rate := range []string{"19%", "7%", "0%"} {
					if n := countCellValue(rows, rate); n != 1 {
						t.Errorf("VAT recap rate %q appears %d times, want exactly once", rate, n)
					}
				}
			}
		})
	}
}
