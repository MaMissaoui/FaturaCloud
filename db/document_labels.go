package db

import "strings"

// The default document layout combines a few related fields into one printed
// line, so an empty field never leaves its label or separator behind ("|" on
// its own, "IBAN:  | Bank:", a bare "Matricule fiscal: " — F209). These
// helpers are pure, with no database access, because every document type's
// scalar placeholder map builds the same lines.

// documentCountryOf resolves the country whose document conventions the
// organization follows, as an ISO 3166-1 alpha-2 code ("TN", "DE", "FR"), or
// "" when it isn't one of the three known here.
//
// organizations.country_code is tried first; when it is blank or not one of
// the known codes, the free-text country decides. That column holds either a
// name ("Tunisia", what the New Organization form stores) or a code ("TN", in
// some imported data). Both are matched trimmed and case-insensitively.
func documentCountryOf(org Organization) string {
	if code := documentCountryCode(org.CountryCode); code != "" {
		return code
	}
	return documentCountryCode(org.Country)
}

// documentCountryCode maps one country value — a code or a name — to the
// code the document helpers key on, or "" for anything else.
func documentCountryCode(raw *string) string {
	switch normalizeCountryCode(derefString(raw)) {
	case "TN", "TUNISIA", "TUNISIE":
		return "TN"
	case "DE", "GERMANY", "DEUTSCHLAND":
		return "DE"
	case "FR", "FRANCE":
		return "FR"
	}
	return ""
}

// taxIDLabel is the tax-id term the organization's country uses on its
// documents. The label is a legal term, so it follows the issuing
// organization, and a counterparty's tax id on the same document uses the same
// term.
func taxIDLabel(org Organization) string {
	switch documentCountryOf(org) {
	case "TN":
		return "Matricule fiscal"
	case "DE":
		return "USt-IdNr."
	case "FR":
		return "N° TVA intracommunautaire"
	}
	return "VAT ID"
}

// labelledLine renders "Label: value", or "" when the value is blank: a label
// never prints with nothing after it.
func labelledLine(label, value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	return label + ": " + value
}

// joinNonEmpty joins the non-blank parts with sep, trimming each: an empty
// email or phone leaves no stray " | " behind.
func joinNonEmpty(sep string, parts ...string) string {
	kept := make([]string, 0, len(parts))
	for _, part := range parts {
		if part = strings.TrimSpace(part); part != "" {
			kept = append(kept, part)
		}
	}
	return strings.Join(kept, sep)
}

// counterpartyTaxIDLine is a client's or vendor's tax id, labelled with the
// issuing organization's own term (see taxIDLabel).
func counterpartyTaxIDLine(org Organization, vatin *string) string {
	return labelledLine(taxIDLabel(org), derefString(vatin))
}

// fiscalStampLine is the invoice's stamp-duty line: blank unless the stamp is
// enabled or the invoice really carries one (fiscalStampEnabled is a frontend
// gate only, so an invoice can have a zero amount), and labelled with the
// Tunisian term only for a Tunisian organization.
func fiscalStampLine(org Organization, invoice Invoice, formattedAmount string) string {
	enabled := org.FiscalStampEnabled != nil && *org.FiscalStampEnabled != 0
	if !enabled && invoice.FiscalStampAmount == 0 {
		return ""
	}
	label := "Fiscal stamp"
	if documentCountryOf(org) == "TN" {
		label = "Timbre fiscal"
	}
	return labelledLine(label, formattedAmount)
}

// organizationLinePlaceholders are the combined organization lines in every
// export's scalar map, built here once so the six document exports don't
// repeat the logic. The single-field placeholders (organization.email,
// organization.iban, …) stay filled exactly as before for uploaded templates.
func organizationLinePlaceholders(org Organization) map[string]string {
	return map[string]string{
		"organization.taxIdLine":   labelledLine(taxIDLabel(org), derefString(org.Vatin)),
		"organization.contactLine": joinNonEmpty(" | ", derefString(org.Email), derefString(org.Phone)),
		"organization.bankLine": joinNonEmpty(" | ",
			labelledLine("IBAN", derefString(org.IBAN)),
			labelledLine("Bank", derefString(org.BankName)),
		),
	}
}

// addOrganizationLinePlaceholders merges organizationLinePlaceholders into an
// export's scalar map and returns it.
func addOrganizationLinePlaceholders(scalars map[string]string, org Organization) map[string]string {
	for key, value := range organizationLinePlaceholders(org) {
		scalars[key] = value
	}
	return scalars
}
