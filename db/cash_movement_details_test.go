package db

import (
	"reflect"
	"testing"
)

// dayLaterMs is an arbitrary "later day" offset for a repayment made after
// the original sale — large enough to be a clearly separate day, small
// enough to stay inside every test's open fiscal year.
const dayLaterMs = 86400000

func TestGetCashMovementDetailsClassifiesSaleLoanAndRepayment(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	fx := newGLPostingTestFixture(t, d, "org-cash-movement-details")
	register := accountByCode(t, d, fx.orgID, "1010")

	// A cash sale — paid in full, in one shot.
	cashSale, err := d.CreateCashSale(CreateCashSaleRequest{
		OrganizationID: fx.orgID, ClientID: fx.clientID, Date: fx.date, Currency: "EUR",
		LineItems: []CreateInvoiceLineItemRequest{
			{Quantity: 2, UnitPrice: 1000, TaxRate: &fx.taxRateID, ProductID: &fx.productID},
		},
		SubTotal: 2000, TaxTotal: 400, Total: 2400,
		AmountReceived: 2400, PaymentMethod: "cash", BankAccountID: register.ID,
	})
	if err != nil {
		t.Fatalf("CreateCashSale (cash): %v", err)
	}

	// A loan sale — a deposit up front, the rest collected later.
	loanSale, err := d.CreateCashSale(CreateCashSaleRequest{
		OrganizationID: fx.orgID, ClientID: fx.clientID, Date: fx.date, Currency: "EUR",
		LineItems: []CreateInvoiceLineItemRequest{
			{Quantity: 2, UnitPrice: 1000, TaxRate: &fx.taxRateID, ProductID: &fx.productID},
		},
		SubTotal: 2000, TaxTotal: 400, Total: 2400,
		AmountReceived: 900, PaymentMethod: "cash", BankAccountID: register.ID,
	})
	if err != nil {
		t.Fatalf("CreateCashSale (loan): %v", err)
	}

	// The loan's remaining balance, collected a day later — this is the
	// case that must NOT come back labeled "sale", even though it's the
	// payment that finally settles the invoice to state=paid.
	repaymentDate := fx.date + dayLaterMs
	repayment, err := d.CreatePayment(CreatePaymentRequest{
		OrganizationID: fx.orgID, Direction: "inbound", ClientID: &fx.clientID,
		BankAccountID: register.ID, Amount: 1500, Currency: "EUR", Date: repaymentDate, Method: "cash",
		Applications: []CreatePaymentApplicationRequest{
			{DocumentType: "invoice", DocumentID: loanSale.Invoice.ID, Amount: 1500},
		},
	})
	if err != nil {
		t.Fatalf("CreatePayment (repayment): %v", err)
	}
	// The clearing payment already marked the invoice paid
	// (db/payment_state.go); the explicit call below is the Cash Book's old
	// follow-up, now a no-op, kept so this test still exercises the
	// retroactive-mislabeling risk a state-based Kind would have.
	if _, err := d.UpdateInvoiceState(loanSale.Invoice.ID, "paid"); err != nil {
		t.Fatalf("UpdateInvoiceState: %v", err)
	}

	details, err := d.GetCashMovementDetails(fx.orgID, register.ID, fx.date, repaymentDate)
	if err != nil {
		t.Fatalf("GetCashMovementDetails: %v", err)
	}

	kindByPaymentID := map[string]string{}
	for _, row := range details {
		kindByPaymentID[row.ID] = row.Kind
		if row.Direction != "in" {
			t.Fatalf("row %s: direction = %q, want in", row.ID, row.Direction)
		}
	}

	if got := kindByPaymentID[cashSale.Payment.ID]; got != "sale" {
		t.Fatalf("cash sale payment kind = %q, want sale", got)
	}
	if got := kindByPaymentID[loanSale.Payment.ID]; got != "loan" {
		t.Fatalf("loan deposit payment kind = %q, want loan", got)
	}
	if got := kindByPaymentID[repayment.ID]; got != "repayment" {
		t.Fatalf("repayment kind = %q, want repayment (not state-derived, e.g. not %q)", got, "sale")
	}

	// Sanity: the invoice this repayment settles really is "paid" now —
	// confirming the state-based label this test guards against would have
	// gotten this case wrong.
	settled, err := d.GetInvoice(loanSale.Invoice.ID)
	if err != nil {
		t.Fatalf("GetInvoice: %v", err)
	}
	if settled.State != "paid" {
		t.Fatalf("loan invoice state = %q, want paid after the repayment", settled.State)
	}
}

