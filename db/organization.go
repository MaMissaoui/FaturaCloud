package db

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"regexp"
	"strings"

	gonanoid "github.com/matoous/go-nanoid/v2"
)

// brandColorPalette is the curated, contrast-checked set of accent colors an
// organization can pick for theme support Phase 1 — deliberately not a
// free-form color picker. An arbitrary hex could land on a color the antd
// theme algorithm can't derive a readable button/text ramp from (too light,
// too low-saturation); every value here was chosen mid-tone enough to stay
// legible in both the light and dark algorithms. This is the server-side
// source of truth: the frontend's swatch list (src/components/organizations/
// brand-color-picker.tsx) must stay in sync with it, since normalizeBrandColor
// below rejects anything not on this list rather than trusting the client.
var brandColorPalette = []string{
	"#2E4CAE", // Indigo
	"#0F7C74", // Teal
	"#1D8A5D", // Emerald
	"#16325C", // Navy
	"#6D3FBF", // Violet
	"#B5502E", // Terracotta
	"#475569", // Slate
}

// normalizeBrandColor validates *p against brandColorPalette and rewrites it
// to the palette's canonical casing. A nil pointer (field omitted from the
// request) passes through unchanged — COALESCE in UpdateOrganization treats
// nil as "leave this field alone". An explicit empty string is a valid,
// deliberate "reset to the default theme color" value, not an error.
func normalizeBrandColor(p *string) (*string, error) {
	if p == nil || *p == "" {
		return p, nil
	}
	for _, c := range brandColorPalette {
		if strings.EqualFold(*p, c) {
			return &c, nil
		}
	}
	return nil, newValidationError("brand color %q is not one of the supported presets", *p)
}

// Cash Book payment methods (migration 0111). cash_only is the default: money
// received at the counter is cash, so it must land in the physical register.
// cash_and_bank lets card/transfer payments into the organization's default
// bank account (defaultCashAccountId) instead.
const (
	CashBookPaymentMethodsCashOnly    = "cash_only"
	CashBookPaymentMethodsCashAndBank = "cash_and_bank"
)

var cashBookPaymentMethods = map[string]bool{
	CashBookPaymentMethodsCashOnly:    true,
	CashBookPaymentMethodsCashAndBank: true,
}

// cashBookBankRegisterMismatch is the 409 shared by the Cash Book posting
// paths and UpdateOrganization: in cash_and_bank the bank account and the
// register must be different accounts, or card/transfer money would post to
// the same account as cash and the register report would mix the two.
const cashBookBankRegisterMismatch = "the default bank account and the cash register must be different accounts to take card or transfer payments"

// validateCashBookAccountPair refuses cash_and_bank when both defaults are
// set to the same account. Either pointer may be nil (unset) or point at ""
// (cleared); only two real values can collide.
func validateCashBookAccountPair(mode string, bankAccountID, registerAccountID *string) error {
	if mode != CashBookPaymentMethodsCashAndBank || bankAccountID == nil || registerAccountID == nil {
		return nil
	}
	if *bankAccountID != "" && *registerAccountID != "" && *bankAccountID == *registerAccountID {
		return newValidationError("%s", cashBookBankRegisterMismatch)
	}
	return nil
}

// validateCashBookPaymentMethods rejects a value outside the two supported
// modes. A nil pointer (field omitted) passes through unchanged, the same
// convention as validateDocumentLanguage; the column is NOT NULL, so an
// explicit "" is refused rather than treated as a clear.
func validateCashBookPaymentMethods(p *string) error {
	if p == nil {
		return nil
	}
	if !cashBookPaymentMethods[*p] {
		return newValidationError("cash book payment methods %q must be cash_only or cash_and_bank", *p)
	}
	return nil
}

// validateDocumentLanguage accepts one of documentLanguages, or "" to clear
// back to the layout-based fallback. A nil pointer (field omitted) passes
// through unchanged, the same convention as normalizeBrandColor.
func validateDocumentLanguage(p *string) error {
	if p == nil || *p == "" || documentLanguages[*p] {
		return nil
	}
	return newValidationError("document language %q is not one of en, de, fr", *p)
}

// invoiceNumberFormatTokens mirrors src/utils/invoice.ts's validVariables —
// generateDocumentNumber (db/cash_sale.go) and generateInvoiceNumber (the
// frontend) both only substitute these; anything else in a {...} placeholder
// is left in the output literally, unsubstituted. The Settings → Invoice
// form already rejects an unrecognized token client-side, but nothing
// stopped an API-only caller (cmd/seed-demo among them, which shipped with
// exactly this bug — {YYYY}/{NNNN} instead of {year}/{number}) from storing
// one directly and silently producing invoice numbers like the literal
// string "INV-{YYYY}-{NNNN}" on every document.
var invoiceNumberFormatTokenPattern = regexp.MustCompile(`\{[^}]+\}`)

// DefaultInvoiceNumberFormat is what an organization numbers invoices with
// when it has no format of its own — the same value the New Organization
// form sends (src/routes/organizations/index.tsx, new.tsx). CreateOrganization
// applies it when a caller omits the format (its explicit NULL used to
// override the column's own default), and CreateCashSale falls back to it
// whenever the stored format is NULL or "" — an organization created
// through the API before that default, or one cleared through the API (""
// clears, the organization-wide convention; Settings → Invoice itself
// requires a value). The Cash Book has no number field to type one into,
// so an empty format used to give every sale an empty invoice number.
const DefaultInvoiceNumberFormat = "#{number}"

var invoiceNumberFormatTokens = map[string]bool{
	"{number}": true, "{year}": true, "{y}": true,
	"{month}": true, "{m}": true, "{day}": true, "{clientCode}": true,
}

