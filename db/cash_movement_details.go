package db

import (
	"fmt"
	"math/big"
	"sort"
)

// CashMovementDetail is one register transaction on a given day — the
// per-line detail behind GetDailyCashMovements' daily In/Out aggregate.
//
// Kind classifies each inbound payment by its position against the
// invoice it settles, computed from *when the payment happened*, not the
// invoice's current state. State is retroactive and would get this
// backwards: a three-month-old loan repaid today flips that invoice to
// "paid" the moment the balance clears, so a state-based label would
// relabel *today's* repayment — and, navigating back, the *original
// deposit* too — as a plain "sale". The first-payment-application signal
// below is recorded history, not a current value, so it never changes
// once written:
//   - "sale": the invoice's first-ever payment application, for the full
//     total — a cash sale settled in one shot.
//   - "loan": the invoice's first-ever payment application, for less
//     than the total — a loan sale's upfront deposit (a zero-deposit
//     loan has no payment row at all, so it never appears here — see
//     GetLoanStatus for those).
//   - "repayment": any later payment against an invoice that already had
//     one — collecting an outstanding loan sale's balance.
//
// The "out" side is either a cash_movements withdrawal (kind "withdrawal")
// or an outbound vendor payment made from the register (kind
// "vendor_payment", with the vendor name and bill number(s)).
//
// Voided payments are excluded. GetDailyCashMovements' aggregate sums
// journal_lines for status IN ('posted','reversed'), so a payment voided
// on a *later* day still contributes its original amount to the *earlier*
// day's In total there — this list, scoped to currently-posted payments
// only, can therefore undercount relative to the aggregate panel above it
// for a day that had a since-voided payment. Deliberately not reconciled
// further: the same "visibility, not a guarantee" stance
// GetInventoryValuation's Difference already takes elsewhere.
type CashMovementDetail struct {
	ID            string  `json:"id"`
	Date          int64   `json:"date"`
	Direction     string  `json:"direction"` // "in" | "out"
	Kind          string  `json:"kind"`      // "sale" | "loan" | "repayment" | "withdrawal" | "vendor_payment"
	Amount        int64   `json:"amount"`
	ClientName    *string `json:"clientName"`
	VendorName    *string `json:"vendorName"`
	InvoiceID     *string `json:"invoiceId"`
	InvoiceNumber *string `json:"invoiceNumber"`
	Note          *string `json:"note"`
}