func TestGetCashMovementDetailsIncludesWithdrawals(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	fx := newGLPostingTestFixture(t, d, "org-cash-movement-details-withdraw")
	register := accountByCode(t, d, fx.orgID, "1010")
	bank := accountByCode(t, d, fx.orgID, "1020")

	note := "Deposit to bank"
	movement, err := d.CreateCashMovement(CreateCashMovementRequest{
		OrganizationID: fx.orgID, AccountID: register.ID, Date: fx.date,
		CounterAccountType: "bank", CounterAccountID: bank.ID, Amount: 5000, Note: &note,
	})
	if err != nil {
		t.Fatalf("CreateCashMovement: %v", err)
	}

	details, err := d.GetCashMovementDetails(fx.orgID, register.ID, fx.date, fx.date)
	if err != nil {
		t.Fatalf("GetCashMovementDetails: %v", err)
	}
	if len(details) != 1 {
		t.Fatalf("len(details) = %d, want 1", len(details))
	}
	row := details[0]
	if row.ID != movement.CashMovement.ID || row.Direction != "out" || row.Kind != "withdrawal" {
		t.Fatalf("withdrawal row = %+v, want id=%s direction=out kind=withdrawal", row, movement.CashMovement.ID)
	}
	if row.ClientName != nil {
		t.Fatalf("withdrawal row has a client name: %v", *row.ClientName)
	}
}

// TestGetCashMovementDetailsIncludesOutboundVendorPayment: an outbound vendor
// payment paid from the register credits it, exactly like a withdrawal, so
// the details list must include it — and the per-transaction in/out sums
// must match GetDailyCashMovements' totals for the day, which are read from
// journal_lines.
func TestGetCashMovementDetailsIncludesOutboundVendorPayment(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	fx := newGLPostingTestFixture(t, d, "org-cash-movement-details-outbound")
	register := accountByCode(t, d, fx.orgID, "1010")
	bank := accountByCode(t, d, fx.orgID, "1020")

	// In: a cash sale into the register.
	if _, err := d.CreateCashSale(CreateCashSaleRequest{
		OrganizationID: fx.orgID, ClientID: fx.clientID, Date: fx.date, Currency: "EUR",
		LineItems: []CreateInvoiceLineItemRequest{
			{Quantity: 2, UnitPrice: 1000, TaxRate: &fx.taxRateID, ProductID: &fx.productID},
		},
		SubTotal: 2000, TaxTotal: 400, Total: 2400,
		AmountReceived: 2400, PaymentMethod: "cash", BankAccountID: register.ID,
	}); err != nil {
		t.Fatalf("CreateCashSale: %v", err)
	}

	// Out: a withdrawal.
	note := "Deposit to bank"
	if _, err := d.CreateCashMovement(CreateCashMovementRequest{
		OrganizationID: fx.orgID, AccountID: register.ID, Date: fx.date,
		CounterAccountType: "bank", CounterAccountID: bank.ID, Amount: 300, Note: &note,
	}); err != nil {
		t.Fatalf("CreateCashMovement: %v", err)
	}

	// Out: a vendor bill paid from the register.
	bill := fx.createIncomingInvoice(t, d, "bill-outbound-1", 1, 1000) // total 1200
	if _, err := d.UpdateIncomingInvoiceState(bill.ID, "approved"); err != nil {
		t.Fatalf("UpdateIncomingInvoiceState(approved): %v", err)
	}
	reference := "PAY-REF-1"
	if _, err := d.CreatePayment(CreatePaymentRequest{
		OrganizationID: fx.orgID, Direction: "outbound", VendorID: &fx.vendorID,
		BankAccountID: register.ID, Amount: 1200, Currency: "EUR", Date: fx.date,
		Method: "bank_transfer", Reference: &reference,
		Applications: []CreatePaymentApplicationRequest{
			{DocumentType: "incoming_invoice", DocumentID: bill.ID, Amount: 1200},
		},
	}); err != nil {
		t.Fatalf("CreatePayment (outbound): %v", err)
	}

	details, err := d.GetCashMovementDetails(fx.orgID, register.ID, fx.date, fx.date)
	if err != nil {
		t.Fatalf("GetCashMovementDetails: %v", err)
	}
	var inSum, outSum int64
	var vendorRow *CashMovementDetail
	for i := range details {
		row := &details[i]
		if row.Direction == "in" {
			inSum += row.Amount
		} else {
			outSum += row.Amount
		}
		if row.Kind == "vendor_payment" {
			vendorRow = row
		}
	}
	if vendorRow == nil {
		t.Fatalf("details have no vendor_payment row: %+v", details)
	}
	if vendorRow.Direction != "out" || vendorRow.Amount != 1200 {
		t.Fatalf("vendor payment row = %+v, want direction=out amount=1200", vendorRow)
	}
	if vendorRow.VendorName == nil || *vendorRow.VendorName != "Test Vendor" {
		t.Fatalf("vendor payment name = %v, want Test Vendor", vendorRow.VendorName)
	}
	if vendorRow.InvoiceNumber == nil || *vendorRow.InvoiceNumber != bill.VendorInvoiceNumber {
		t.Fatalf("vendor payment bill number = %v, want %s", vendorRow.InvoiceNumber, bill.VendorInvoiceNumber)
	}
	if vendorRow.Note == nil || *vendorRow.Note != reference {
		t.Fatalf("vendor payment reference = %v, want %s", vendorRow.Note, reference)
	}

	daily, err := d.GetDailyCashMovements(fx.orgID, register.ID, fx.date, fx.date)
	if err != nil {
		t.Fatalf("GetDailyCashMovements: %v", err)
	}
	if len(daily) != 1 {
		t.Fatalf("len(daily) = %d, want 1", len(daily))
	}
	if daily[0].In != inSum || daily[0].Out != outSum {
		t.Fatalf("daily totals in/out = %d/%d, details sum = %d/%d",
			daily[0].In, daily[0].Out, inSum, outSum)
	}
}