// validateInvoiceNumberFormat rejects an unrecognized {...} token, and a
// format that has no counter. A format without {number} produces the same
// invoice number every time, so the first invoice succeeds and every later
// one — including every Cash Book sale — stops at "no free invoice number
// after 1000 tries" (audit F212). A nil pointer (field omitted) or "" (clear,
// which falls back to DefaultInvoiceNumberFormat) passes through unchanged,
// same convention as normalizeBrandColor above — this only validates a value
// the caller is actually trying to set.
func validateInvoiceNumberFormat(p *string) error {
	if p == nil || strings.TrimSpace(*p) == "" {
		return nil
	}
	hasCounter := false
	for _, tok := range invoiceNumberFormatTokenPattern.FindAllString(*p, -1) {
		if !invoiceNumberFormatTokens[tok] {
			return newValidationError("invoice number format %q has an unrecognized variable %q", *p, tok)
		}
		if tok == "{number}" {
			hasCounter = true
		}
	}
	if !hasCounter {
		return newValidationError("invoice number format %q must contain {number}", *p)
	}
	return nil
}

// Organization mirrors the organizations table.
type Organization struct {
	ID                    string   `db:"id"                      json:"id"`
	Code                  *string  `db:"code"                    json:"code"`
	Name                  *string  `db:"name"                    json:"name"`
	Country               *string  `db:"country"                 json:"country"`
	Email                 *string  `db:"email"                   json:"email"`
	Phone                 *string  `db:"phone"                   json:"phone"`
	Website               *string  `db:"website"                 json:"website"`
	RegistrationNumber    *string  `db:"registration_number"     json:"registration_number"`
	Vatin                 *string  `db:"vatin"                   json:"vatin"`
	BankName              *string  `db:"bank_name"               json:"bank_name"`
	IBAN                  *string  `db:"iban"                    json:"iban"`
	Currency              *string  `db:"currency"                json:"currency"`
	MinimumFractionDigits *int64   `db:"minimum_fraction_digits" json:"minimum_fraction_digits"`
	DueDays               *int64   `db:"due_days"                json:"due_days"`
	OverdueCharge         *float64 `db:"overdueCharge"          json:"overdueCharge"`
	CustomerNotes         *string  `db:"customerNotes"           json:"customerNotes"`
	CreatedAt             *string  `db:"createdAt"               json:"createdAt"`
	InvoiceNumberFormat   *string  `db:"invoice_number_format"   json:"invoiceNumberFormat"`
	InvoiceNumberCounter  *int64   `db:"invoice_number_counter"  json:"invoiceNumberCounter"`
	DateFormat            *string  `db:"date_format"             json:"date_format"`

	// Theme support Phase 1: an accent color from brandColorPalette above.
	// Nullable/empty both mean "use antd's default blue" — see that var's
	// comment for why they're kept distinct rather than collapsed to one.
	BrandColor *string `db:"brandColor" json:"brandColor"`

	// 3-way matching tolerance policy (percent). Zero means any variance is flagged.
	MatchPriceTolerancePercent    *float64 `db:"match_price_tolerance_percent"    json:"match_price_tolerance_percent"`
	MatchQuantityTolerancePercent *float64 `db:"match_quantity_tolerance_percent" json:"match_quantity_tolerance_percent"`

	// EN 16931 (XRechnung/ZUGFeRD) seller fields. address/country above are
	// kept as free-text legacy display fields; these structured columns are
	// what e-invoice export reads and validates.
	BIC         *string `db:"bic"           json:"bic"`
	TaxNumber   *string `db:"tax_number"    json:"tax_number"`
	Street      *string `db:"street"        json:"street"`
	HouseNumber *string `db:"house_number"  json:"house_number"`
	PostalCode  *string `db:"postal_code"   json:"postal_code"`
	City        *string `db:"city"          json:"city"`
	CountryCode *string `db:"country_code"  json:"country_code"`

	// GL default accounts auto-posting resolves against when a document/tax
	// rate/product doesn't name a more specific account — seeded by
	// seedDefaultChartOfAccounts (db/account.go), editable afterward here.
	// Nullable: an org can use the chart of accounts + manual entries before
	// any of these are wired up; auto-posting is refused with a 409 (not a
	// 500) when a default it needs is unset.
	DefaultArAccountID        *string `db:"defaultArAccountId"        json:"defaultArAccountId"`
	DefaultApAccountID        *string `db:"defaultApAccountId"        json:"defaultApAccountId"`
	DefaultRevenueAccountID   *string `db:"defaultRevenueAccountId"   json:"defaultRevenueAccountId"`
	DefaultExpenseAccountID   *string `db:"defaultExpenseAccountId"   json:"defaultExpenseAccountId"`
	DefaultCashAccountID      *string `db:"defaultCashAccountId"      json:"defaultCashAccountId"`
	FxGainAccountID           *string `db:"fxGainAccountId"           json:"fxGainAccountId"`
	FxLossAccountID           *string `db:"fxLossAccountId"           json:"fxLossAccountId"`
	RetainedEarningsAccountID *string `db:"retainedEarningsAccountId" json:"retainedEarningsAccountId"`
	// DATEV export (Phase 5). datevClearingAccountId is the multi-line
	// Gegenkonto fallback for manual entries with more than one line per
	// side — see the design decision in the plan.
	DatevClearingAccountID *string `db:"datevClearingAccountId" json:"datevClearingAccountId"`
	DatevConsultantNumber  *string `db:"datev_consultant_number" json:"datev_consultant_number"`
	DatevClientNumber      *string `db:"datev_client_number"     json:"datev_client_number"`

	// Phase 7 (inventory/COGS GL integration). No per-product override —
	// one Inventory/GRNI/COGS/Adjustment account per organization.
	DefaultInventoryAccountID           *string `db:"defaultInventoryAccountId"           json:"defaultInventoryAccountId"`
	DefaultGRNIAccountID                *string `db:"defaultGRNIAccountId"                json:"defaultGRNIAccountId"`
	DefaultCOGSAccountID                *string `db:"defaultCOGSAccountId"                json:"defaultCOGSAccountId"`
	DefaultInventoryAdjustmentAccountID *string `db:"defaultInventoryAdjustmentAccountId" json:"defaultInventoryAdjustmentAccountId"`

	// F114 (China imports): the credit side of a receipt's allocated landed
	// cost (freight+customs) when its purchase order belongs to an import —
	// see db/gl_posting.go's buildReceiptGRNILines/applyLandedCost. Separate
	// from DefaultGRNIAccountID above since GRNI represents only the
	// vendor-invoiceable goods value.
	DefaultImportCostsPayableAccountID *string `db:"defaultImportCostsPayableAccountId" json:"defaultImportCostsPayableAccountId"`

	// The Cash Book screen's register balance/daily-movements report/cash
	// withdrawal feature all need to know which account is the physical
	// till — DefaultCashAccountID above cannot be reused for this: every
	// chart-of-accounts template wires it to the Bank account, never the
	// literal Cash/Kasse/Caisse leaf account (db/account.go's
	// defaultChartOfAccounts/skr04ChartOfAccounts/pcgChartOfAccounts, all
	// three chart templates). Nullable like every other default account;
	// unconfigured refuses with a 409, not a 500.
	DefaultCashRegisterAccountID *string `db:"defaultCashRegisterAccountId" json:"defaultCashRegisterAccountId"`

	// Invoice feature toggles (fiscal stamp / withholding tax, first added
	// for Tunisia invoice support) and the document layout this
	// organization's exports render with — three independent settings, not
	// one bundled "Tunisia mode": an organization can enable either feature
	// with any layout, and can switch layouts without it implying anything
	// about which fields its invoices carry. See db/gl_posting.go's
	// resolveStampDutyAccount for the stamp's GL treatment; the toggles
	// themselves are a frontend-only gate (validateInvoiceTotals and
	// buildInvoiceGLLines react to the invoice's own stored values
	// regardless of these flags, the same way they'd react to a value set
	// through the API directly). documentLayout picks which embedded
	// template set every document type's export falls back to when the org
	// has no uploaded override: "tunisia" is the Tunisian "Facture" layout,
	// and NULL/""/"default"/anything else is the generic default layout (see
	// normalizeDocumentLayout in db/templates_embed.go).
	FiscalStampEnabled        *int64  `db:"fiscalStampEnabled"        json:"fiscalStampEnabled"`
	WithholdingTaxEnabled     *int64  `db:"withholdingTaxEnabled"     json:"withholdingTaxEnabled"`
	AmountInWordsEnabled      *int64  `db:"amountInWordsEnabled"      json:"amountInWordsEnabled"`
	DefaultFiscalStampAmount  *int64  `db:"defaultFiscalStampAmount"  json:"defaultFiscalStampAmount"`
	DefaultStampDutyAccountID *string `db:"defaultStampDutyAccountId" json:"defaultStampDutyAccountId"`
	DocumentLayout            *string `db:"documentLayout"            json:"documentLayout"`
	// DocumentLanguage is the language the amount-in-words line is written
	// in: "en", "de" or "fr" (migration 0091). NULL/"" falls back by layout
	// — see documentLanguageFor in db/amount_in_words_lang.go.
	DocumentLanguage *string `db:"documentLanguage" json:"documentLanguage"`
	// Timezone is the IANA zone (e.g. "Africa/Tunis", migration 0092) every
	// server-side calendar-day derivation uses. NULL/"" means UTC — see
	// orgLocation in db/timezone.go.
	Timezone *string `db:"timezone" json:"timezone"`
	// InventoryValuation is "perpetual" (NULL/"" — the default) or
	// "quantity_only" (migration 0093) — see db/inventory_valuation.go.
	InventoryValuation *string `db:"inventoryValuation" json:"inventoryValuation"`
	// IsTest marks a test/demo organization (migration 0099) — a visible
	// marker only (the header and Organizations list tag it); nothing else
	// reads it. cmd/seed-demo sets it on every organization it creates.
	IsTest bool `db:"isTest" json:"isTest"`
	// MasterDataSummaries enables the per-client financial summary on the
	// Clients screen (migration 0100). When false the summary endpoints 409.
	MasterDataSummaries bool `db:"masterDataSummaries" json:"masterDataSummaries"`
	// CashBookPaymentMethods is "cash_only" (migration 0111, the default) or
	// "cash_and_bank": whether the Cash Book accepts card/transfer payments,
	// which then post to defaultCashAccountId instead of the register. The
	// column is NOT NULL DEFAULT 'cash_only' and every write is validated, so
	// reads don't re-normalize it.
	CashBookPaymentMethods string `db:"cashBookPaymentMethods" json:"cashBookPaymentMethods"`
	// HasLogo is computed on read (organizationColumns), not a column: it
	// lets the frontend skip GET /logo for an organization with none, which
	// otherwise answered 404 on every page load. Ignored on writes.
	HasLogo bool `db:"hasLogo" json:"hasLogo"`
}