// GetCashMovementDetails is GetDailyCashMovements' per-transaction drill
// down for accountID covering the calendar days (in the organization's time
// zone, orgLocation) that startDate and endDate fall in, inclusive of both.
// Three sources, merged and sorted by date: inbound payments applied to an
// invoice (the "in" side — a withdrawal is never an application, see
// CreateCashMovement), cash_movements withdrawals (an "out" row, always
// kind "withdrawal" — cash_movements has no client and no invoice to
// attach), and outbound vendor payments paid from this register (an "out"
// row, kind "vendor_payment", carrying the vendor and the settled
// bill number(s)).
//
// Every Amount is functional-currency cents, read from the payment's own
// line on this register in the ledger — the same source GetDailyCashMovements
// sums — never the payment's currency (F213), so the rows add up to that
// panel's In/Out for the day even for a foreign-currency payment.
//
// Both endpoints are interpreted as *days*, not as literal instants: each
// is a calendarDayMs (UTC noon of the picked date, src/routes/cash-book.tsx;
// db/report_export.go passes it through), decoded by its UTC date to that
// day's midnight in the organization's zone (calendarDayStart, the same as
// GetDailyCashMovements), and the filter is [start day, end day + 1 day).
// This is deliberate, because every caller passes one day twice to mean
// "this whole day", while the
// stored timestamps carry real time-of-day — a live sale or withdrawal is
// stamped at the moment it happened — so a literal >= / <= on that instant
// silently matched only a row stamped exactly 00:00:00.000. Flooring here
// instead of expanding at the call site keeps that same-day call working and
// also treats a genuine multi-day range as covering every day from start's
// day through end's day, rather than degrading to a zero-width window
// whenever both endpoints share an instant.
func (d *Database) GetCashMovementDetails(organizationID, accountID string, startDate, endDate int64) ([]CashMovementDetail, error) {
	if _, err := d.resolveCashReportAccount(organizationID, accountID); err != nil {
		return nil, err
	}
	if endDate < startDate {
		return nil, newValidationError("endDate must not be before startDate")
	}

	loc, err := organizationLocation(d.DB, organizationID)
	if err != nil {
		return nil, err
	}
	startMs := calendarDayStart(startDate, loc).UnixMilli()
	endExclusiveMs := calendarDayStart(endDate, loc).AddDate(0, 0, 1).UnixMilli()

	type paymentRow struct {
		ID            string  `db:"id"`
		Date          int64   `db:"date"`
		Amount        int64   `db:"amount"`
		RegisterCents *int64  `db:"registerCents"`
		ClientName    *string `db:"clientName"`
		InvoiceID     string  `db:"invoiceId"`
		InvoiceNumber string  `db:"invoiceNumber"`
		Kind          string  `db:"kind"`
		Note          *string `db:"note"`
	}
	payments := []paymentRow{}
	// rn is ranked over EVERY payment ever applied to the invoice,
	// regardless of which account or date range it landed in — "is this
	// the first payment" is a fact about the invoice's whole history, not
	// something the caller's own date/account filter should be able to
	// change. Only the outer query restricts to this account and range.
	//
	// The documentId IN (...) restricts the ranking to invoices that have at
	// least one payment in the requested account/window — their full
	// histories are still ranked (so rn stays correct), but invoices untouched
	// by the window are never ranked at all. Without it the CTE ranked every
	// payment application in the organization on every drill-down
	// (db says the planner otherwise scans the whole ranked set).
	//
	// registerCents is the payment's own line on this register (debit for an
	// inbound, credit for an outbound): the functional-currency amount
	// GetDailyCashMovements totals, unlike appliedAmount/p.amount, which are
	// in the payment's currency (F213). NULL when the payment has no entry or
	// no line on this account, which the caller falls back from.
	err = d.DB.Select(&payments, `
		WITH ranked AS (
			SELECT pa.paymentId, pa.documentId AS invoiceId, pa.amount AS appliedAmount,
			       pa.rowid AS applicationRowid,
			       ROW_NUMBER() OVER (
			           PARTITION BY pa.documentId ORDER BY p.date ASC, pa.rowid ASC
			       ) AS rn
			FROM payment_applications pa
			JOIN payments p ON p.id = pa.paymentId
			WHERE pa.documentType = 'invoice' AND p.status = 'posted' AND p.organizationId = ?
			  AND pa.documentId IN (
			      SELECT pa2.documentId
			      FROM payment_applications pa2
			      JOIN payments p2 ON p2.id = pa2.paymentId
			      WHERE pa2.documentType = 'invoice' AND p2.status = 'posted'
			        AND p2.bankAccountId = ? AND p2.date >= ? AND p2.date < ?
			  )
		)
		SELECT p.id, p.date, r.appliedAmount AS amount,
		       (SELECT SUM(jl.debit) FROM journal_lines jl
		         WHERE jl.journalEntryId = p.journalEntryId AND jl.accountId = p.bankAccountId) AS registerCents,
		       c.name AS clientName,
		       i.id AS invoiceId, i.number AS invoiceNumber, p.notes AS note,
		       CASE WHEN r.rn = 1 AND r.appliedAmount >= i.total THEN 'sale'
		            WHEN r.rn = 1 THEN 'loan'
		            ELSE 'repayment' END AS kind
		FROM ranked r
		JOIN payments p ON p.id = r.paymentId
		JOIN invoices i ON i.id = r.invoiceId
		LEFT JOIN clients c ON c.id = p.clientId
		WHERE p.bankAccountId = ? AND p.date >= ? AND p.date < ?
		ORDER BY p.date ASC, r.applicationRowid ASC`,
		organizationID, accountID, startMs, endExclusiveMs, accountID, startMs, endExclusiveMs,
	)
	if err != nil {
		return nil, fmt.Errorf("get_cash_movement_details payments: %w", err)
	}

	type withdrawalRow struct {
		ID     string  `db:"id"`
		Date   int64   `db:"date"`
		Amount int64   `db:"amount"`
		Note   *string `db:"note"`
	}
	withdrawals := []withdrawalRow{}
	err = d.DB.Select(&withdrawals, `
		SELECT id, date, amount, note
		FROM cash_movements
		WHERE organizationId = ? AND accountId = ? AND date >= ? AND date < ?
		ORDER BY date ASC`,
		organizationID, accountID, startMs, endExclusiveMs,
	)
	if err != nil {
		return nil, fmt.Errorf("get_cash_movement_details withdrawals: %w", err)
	}

	type vendorPaymentRow struct {
		ID             string  `db:"id"`
		Date           int64   `db:"date"`
		Amount         int64   `db:"amount"`
		RegisterCents  *int64  `db:"registerCents"`
		VendorName     *string `db:"vendorName"`
		InvoiceNumbers *string `db:"invoiceNumbers"`
		Reference      *string `db:"reference"`
		Notes          *string `db:"notes"`
	}
	// An outbound payment paid from this register credits it exactly like a
	// withdrawal, so it belongs in the same "out" list. Only posted
	// (non-voided) payments count, mirroring the inbound query above.
	vendorPayments := []vendorPaymentRow{}
	err = d.DB.Select(&vendorPayments, `
		SELECT p.id, p.date, p.amount,
		       (SELECT SUM(jl.credit) FROM journal_lines jl
		         WHERE jl.journalEntryId = p.journalEntryId AND jl.accountId = p.bankAccountId) AS registerCents,
		       v.name AS vendorName,
		       (SELECT GROUP_CONCAT(number, ', ') FROM (
		            SELECT DISTINCT ii.vendorInvoiceNumber AS number
		            FROM payment_applications pa
		            JOIN incoming_invoices ii ON ii.id = pa.documentId
		            WHERE pa.paymentId = p.id AND pa.documentType = 'incoming_invoice'
		              AND ii.vendorInvoiceNumber != ''
		        )) AS invoiceNumbers,
		       p.reference, p.notes
		FROM payments p
		LEFT JOIN vendors v ON v.id = p.vendorId
		WHERE p.organizationId = ? AND p.direction = 'outbound' AND p.status = 'posted'
		  AND p.bankAccountId = ? AND p.date >= ? AND p.date < ?
		ORDER BY p.date ASC`,
		organizationID, accountID, startMs, endExclusiveMs,
	)
	if err != nil {
		return nil, fmt.Errorf("get_cash_movement_details vendor_payments: %w", err)
	}

	// F213: a row's Amount is in the register's (functional) currency, the
	// same source GetDailyCashMovements totals — not the payment's own
	// currency, which would make the rows disagree with the day's In/Out for
	// an FX payment (a USD 1,000.00 payment at 3.4 shows 340000, not 100000).
	// The inbound rows are one per application, so each payment's register
	// debit is split across its applications in proportion to what each
	// applied (splitRegisterCents); all rows of one payment therefore add up
	// exactly to its register line.
	partsByPayment := map[string][]int64{}
	registerByPayment := map[string]*int64{}
	for _, p := range payments {
		if _, seen := partsByPayment[p.ID]; !seen {
			registerByPayment[p.ID] = p.RegisterCents
		}
		partsByPayment[p.ID] = append(partsByPayment[p.ID], p.Amount)
	}
	amountsByPayment := make(map[string][]int64, len(partsByPayment))
	for id, parts := range partsByPayment {
		amountsByPayment[id] = splitRegisterCents(registerByPayment[id], parts)
	}
	applicationIndex := map[string]int{}

	details := make([]CashMovementDetail, 0, len(payments)+len(withdrawals)+len(vendorPayments))
	for _, p := range payments {
		invoiceID, invoiceNumber := p.InvoiceID, p.InvoiceNumber
		amount := amountsByPayment[p.ID][applicationIndex[p.ID]]
		applicationIndex[p.ID]++
		details = append(details, CashMovementDetail{
			ID: p.ID, Date: p.Date, Direction: "in", Kind: p.Kind, Amount: amount,
			ClientName: p.ClientName, InvoiceID: &invoiceID, InvoiceNumber: &invoiceNumber, Note: p.Note,
		})
	}
	for _, w := range withdrawals {
		details = append(details, CashMovementDetail{
			ID: w.ID, Date: w.Date, Direction: "out", Kind: "withdrawal", Amount: w.Amount, Note: w.Note,
		})
	}
	for _, p := range vendorPayments {
		note := p.Reference
		if note == nil || *note == "" {
			note = p.Notes
		}
		amount := p.Amount
		if p.RegisterCents != nil {
			amount = *p.RegisterCents
		}
		details = append(details, CashMovementDetail{
			ID: p.ID, Date: p.Date, Direction: "out", Kind: "vendor_payment", Amount: amount,
			VendorName: p.VendorName, InvoiceNumber: p.InvoiceNumbers, Note: note,
		})
	}
	// Stable so rows sharing a date keep their gathered order, which is where
	// the split's rounding residual sits (the payment's last application).
	sort.SliceStable(details, func(i, j int) bool { return details[i].Date < details[j].Date })
	return details, nil
}