// TestGetCashMovementDetailsShowsForeignCurrencyOutboundInRegisterCurrency is
// F213's outbound case: a USD bill paid from the register at 3.4 must show the
// register line's functional-currency credit (340000), not the payment's own
// 100000, so the row agrees with the day's Out total.
func TestGetCashMovementDetailsShowsForeignCurrencyOutboundInRegisterCurrency(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	fx := newGLPostingTestFixture(t, d, "org-cash-movement-details-fx-out")
	register := accountByCode(t, d, fx.orgID, "1010")

	bill, err := d.CreateIncomingInvoice(CreateIncomingInvoiceRequest{
		OrganizationID: fx.orgID, VendorID: fx.vendorID, VendorInvoiceNumber: "bill-usd-fx-out",
		Date: fx.date, Currency: "USD", ExchangeRate: ptr(3.40),
		SubTotal: 100000, TaxTotal: 0, Total: 100000,
		LineItems: []CreateInvoiceLineItemRequest{{Quantity: 1, UnitPrice: 100000, ProductID: &fx.productID}},
	})
	if err != nil {
		t.Fatalf("CreateIncomingInvoice: %v", err)
	}
	if _, err := d.UpdateIncomingInvoiceState(bill.ID, "approved"); err != nil {
		t.Fatalf("UpdateIncomingInvoiceState(approved): %v", err)
	}
	if _, err := d.CreatePayment(CreatePaymentRequest{
		OrganizationID: fx.orgID, Direction: "outbound", VendorID: &fx.vendorID,
		BankAccountID: register.ID, Amount: 100000, Currency: "USD", ExchangeRate: ptr(3.40),
		Date: fx.date, Method: "cash",
		Applications: []CreatePaymentApplicationRequest{
			{DocumentType: "incoming_invoice", DocumentID: bill.ID, Amount: 100000},
		},
	}); err != nil {
		t.Fatalf("CreatePayment: %v", err)
	}

	details, err := d.GetCashMovementDetails(fx.orgID, register.ID, fx.date, fx.date)
	if err != nil {
		t.Fatalf("GetCashMovementDetails: %v", err)
	}
	var outSum int64
	var vendorRow *CashMovementDetail
	for i := range details {
		if details[i].Direction == "out" {
			outSum += details[i].Amount
		}
		if details[i].Kind == "vendor_payment" {
			vendorRow = &details[i]
		}
	}
	if vendorRow == nil {
		t.Fatalf("details have no vendor_payment row: %+v", details)
	}
	if vendorRow.Amount != 340000 {
		t.Fatalf("vendor payment row amount = %d, want 340000 (USD 100000 @ 3.4)", vendorRow.Amount)
	}

	daily, err := d.GetDailyCashMovements(fx.orgID, register.ID, fx.date, fx.date)
	if err != nil {
		t.Fatalf("GetDailyCashMovements: %v", err)
	}
	if len(daily) != 1 || daily[0].Out != outSum || daily[0].In != 0 {
		t.Fatalf("daily in/out = %+v, details out sum = %d", daily, outSum)
	}
}