// CreateOrganizationRequest is the payload for creating an organization.
type CreateOrganizationRequest struct {
	ID                    string   `json:"id"`
	Code                  *string  `json:"code"`
	Name                  *string  `json:"name"`
	Country               *string  `json:"country"`
	Email                 *string  `json:"email"`
	Phone                 *string  `json:"phone"`
	Website               *string  `json:"website"`
	RegistrationNumber    *string  `json:"registration_number"`
	Vatin                 *string  `json:"vatin"`
	BankName              *string  `json:"bank_name"`
	IBAN                  *string  `json:"iban"`
	Currency              *string  `json:"currency"`
	MinimumFractionDigits *int64   `json:"minimum_fraction_digits"`
	DueDays               *int64   `json:"due_days"`
	OverdueCharge         *float64 `json:"overdueCharge"`
	CustomerNotes         *string  `json:"customerNotes"`
	InvoiceNumberFormat   *string  `json:"invoiceNumberFormat"`
	DateFormat            *string  `json:"date_format"`

	BrandColor *string `json:"brandColor"`

	MatchPriceTolerancePercent    *float64 `json:"match_price_tolerance_percent"`
	MatchQuantityTolerancePercent *float64 `json:"match_quantity_tolerance_percent"`

	BIC         *string `json:"bic"`
	TaxNumber   *string `json:"tax_number"`
	Street      *string `json:"street"`
	HouseNumber *string `json:"house_number"`
	PostalCode  *string `json:"postal_code"`
	City        *string `json:"city"`
	CountryCode *string `json:"country_code"`

	// DocumentLayout is accepted on create so a layout picked in the New
	// Organization drawer isn't silently dropped; NULL means the default.
	DocumentLayout         *string `json:"documentLayout"`
	DocumentLanguage       *string `json:"documentLanguage"`
	Timezone               *string `json:"timezone"`
	InventoryValuation     *string `json:"inventoryValuation"`
	IsTest                 *bool   `json:"isTest"`
	MasterDataSummaries    *bool   `json:"masterDataSummaries"`
	CashBookPaymentMethods *string `json:"cashBookPaymentMethods"`

	// The invoice feature flags, 0/1 like UpdateOrganizationRequest's, so a
	// checkbox ticked in the New Organization drawer isn't dropped. Unset
	// means off.
	FiscalStampEnabled    *int64 `json:"fiscalStampEnabled"`
	WithholdingTaxEnabled *int64 `json:"withholdingTaxEnabled"`
	AmountInWordsEnabled  *int64 `json:"amountInWordsEnabled"`
}