// splitRegisterCents spreads one inbound payment's register line
// (functional-currency cents) over its applications in proportion to their
// own amounts, with the rounding residual on the last one, so the rows of a
// payment sum exactly to the line GetDailyCashMovements totals (F213). When
// the payment is in the organization's currency its applications already add
// up to the line, and each keeps its own amount exactly. A payment with no
// register line (no journal entry, none on this account) falls back to the
// applications' own amounts, today's behaviour.
func splitRegisterCents(register *int64, parts []int64) []int64 {
	amounts := make([]int64, len(parts))
	copy(amounts, parts)
	if register == nil || len(parts) == 0 {
		return amounts
	}
	total := int64(0)
	for _, p := range parts {
		total += p
	}
	if total == 0 || total == *register {
		return amounts
	}
	totalRat := new(big.Rat).SetInt64(*register)
	partsRat := new(big.Rat).SetInt64(total)
	allocated := int64(0)
	for i := 0; i < len(parts)-1; i++ {
		share := new(big.Rat).Mul(totalRat, new(big.Rat).SetInt64(parts[i]))
		share.Quo(share, partsRat)
		cents := roundHalfUp(share, 0).Num().Int64()
		amounts[i] = cents
		allocated += cents
	}
	amounts[len(parts)-1] = *register - allocated
	return amounts
}