// TestGetCashMovementDetailsShowsForeignCurrencyInboundInRegisterCurrency is
// F213's inbound case: one USD payment at 3.4 applied to two invoices. Its
// register debit (340000) is split across the two application rows in
// proportion to what each applied, so they still add up to the day's In.
func TestGetCashMovementDetailsShowsForeignCurrencyInboundInRegisterCurrency(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	fx := newGLPostingTestFixture(t, d, "org-cash-movement-details-fx-in")
	register := accountByCode(t, d, fx.orgID, "1010")

	invoice := func(number string, total int64) *Invoice {
		t.Helper()
		inv, err := d.CreateInvoice(CreateInvoiceRequest{
			OrganizationID: fx.orgID, Number: number, ClientID: fx.clientID,
			Date: fx.date, Currency: "USD", ExchangeRate: ptr(3.40),
			SubTotal: total, TaxTotal: 0, Total: total,
			LineItems: []CreateInvoiceLineItemRequest{{Quantity: 1, UnitPrice: float64(total), ProductID: &fx.productID}},
		})
		if err != nil {
			t.Fatalf("CreateInvoice(%s): %v", number, err)
		}
		if _, err := d.UpdateInvoiceState(inv.ID, "sent"); err != nil {
			t.Fatalf("UpdateInvoiceState(%s): %v", number, err)
		}
		return inv
	}
	first := invoice("inv-usd-1", 60000)
	second := invoice("inv-usd-2", 40000)

	if _, err := d.CreatePayment(CreatePaymentRequest{
		OrganizationID: fx.orgID, Direction: "inbound", ClientID: &fx.clientID,
		BankAccountID: register.ID, Amount: 100000, Currency: "USD", ExchangeRate: ptr(3.40),
		Date: fx.date, Method: "cash",
		Applications: []CreatePaymentApplicationRequest{
			{DocumentType: "invoice", DocumentID: first.ID, Amount: 60000},
			{DocumentType: "invoice", DocumentID: second.ID, Amount: 40000},
		},
	}); err != nil {
		t.Fatalf("CreatePayment: %v", err)
	}

	details, err := d.GetCashMovementDetails(fx.orgID, register.ID, fx.date, fx.date)
	if err != nil {
		t.Fatalf("GetCashMovementDetails: %v", err)
	}
	amountByInvoice := map[string]int64{}
	var inSum int64
	for _, row := range details {
		if row.Direction != "in" || row.InvoiceID == nil {
			t.Fatalf("unexpected detail row: %+v", row)
		}
		amountByInvoice[*row.InvoiceID] = row.Amount
		inSum += row.Amount
	}
	if got := amountByInvoice[first.ID]; got != 204000 {
		t.Fatalf("first invoice row = %d, want 204000 (USD 60000 @ 3.4)", got)
	}
	if got := amountByInvoice[second.ID]; got != 136000 {
		t.Fatalf("second invoice row = %d, want 136000 (USD 40000 @ 3.4)", got)
	}

	daily, err := d.GetDailyCashMovements(fx.orgID, register.ID, fx.date, fx.date)
	if err != nil {
		t.Fatalf("GetDailyCashMovements: %v", err)
	}
	if len(daily) != 1 || daily[0].In != inSum || daily[0].Out != 0 {
		t.Fatalf("daily in/out = %+v, details in sum = %d", daily, inSum)
	}
}

// splitRegisterCents must spread the register line exactly, with the whole
// rounding residual on the last application, and leave an all-functional
// payment's own amounts untouched.
func TestSplitRegisterCents(t *testing.T) {
	t.Parallel()
	register := int64(100)
	got := splitRegisterCents(&register, []int64{1, 1, 1})
	if want := []int64{33, 33, 34}; !reflect.DeepEqual(got, want) {
		t.Fatalf("split = %v, want %v", got, want)
	}
	register = 340000
	got = splitRegisterCents(&register, []int64{60000, 40000})
	if want := []int64{204000, 136000}; !reflect.DeepEqual(got, want) {
		t.Fatalf("split = %v, want %v", got, want)
	}
	// Already the same currency: the applications add up to the line.
	register = 1200
	got = splitRegisterCents(&register, []int64{700, 500})
	if want := []int64{700, 500}; !reflect.DeepEqual(got, want) {
		t.Fatalf("same-currency split = %v, want %v", got, want)
	}
	// No register line: fall back to the applications' own amounts.
	if got := splitRegisterCents(nil, []int64{700, 500}); !reflect.DeepEqual(got, []int64{700, 500}) {
		t.Fatalf("fallback split = %v, want [700 500]", got)
	}
}