// UpdateOrganizationRequest is the payload for updating an organization.
type UpdateOrganizationRequest struct {
	Code                  *string  `json:"code"`
	Name                  *string  `json:"name"`
	Country               *string  `json:"country"`
	Email                 *string  `json:"email"`
	Phone                 *string  `json:"phone"`
	Website               *string  `json:"website"`
	RegistrationNumber    *string  `json:"registration_number"`
	Vatin                 *string  `json:"vatin"`
	BankName              *string  `json:"bank_name"`
	IBAN                  *string  `json:"iban"`
	Currency              *string  `json:"currency"`
	MinimumFractionDigits *int64   `json:"minimum_fraction_digits"`
	DueDays               *int64   `json:"due_days"`
	OverdueCharge         *float64 `json:"overdueCharge"`
	CustomerNotes         *string  `json:"customerNotes"`
	InvoiceNumberFormat   *string  `json:"invoiceNumberFormat"`
	InvoiceNumberCounter  *int64   `json:"invoiceNumberCounter"`
	DateFormat            *string  `json:"date_format"`

	BrandColor *string `json:"brandColor"`

	MatchPriceTolerancePercent    *float64 `json:"match_price_tolerance_percent"`
	MatchQuantityTolerancePercent *float64 `json:"match_quantity_tolerance_percent"`

	BIC         *string `json:"bic"`
	TaxNumber   *string `json:"tax_number"`
	Street      *string `json:"street"`
	HouseNumber *string `json:"house_number"`
	PostalCode  *string `json:"postal_code"`
	City        *string `json:"city"`
	CountryCode *string `json:"country_code"`

	DefaultArAccountID        *string `json:"defaultArAccountId"`
	DefaultApAccountID        *string `json:"defaultApAccountId"`
	DefaultRevenueAccountID   *string `json:"defaultRevenueAccountId"`
	DefaultExpenseAccountID   *string `json:"defaultExpenseAccountId"`
	DefaultCashAccountID      *string `json:"defaultCashAccountId"`
	FxGainAccountID           *string `json:"fxGainAccountId"`
	FxLossAccountID           *string `json:"fxLossAccountId"`
	RetainedEarningsAccountID *string `json:"retainedEarningsAccountId"`
	DatevClearingAccountID    *string `json:"datevClearingAccountId"`
	DatevConsultantNumber     *string `json:"datev_consultant_number"`
	DatevClientNumber         *string `json:"datev_client_number"`

	DefaultInventoryAccountID           *string `json:"defaultInventoryAccountId"`
	DefaultGRNIAccountID                *string `json:"defaultGRNIAccountId"`
	DefaultCOGSAccountID                *string `json:"defaultCOGSAccountId"`
	DefaultInventoryAdjustmentAccountID *string `json:"defaultInventoryAdjustmentAccountId"`
	DefaultImportCostsPayableAccountID  *string `json:"defaultImportCostsPayableAccountId"`
	DefaultCashRegisterAccountID        *string `json:"defaultCashRegisterAccountId"`

	FiscalStampEnabled        *int64  `json:"fiscalStampEnabled"`
	WithholdingTaxEnabled     *int64  `json:"withholdingTaxEnabled"`
	AmountInWordsEnabled      *int64  `json:"amountInWordsEnabled"`
	DefaultFiscalStampAmount  *int64  `json:"defaultFiscalStampAmount"`
	DefaultStampDutyAccountID *string `json:"defaultStampDutyAccountId"`
	DocumentLayout            *string `json:"documentLayout"`
	DocumentLanguage          *string `json:"documentLanguage"`
	Timezone                  *string `json:"timezone"`
	InventoryValuation        *string `json:"inventoryValuation"`
	IsTest                    *bool   `json:"isTest"`
	MasterDataSummaries       *bool   `json:"masterDataSummaries"`
	CashBookPaymentMethods    *string `json:"cashBookPaymentMethods"`
}

// organizationColumns is every organizations column except logo, shared by
// GetOrganizations and GetOrganization. The logo BLOB is never loaded as part
// of the Organization struct — GetOrganizationLogo reads it directly, and the
// only way to read or write it over HTTP is the dedicated /logo endpoints.
// Only whether one is set is read here (hasLogo), with the same "empty means
// none" rule as getOrganizationLogo's 404.
const organizationColumns = `id, code, name, country, email, phone, website,
	       registration_number, vatin, bank_name, iban, currency,
	       minimum_fraction_digits, due_days, overdueCharge, customerNotes,
	       createdAt, invoice_number_format, invoice_number_counter, date_format,
	       brandColor,
	       match_price_tolerance_percent, match_quantity_tolerance_percent,
	       bic, tax_number, street, house_number, postal_code, city, country_code,
	       defaultArAccountId, defaultApAccountId, defaultRevenueAccountId,
	       defaultExpenseAccountId, defaultCashAccountId, fxGainAccountId, fxLossAccountId,
	       retainedEarningsAccountId, datevClearingAccountId,
	       datev_consultant_number, datev_client_number,
	       defaultInventoryAccountId, defaultGRNIAccountId,
	       defaultCOGSAccountId, defaultInventoryAdjustmentAccountId,
	       defaultImportCostsPayableAccountId, defaultCashRegisterAccountId,
	       defaultFiscalStampAmount, defaultStampDutyAccountId, documentLayout,
	       fiscalStampEnabled, withholdingTaxEnabled, amountInWordsEnabled,
	       documentLanguage, timezone, inventoryValuation, isTest, masterDataSummaries,
	       cashBookPaymentMethods,
	       COALESCE(length(logo), 0) > 0 AS hasLogo`

func (d *Database) GetOrganizations() ([]Organization, error) {
	orgs := []Organization{}
	// The list is re-fetched on every auth change and can hold many orgs, so
	// shipping each org's (potentially multi-MB) logo BLOB here is pure waste.
	// `id != ''` excludes a row that should be structurally impossible today
	// (CreateOrganization has generated a nanoid for an empty req.ID since
	// the F68 fix, 2026-08-13) but could still exist from data created
	// before that fix: the frontend treats an empty organization id the same
	// as "no organization selected" everywhere (truthy checks like
	// `!organizationId`/`!!editingId`), so such a row isn't just cosmetically
	// odd — it's unselectable in the org switcher, opens as a blank "New
	// organization" form instead of an edit form when clicked in Settings ▸
	// Organizations, and never shows a Delete button there either (no user
	// can ever be an "admin of the empty-id org"). Filtering it out of the
	// one query every organization list in the app is built on is simpler
	// and safer than chasing down every truthy id-check that assumes an id
	// is never empty.
	err := d.DB.Select(&orgs, `SELECT `+organizationColumns+` FROM organizations WHERE id != '' ORDER BY name ASC`)
	if err != nil {
		return nil, fmt.Errorf("get_organizations: %w", err)
	}
	return orgs, nil
}

func (d *Database) GetOrganization(organizationID string) (*Organization, error) {
	var org Organization
	err := d.DB.Get(&org,
		`SELECT `+organizationColumns+` FROM organizations WHERE id = ? LIMIT 1`,
		organizationID,
	)
	if err != nil {
		return nil, fmt.Errorf("get_organization: %w", err)
	}
	return &org, nil
}

// GetOrganizationLogo returns the raw logo bytes for GET /organizations/{id}/logo.
// Organizations created before this endpoint existed (and the desktop-Fatura
// import that predates migration 0005) may still hold the browser's full
// "data:image/png;base64,..." string stored verbatim as text, from when the
// only write path was JSON-encoding a data URL into the logo column. Detect
// and decode that legacy format on read rather than leaving it to render as
// broken images forever.
func (d *Database) GetOrganizationLogo(organizationID string) ([]byte, error) {
	var logo []byte
	err := d.DB.Get(&logo, `SELECT logo FROM organizations WHERE id = ?`, organizationID)
	if err != nil {
		return nil, fmt.Errorf("get_organization_logo: %w", err)
	}
	if idx := bytes.IndexByte(logo, ','); bytes.HasPrefix(logo, []byte("data:")) && idx != -1 {
		if decoded, err := base64.StdEncoding.DecodeString(string(logo[idx+1:])); err == nil {
			return decoded, nil
		}
	}
	return logo, nil
}