// TestGetCashMovementDetailsIncludesNonMidnightMovement is F100's
// regression test: every caller passes the same UTC-midnight value as both
// endpoints to mean "this whole day", but a withdrawal/sale is stamped at
// the moment it actually happened, so the old literal `date >= start AND
// date <= end` matched nothing and the detail table looked empty while the
// day-summary above it (floored to UTC day) showed non-zero totals. A
// movement created at 14:37 must come back for its day.
func TestGetCashMovementDetailsIncludesNonMidnightMovement(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	fx := newGLPostingTestFixture(t, d, "org-cash-movement-details-time")
	register := accountByCode(t, d, fx.orgID, "1010")
	bank := accountByCode(t, d, fx.orgID, "1020")

	// fx.date is 2025-02-01 00:00:00 UTC; stamp the movement well inside
	// that same UTC day, not on its midnight boundary.
	at := fx.date + 14*60*60*1000 + 37*60*1000 // 14:37 UTC
	note := "Afternoon deposit"
	movement, err := d.CreateCashMovement(CreateCashMovementRequest{
		OrganizationID: fx.orgID, AccountID: register.ID, Date: at,
		CounterAccountType: "bank", CounterAccountID: bank.ID, Amount: 1234, Note: &note,
	})
	if err != nil {
		t.Fatalf("CreateCashMovement: %v", err)
	}

	// Same UTC-midnight value twice — exactly what cash-book.tsx /
	// report_export.go send for one day.
	details, err := d.GetCashMovementDetails(fx.orgID, register.ID, fx.date, fx.date)
	if err != nil {
		t.Fatalf("GetCashMovementDetails: %v", err)
	}
	found := false
	for _, row := range details {
		if row.ID == movement.CashMovement.ID {
			found = true
			if row.Direction != "out" || row.Kind != "withdrawal" || row.Amount != 1234 {
				t.Fatalf("non-midnight row = %+v, want direction=out kind=withdrawal amount=1234", row)
			}
		}
	}
	if !found {
		t.Fatalf("movement stamped %d (14:37 UTC) was not returned for its UTC day [%d, %d]", at, fx.date, fx.date)
	}
}