// SetOrganizationLogo overwrites (or, with data == nil, clears) an
// organization's logo. Used by both the upload and delete /logo handlers.
func (d *Database) SetOrganizationLogo(organizationID string, data []byte) (bool, error) {
	res, err := d.DB.Exec(`UPDATE organizations SET logo = ? WHERE id = ?`, data, organizationID)
	if err != nil {
		return false, fmt.Errorf("set_organization_logo: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (d *Database) CreateOrganization(req CreateOrganizationRequest) (*Organization, error) {
	if req.ID == "" {
		req.ID, _ = gonanoid.New()
	}
	if req.Code == nil {
		empty := ""
		req.Code = &empty
	}
	normalizedBrandColor, err := normalizeBrandColor(req.BrandColor)
	if err != nil {
		return nil, err
	}
	req.BrandColor = normalizedBrandColor
	if err := validateDocumentLanguage(req.DocumentLanguage); err != nil {
		return nil, err
	}
	if err := validateTimezone(req.Timezone); err != nil {
		return nil, err
	}
	if err := validateInventoryValuation(req.InventoryValuation); err != nil {
		return nil, err
	}
	if err := validateCashBookPaymentMethods(req.CashBookPaymentMethods); err != nil {
		return nil, err
	}
	cashBookPaymentMethodsValue := CashBookPaymentMethodsCashOnly
	if req.CashBookPaymentMethods != nil {
		cashBookPaymentMethodsValue = *req.CashBookPaymentMethods
	}
	// CreateOrganizationRequest collects no default account ids yet, so the
	// resulting pair is always unset here; the guard still documents that a
	// future create path can't introduce the equal-accounts combination.
	if err := validateCashBookAccountPair(cashBookPaymentMethodsValue, nil, nil); err != nil {
		return nil, err
	}
	if req.InvoiceNumberFormat == nil || strings.TrimSpace(*req.InvoiceNumberFormat) == "" {
		defaultFormat := DefaultInvoiceNumberFormat
		req.InvoiceNumberFormat = &defaultFormat
	}
	if err := validateInvoiceNumberFormat(req.InvoiceNumberFormat); err != nil {
		return nil, err
	}

	tx, err := d.DB.Beginx()
	if err != nil {
		return nil, fmt.Errorf("create_organization begin: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck

	if _, err := tx.Exec(
		`INSERT INTO organizations (
			id, code, name, country, email, phone, website,
			registration_number, vatin, bank_name, iban, currency,
			minimum_fraction_digits, due_days, overdueCharge,
			customerNotes, invoice_number_format, date_format, brandColor,
			bic, tax_number, street, house_number, postal_code, city, country_code,
			documentLayout, documentLanguage, timezone, inventoryValuation, isTest, masterDataSummaries,
			cashBookPaymentMethods,
			fiscalStampEnabled, withholdingTaxEnabled, amountInWordsEnabled
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		req.ID, req.Code, req.Name, req.Country, req.Email, req.Phone, req.Website,
		req.RegistrationNumber, req.Vatin, req.BankName, req.IBAN, req.Currency,
		req.MinimumFractionDigits, req.DueDays, req.OverdueCharge,
		req.CustomerNotes, req.InvoiceNumberFormat, req.DateFormat, req.BrandColor,
		req.BIC, req.TaxNumber, req.Street, req.HouseNumber, req.PostalCode, req.City, req.CountryCode,
		req.DocumentLayout, req.DocumentLanguage, req.Timezone, req.InventoryValuation,
		req.IsTest != nil && *req.IsTest,
		req.MasterDataSummaries == nil || *req.MasterDataSummaries,
		cashBookPaymentMethodsValue,
		req.FiscalStampEnabled != nil && *req.FiscalStampEnabled != 0,
		req.WithholdingTaxEnabled != nil && *req.WithholdingTaxEnabled != 0,
		req.AmountInWordsEnabled != nil && *req.AmountInWordsEnabled != 0,
	); err != nil {
		return nil, fmt.Errorf("create_organization: %w", err)
	}

	// Every organization gets a starter chart of accounts + default journals
	// immediately, so the GL module (manual journal entries at minimum) is
	// usable right away rather than requiring a separate setup step. See
	// seedDefaultChartOfAccounts (db/account.go): req.Country (the New
	// Organization form's free-text country name — org creation collects no
	// ISO country_code) selects a curated SKR04/PCG import when it matches
	// chartTemplates, otherwise the generic starter chart.
	if err := seedDefaultChartOfAccounts(tx, req.ID, req.Country); err != nil {
		return nil, fmt.Errorf("create_organization seed_accounts: %w", err)
	}
	if err := seedDefaultJournals(tx, req.ID); err != nil {
		return nil, fmt.Errorf("create_organization seed_journals: %w", err)
	}
	if err := seedDefaultPaymentTerms(tx, req.ID); err != nil {
		return nil, fmt.Errorf("create_organization seed_payment_terms: %w", err)
	}
	if err := seedDefaultUnitsOfMeasure(tx, req.ID); err != nil {
		return nil, fmt.Errorf("create_organization seed_units_of_measure: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("create_organization commit: %w", err)
	}
	return d.GetOrganization(req.ID)
}

func (d *Database) UpdateOrganization(organizationID string, updates UpdateOrganizationRequest) (*Organization, error) {
	normalizedBrandColor, err := normalizeBrandColor(updates.BrandColor)
	if err != nil {
		return nil, err
	}
	updates.BrandColor = normalizedBrandColor
	if err := validateDocumentLanguage(updates.DocumentLanguage); err != nil {
		return nil, err
	}
	if err := validateTimezone(updates.Timezone); err != nil {
		return nil, err
	}
	if err := validateInventoryValuation(updates.InventoryValuation); err != nil {
		return nil, err
	}
	if err := validateCashBookPaymentMethods(updates.CashBookPaymentMethods); err != nil {
		return nil, err
	}
	if updates.InventoryValuation != nil {
		current, err := d.GetOrganization(organizationID)
		if err != nil {
			return nil, err
		}
		if err := d.checkInventoryValuationSwitch(current, updates.InventoryValuation); err != nil {
			return nil, err
		}
	}
	if err := validateInvoiceNumberFormat(updates.InvoiceNumberFormat); err != nil {
		return nil, err
	}

	// The GL-default account columns are set separately from the COALESCE
	// block below, because COALESCE cannot express what this request needs
	// to say about them (F95, audit 2026-09-14).
	//
	// Every other nullable field here follows one convention: a JSON null
	// (or an omitted key) means "don't touch", and an explicit "" clears
	// the field — brandColor, email, phone and the other 24 plain-text
	// columns all work that way today, because "" is a legal value for a
	// column with no foreign key.
	//
	// These 15 are the exception, and were the exception by accident rather
	// than by decision: "" is NOT a legal value for a column with a foreign
	// key, so it failed with a raw constraint violation, while nil meant
	// "keep". Neither spelling could unset one — an organization could
	// never remove a GL default once set, and the Select allowClear in the
	// UI offered a clear that did nothing.
	//
	// Emitting the assignments in Go rather than via COALESCE lets the same
	// three-way convention hold for them too: omitted -> not in the SET
	// clause at all, "" -> `col = NULL`, a value -> `col = ?`. Column names
	// come from the Go literal below, never from the request.
	accountDefaults := []struct {
		column string
		value  *string
	}{
		{"defaultArAccountId", updates.DefaultArAccountID},
		{"defaultApAccountId", updates.DefaultApAccountID},
		{"defaultRevenueAccountId", updates.DefaultRevenueAccountID},
		{"defaultExpenseAccountId", updates.DefaultExpenseAccountID},
		{"defaultCashAccountId", updates.DefaultCashAccountID},
		{"fxGainAccountId", updates.FxGainAccountID},
		{"fxLossAccountId", updates.FxLossAccountID},
		{"retainedEarningsAccountId", updates.RetainedEarningsAccountID},
		{"datevClearingAccountId", updates.DatevClearingAccountID},
		{"defaultInventoryAccountId", updates.DefaultInventoryAccountID},
		{"defaultGRNIAccountId", updates.DefaultGRNIAccountID},
		{"defaultCOGSAccountId", updates.DefaultCOGSAccountID},
		{"defaultInventoryAdjustmentAccountId", updates.DefaultInventoryAdjustmentAccountID},
		{"defaultImportCostsPayableAccountId", updates.DefaultImportCostsPayableAccountID},
		{"defaultStampDutyAccountId", updates.DefaultStampDutyAccountID},
		{"defaultCashRegisterAccountId", updates.DefaultCashRegisterAccountID},
	}
	var accountSet strings.Builder
	accountArgs := []any{}
	for _, f := range accountDefaults {
		switch {
		case f.value == nil:
			// Omitted: leave the column out of the statement entirely.
		case *f.value == "":
			accountSet.WriteString(",\n\t\t     " + f.column + " = NULL")
		default:
			// The foreign key only proves the account exists; like every
			// other account reference, it must be this organization's own
			// (audit F193).
			account, err := d.GetAccount(*f.value)
			if err != nil {
				return nil, newValidationError("%s: account not found", f.column)
			}
			if err := requireSameOrg(organizationID, account.OrganizationID, f.column); err != nil {
				return nil, err
			}
			accountSet.WriteString(",\n\t\t     " + f.column + " = ?")
			accountArgs = append(accountArgs, *f.value)
		}
	}

	// cash_and_bank needs the bank and the register to be different accounts.
	// Compute the resulting pair with the same three-state rule the columns
	// use (omitted keeps, "" clears) before writing, so a selection that
	// passes validation now can't leave the organization unable to take
	// card/transfer money.
	if updates.CashBookPaymentMethods != nil ||
		updates.DefaultCashAccountID != nil || updates.DefaultCashRegisterAccountID != nil {
		current, err := d.GetOrganization(organizationID)
		if err != nil {
			return nil, err
		}
		mode := current.CashBookPaymentMethods
		if updates.CashBookPaymentMethods != nil {
			mode = *updates.CashBookPaymentMethods
		}
		bankAccountID := current.DefaultCashAccountID
		if updates.DefaultCashAccountID != nil {
			bankAccountID = updates.DefaultCashAccountID
		}
		registerAccountID := current.DefaultCashRegisterAccountID
		if updates.DefaultCashRegisterAccountID != nil {
			registerAccountID = updates.DefaultCashRegisterAccountID
		}
		if err := validateCashBookAccountPair(mode, bankAccountID, registerAccountID); err != nil {
			return nil, err
		}
	}

	query := `UPDATE organizations
		 SET code                   = COALESCE(?, code),
		     name                   = COALESCE(?, name),
		     country                = COALESCE(?, country),
		     email                  = COALESCE(?, email),
		     phone                  = COALESCE(?, phone),
		     website                = COALESCE(?, website),
		     registration_number    = COALESCE(?, registration_number),
		     vatin                  = COALESCE(?, vatin),
		     bank_name              = COALESCE(?, bank_name),
		     iban                   = COALESCE(?, iban),
		     currency               = COALESCE(?, currency),
		     minimum_fraction_digits = COALESCE(?, minimum_fraction_digits),
		     due_days               = COALESCE(?, due_days),
		     overdueCharge          = COALESCE(?, overdueCharge),
		     customerNotes          = COALESCE(?, customerNotes),
		     invoice_number_format  = COALESCE(?, invoice_number_format),
		     invoice_number_counter = COALESCE(?, invoice_number_counter),
		     date_format            = COALESCE(?, date_format),
		     brandColor             = COALESCE(?, brandColor),
		     match_price_tolerance_percent    = COALESCE(?, match_price_tolerance_percent),
		     match_quantity_tolerance_percent = COALESCE(?, match_quantity_tolerance_percent),
		     bic                    = COALESCE(?, bic),
		     tax_number             = COALESCE(?, tax_number),
		     street                 = COALESCE(?, street),
		     house_number           = COALESCE(?, house_number),
		     postal_code            = COALESCE(?, postal_code),
		     city                   = COALESCE(?, city),
		     country_code           = COALESCE(?, country_code),
		     datev_consultant_number   = COALESCE(?, datev_consultant_number),
		     datev_client_number       = COALESCE(?, datev_client_number),
		     defaultFiscalStampAmount  = COALESCE(?, defaultFiscalStampAmount),
		     documentLayout            = COALESCE(?, documentLayout),
		     fiscalStampEnabled        = COALESCE(?, fiscalStampEnabled),
		     withholdingTaxEnabled     = COALESCE(?, withholdingTaxEnabled),
		     amountInWordsEnabled      = COALESCE(?, amountInWordsEnabled),
		     documentLanguage          = COALESCE(?, documentLanguage),
		     timezone                  = COALESCE(?, timezone),
		     inventoryValuation        = COALESCE(?, inventoryValuation),
		     isTest                    = COALESCE(?, isTest),
		     masterDataSummaries       = COALESCE(?, masterDataSummaries),
		     cashBookPaymentMethods    = COALESCE(?, cashBookPaymentMethods)` +
		accountSet.String() + `
		 WHERE id = ?`

	args := []any{
		updates.Code, updates.Name, updates.Country, updates.Email, updates.Phone,
		updates.Website, updates.RegistrationNumber, updates.Vatin, updates.BankName,
		updates.IBAN, updates.Currency, updates.MinimumFractionDigits, updates.DueDays,
		updates.OverdueCharge, updates.CustomerNotes,
		updates.InvoiceNumberFormat, updates.InvoiceNumberCounter, updates.DateFormat,
		updates.BrandColor,
		updates.MatchPriceTolerancePercent, updates.MatchQuantityTolerancePercent,
		updates.BIC, updates.TaxNumber, updates.Street, updates.HouseNumber,
		updates.PostalCode, updates.City, updates.CountryCode,
		updates.DatevConsultantNumber, updates.DatevClientNumber,
		updates.DefaultFiscalStampAmount, updates.DocumentLayout,
		updates.FiscalStampEnabled, updates.WithholdingTaxEnabled,
		updates.AmountInWordsEnabled, updates.DocumentLanguage, updates.Timezone,
		updates.InventoryValuation, updates.IsTest, updates.MasterDataSummaries,
		updates.CashBookPaymentMethods,
	}
	// accountSet's placeholders sit between the COALESCE block and WHERE,
	// so its args do too.
	args = append(args, accountArgs...)
	args = append(args, organizationID)

	if _, err = d.DB.Exec(query, args...); err != nil {
		return nil, fmt.Errorf("update_organization: %w", err)
	}
	return d.GetOrganization(organizationID)
}

func (d *Database) DeleteOrganization(organizationID string) (bool, error) {
	res, err := d.DB.Exec(`DELETE FROM organizations WHERE id = ?`, organizationID)
	if err != nil {
		return false, fmt.Errorf("delete_organization: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// OrganizationUsageCount reports how many records under each domain would be
// cascade-deleted along with the organization, so the UI can warn about the
// blast radius before the user confirms. Reused by ResetOrganizationData for
// the same reason, minus the organization itself.
type OrganizationUsageCount struct {
	Clients    int64 `db:"clients"    json:"clients"`
	Vendors    int64 `db:"vendors"    json:"vendors"`
	Invoices   int64 `db:"invoices"   json:"invoices"`
	Products   int64 `db:"products"   json:"products"`
	Orders     int64 `db:"orders"     json:"orders"`
	Deliveries int64 `db:"deliveries" json:"deliveries"`
	TaxRates   int64 `db:"taxRates"   json:"taxRates"`

	PurchaseOrders    int64 `db:"purchaseOrders"    json:"purchaseOrders"`
	InboundDeliveries int64 `db:"inboundDeliveries" json:"inboundDeliveries"`
	IncomingInvoices  int64 `db:"incomingInvoices"  json:"incomingInvoices"`
	StockMovements    int64 `db:"stockMovements"    json:"stockMovements"`

	// These were added to the schema after this count was first written and
	// were being omitted, understating the blast radius shown in the
	// delete/reset confirmation. Kept in sync with db/reset.go's
	// transactionalDataTables/masterDataTables — the authoritative
	// org-scoped table list — and guarded by
	// TestOrganizationUsageCountCoversEveryOrganizationScopedTable.
	ProductionOrders     int64 `db:"productionOrders"     json:"productionOrders"`
	Imports              int64 `db:"imports"              json:"imports"`
	CashMovements        int64 `db:"cashMovements"        json:"cashMovements"`
	ProductSerialNumbers int64 `db:"productSerialNumbers" json:"productSerialNumbers"`
	ReconciliationGroups int64 `db:"reconciliationGroups" json:"reconciliationGroups"`
	LoanImportBatches    int64 `db:"loanImportBatches"    json:"loanImportBatches"`

	FiscalYears              int64 `db:"fiscalYears"              json:"fiscalYears"`
	FiscalPeriods            int64 `db:"fiscalPeriods"            json:"fiscalPeriods"`
	PaymentTerms             int64 `db:"paymentTerms"             json:"paymentTerms"`
	UnitsOfMeasure           int64 `db:"unitsOfMeasure"           json:"unitsOfMeasure"`
	ProductFamilies          int64 `db:"productFamilies"          json:"productFamilies"`
	DocumentTemplates        int64 `db:"documentTemplates"        json:"documentTemplates"`
	DocumentTemplateSettings int64 `db:"documentTemplateSettings" json:"documentTemplateSettings"`
	DocumentNumberSettings   int64 `db:"documentNumberSettings"   json:"documentNumberSettings"`
	BillOfMaterials          int64 `db:"billOfMaterials"          json:"billOfMaterials"`
	BillOfMaterialsVersions  int64 `db:"billOfMaterialsVersions"  json:"billOfMaterialsVersions"`

	Accounts       int64 `db:"accounts"      json:"accounts"`
	Journals       int64 `db:"journals"      json:"journals"`
	JournalEntries int64 `db:"journalEntries" json:"journalEntries"`
	Payments       int64 `db:"payments"      json:"payments"`
}

// organizationUsageCountTables is every org-scoped table GetOrganizationUsageCount
// counts, as an {alias, table} pair. The alias is the SELECT column that sqlx
// maps to the matching `db` tag on OrganizationUsageCount. This is exactly
// db/reset.go's transactionalDataTables + masterDataTables (the authoritative
// list, itself tripwire-enforced) — keeping the two aligned is what
// TestOrganizationUsageCountCoversEveryOrganizationScopedTable checks, so the
// delete/reset confirmation can never silently understate the blast radius
// when a new org-scoped table is added.
var organizationUsageCountTables = []struct{ Alias, Table string }{
	{"clients", "clients"},
	{"vendors", "vendors"},
	{"invoices", "invoices"},
	{"products", "products"},
	{"orders", "orders"},
	{"deliveries", "outbound_deliveries"},
	{"taxRates", "taxRates"},
	{"purchaseOrders", "purchase_orders"},
	{"inboundDeliveries", "inbound_deliveries"},
	{"incomingInvoices", "incoming_invoices"},
	{"stockMovements", "stockMovements"},
	{"productionOrders", "production_orders"},
	{"imports", "imports"},
	{"cashMovements", "cash_movements"},
	{"productSerialNumbers", "product_serial_numbers"},
	{"reconciliationGroups", "reconciliation_groups"},
	{"loanImportBatches", "loan_import_batches"},
	{"fiscalYears", "fiscal_years"},
	{"fiscalPeriods", "fiscal_periods"},
	{"paymentTerms", "payment_terms"},
	{"unitsOfMeasure", "units_of_measure"},
	{"productFamilies", "product_families"},
	{"documentTemplates", "document_templates"},
	{"documentTemplateSettings", "document_template_settings"},
	{"documentNumberSettings", "document_number_settings"},
	{"billOfMaterials", "bill_of_materials"},
	{"billOfMaterialsVersions", "bill_of_materials_versions"},
	{"accounts", "accounts"},
	{"journals", "journals"},
	{"journalEntries", "journal_entries"},
	{"payments", "payments"},
}

func (d *Database) GetOrganizationUsageCount(organizationID string) (*OrganizationUsageCount, error) {
	subqueries := make([]string, len(organizationUsageCountTables))
	args := make([]any, len(organizationUsageCountTables))
	for i, t := range organizationUsageCountTables {
		// Table/alias names come from the package-level slice above, never from input.
		subqueries[i] = fmt.Sprintf(
			"(SELECT COUNT(*) FROM %s WHERE organizationId = ?) AS %s", t.Table, t.Alias,
		)
		args[i] = organizationID
	}

	var counts OrganizationUsageCount
	if err := d.DB.Get(&counts, "SELECT "+strings.Join(subqueries, ", "), args...); err != nil {
		return nil, fmt.Errorf("get_organization_usage_count: %w", err)
	}
	return &counts, nil
}