func TestGetLoanStatusExcludesCashSaleIncludesSettledLoan(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	fx := newGLPostingTestFixture(t, d, "org-loan-status")
	register := accountByCode(t, d, fx.orgID, "1010")

	cashSale, err := d.CreateCashSale(CreateCashSaleRequest{
		OrganizationID: fx.orgID, ClientID: fx.clientID, Date: fx.date, Currency: "EUR",
		LineItems: []CreateInvoiceLineItemRequest{
			{Quantity: 2, UnitPrice: 1000, TaxRate: &fx.taxRateID, ProductID: &fx.productID},
		},
		SubTotal: 2000, TaxTotal: 400, Total: 2400,
		AmountReceived: 2400, PaymentMethod: "cash", BankAccountID: register.ID,
	})
	if err != nil {
		t.Fatalf("CreateCashSale (cash): %v", err)
	}

	settledLoan, err := d.CreateCashSale(CreateCashSaleRequest{
		OrganizationID: fx.orgID, ClientID: fx.clientID, Date: fx.date, Currency: "EUR",
		LineItems: []CreateInvoiceLineItemRequest{
			{Quantity: 2, UnitPrice: 1000, TaxRate: &fx.taxRateID, ProductID: &fx.productID},
		},
		SubTotal: 2000, TaxTotal: 400, Total: 2400,
		AmountReceived: 900, PaymentMethod: "cash", BankAccountID: register.ID,
	})
	if err != nil {
		t.Fatalf("CreateCashSale (settled loan): %v", err)
	}
	if _, err := d.CreatePayment(CreatePaymentRequest{
		OrganizationID: fx.orgID, Direction: "inbound", ClientID: &fx.clientID,
		BankAccountID: register.ID, Amount: 1500, Currency: "EUR", Date: fx.date + dayLaterMs, Method: "cash",
		Applications: []CreatePaymentApplicationRequest{
			{DocumentType: "invoice", DocumentID: settledLoan.Invoice.ID, Amount: 1500},
		},
	}); err != nil {
		t.Fatalf("CreatePayment (settle loan): %v", err)
	}

	openLoan, err := d.CreateCashSale(CreateCashSaleRequest{
		OrganizationID: fx.orgID, ClientID: fx.clientID, Date: fx.date, Currency: "EUR",
		LineItems: []CreateInvoiceLineItemRequest{
			{Quantity: 2, UnitPrice: 1000, TaxRate: &fx.taxRateID, ProductID: &fx.productID},
		},
		SubTotal: 2000, TaxTotal: 400, Total: 2400,
		AmountReceived: 400, PaymentMethod: "cash", BankAccountID: register.ID,
	})
	if err != nil {
		t.Fatalf("CreateCashSale (open loan): %v", err)
	}

	rows, err := d.GetLoanStatus(fx.orgID, "")
	if err != nil {
		t.Fatalf("GetLoanStatus: %v", err)
	}
	byInvoiceID := map[string]LoanStatusRow{}
	for _, r := range rows {
		byInvoiceID[r.InvoiceID] = r
	}

	if _, present := byInvoiceID[cashSale.Invoice.ID]; present {
		t.Fatalf("a pure cash sale should not appear in loan status")
	}
	settled, present := byInvoiceID[settledLoan.Invoice.ID]
	if !present {
		t.Fatalf("a since-settled loan should still appear in loan status")
	}
	if settled.Amount != 2400 || settled.Paid != 2400 || settled.Outstanding != 0 {
		t.Fatalf("settled loan row = %+v, want amount=2400 paid=2400 outstanding=0", settled)
	}
	open, present := byInvoiceID[openLoan.Invoice.ID]
	if !present {
		t.Fatalf("a still-open loan should appear in loan status")
	}
	if open.Amount != 2400 || open.Paid != 400 || open.Outstanding != 2000 {
		t.Fatalf("open loan row = %+v, want amount=2400 paid=400 outstanding=2000", open)
	}

	filtered, err := d.GetLoanStatus(fx.orgID, fx.clientID)
	if err != nil {
		t.Fatalf("GetLoanStatus (filtered): %v", err)
	}
	if len(filtered) != len(rows) {
		t.Fatalf("filtering by the only client changed the row count: %d vs %d", len(filtered), len(rows))
	}

	otherClient, err := d.CreateClient(CreateClientRequest{OrganizationID: fx.orgID, Name: ptr("Someone Else")})
	if err != nil {
		t.Fatalf("CreateClient: %v", err)
	}
	filteredOut, err := d.GetLoanStatus(fx.orgID, otherClient.ID)
	if err != nil {
		t.Fatalf("GetLoanStatus (other client): %v", err)
	}
	if len(filteredOut) != 0 {
		t.Fatalf("filtering by an unrelated client returned %d rows, want 0", len(filteredOut))
	}
}

func TestGetLoanStatusSortsOldestFirst(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	fx := newGLPostingTestFixture(t, d, "org-loan-status-order")
	register := accountByCode(t, d, fx.orgID, "1010")

	makeLoan := func(date int64) string {
		sale, err := d.CreateCashSale(CreateCashSaleRequest{
			OrganizationID: fx.orgID, ClientID: fx.clientID, Date: date, Currency: "EUR",
			LineItems: []CreateInvoiceLineItemRequest{
				{Quantity: 1, UnitPrice: 2400, ProductID: &fx.productID},
			},
			SubTotal: 2400, TaxTotal: 0, Total: 2400,
			AmountReceived: 400, PaymentMethod: "cash", BankAccountID: register.ID,
		})
		if err != nil {
			t.Fatalf("CreateCashSale: %v", err)
		}
		return sale.Invoice.ID
	}

	// Created newest-first on purpose, so a pass can't be an accident of
	// insertion order.
	newest := makeLoan(fx.date)
	middle := makeLoan(fx.date - dayLaterMs)
	oldest := makeLoan(fx.date - 2*dayLaterMs)

	rows, err := d.GetLoanStatus(fx.orgID, "")
	if err != nil {
		t.Fatalf("GetLoanStatus: %v", err)
	}
	got := make([]string, 0, len(rows))
	for _, r := range rows {
		got = append(got, r.InvoiceID)
	}
	want := []string{oldest, middle, newest}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("loan order = %v, want oldest-first %v", got, want)
	}
}
