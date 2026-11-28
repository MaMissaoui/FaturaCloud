package main

import (
	"log"
	"strconv"

	"github.com/xuri/excelize/v2"
)

// buildIncomingInvoiceDefaultTemplate generates
// db/templates/incoming_invoice_default.xlsx, following invoice.go's layout
// conventions. Unlike purchase orders/orders, an incoming invoice DOES have
// server-validated stored totals (db.FillIncomingInvoiceTemplate reads
// subTotal/taxTotal/total straight off the row — see
// db/xlsx_export_incoming_invoice.go), so this mirrors invoice.go's totals
// block rather than purchase_order.go's computed one. The "buyer" here is
// FaturaCloud's own organization (this is a bill it received, not one it
// issued) and the "seller" block is the vendor — the header layout is
// swapped relative to invoice.go for exactly that reason.
func buildIncomingInvoiceDefaultTemplate() {
	f := excelize.NewFile()
	sheet := "Incoming Invoice"
	f.SetSheetName(f.GetSheetName(0), sheet)
	styles := newTemplateStyles(f)
	darkHeader := newDarkHeaderStyle(f)

	set := func(cell, value string) { _ = f.SetCellStr(sheet, cell, value) }

	// Vendor block (top-left) — who billed this.
	set("A1", "{{vendor.name}}")
	f.SetCellStyle(sheet, "A1", "A1", styles.bold)
	set("A2", "{{vendor.street}} {{vendor.houseNumber}}")
	set("A3", "{{vendor.postalCode}} {{vendor.city}}")
	set("A4", "{{vendor.taxIdLine}}")
	set("A5", "{{vendor.contactLine}}")

	// Document title + metadata (top-right).
	set("E1", "INCOMING INVOICE")
	f.SetCellStyle(sheet, "E1", "E1", styles.title)
	set("E2", "Vendor invoice number: {{incomingInvoice.number}}")
	set("E3", "Date: {{incomingInvoice.date}}")
	set("E4", "Due date: {{incomingInvoice.dueDate}}")
	set("E5", "Reference: {{incomingInvoice.reference}}")
	set("E6", "Purchase order: {{incomingInvoice.purchaseOrder}}")

	// Buyer block — FaturaCloud's own organization, receiving the bill.
	set("A7", "Billed To")
	f.SetCellStyle(sheet, "A7", "A7", styles.bold)
	set("A8", "{{organization.name}}")
	set("A9", "{{organization.street}} {{organization.houseNumber}}")
	set("A10", "{{organization.postalCode}} {{organization.city}}")
	set("A11", "{{organization.taxIdLine}}")

	// Line item table header. Description spans A:B (merged), same reasoning
	// as invoice.go; the marker lives in column G, off to the right of the
	// visible 5-column table (db.findMarkerRow scans every cell, not just
	// column A).
	headerRow := 13
	if err := f.MergeCell(sheet, "A"+strconv.Itoa(headerRow), "B"+strconv.Itoa(headerRow)); err != nil {
		log.Fatal(err)
	}
	cols := []string{"A", "C", "D", "E", "F"}
	labels := []string{"Description", "Quantity", "Unit Price", "Tax Rate", "Line Total"}
	for i, col := range cols {
		cell := col + strconv.Itoa(headerRow)
		set(cell, labels[i])
		f.SetCellStyle(sheet, cell, cell, darkHeader)
	}
	f.SetCellStyle(sheet, "B"+strconv.Itoa(headerRow), "B"+strconv.Itoa(headerRow), darkHeader)

	// Repeat row: A:B merged carries the description, C-F the rest of the
	// per-item placeholders, G the marker.
	repeatRow := headerRow + 1
	if err := f.MergeCell(sheet, "A"+strconv.Itoa(repeatRow), "B"+strconv.Itoa(repeatRow)); err != nil {
		log.Fatal(err)
	}
	set("A"+strconv.Itoa(repeatRow), "{{lineItems.description}}")
	set("C"+strconv.Itoa(repeatRow), "{{lineItems.quantity}}")
	set("D"+strconv.Itoa(repeatRow), "{{lineItems.unitPrice}}")
	set("E"+strconv.Itoa(repeatRow), "{{lineItems.taxRate}}")
	set("F"+strconv.Itoa(repeatRow), "{{lineItems.lineTotal}}")
	set("G"+strconv.Itoa(repeatRow), "{{#lineItems}}")
	// Quantity/Unit Price/Tax Rate/Line Total are numeric — right-align on
	// the repeat row so DuplicateRowTo carries it to every expanded row.
	for _, col := range []string{"C", "D", "E", "F"} {
		cell := col + strconv.Itoa(repeatRow)
		f.SetCellStyle(sheet, cell, cell, styles.right)
	}

	// Totals block, a few rows below the repeat row — located by the fill
	// engine via placeholder scan after row expansion, never a cached index.
	// These ARE the incoming invoice's own stored/validated totals, unlike
	// purchase_order.go's computed ones.
	totalsRow := repeatRow + 3
	set("E"+strconv.Itoa(totalsRow), "Subtotal")
	f.SetCellStyle(sheet, "E"+strconv.Itoa(totalsRow), "E"+strconv.Itoa(totalsRow), styles.bold)
	set("F"+strconv.Itoa(totalsRow), "{{incomingInvoice.subTotal}}")
	f.SetCellStyle(sheet, "F"+strconv.Itoa(totalsRow), "F"+strconv.Itoa(totalsRow), styles.right)
	set("E"+strconv.Itoa(totalsRow+1), "Tax")
	f.SetCellStyle(sheet, "E"+strconv.Itoa(totalsRow+1), "E"+strconv.Itoa(totalsRow+1), styles.bold)
	set("F"+strconv.Itoa(totalsRow+1), "{{incomingInvoice.taxTotal}}")
	f.SetCellStyle(sheet, "F"+strconv.Itoa(totalsRow+1), "F"+strconv.Itoa(totalsRow+1), styles.right)
	set("E"+strconv.Itoa(totalsRow+2), "Total")
	f.SetCellStyle(sheet, "E"+strconv.Itoa(totalsRow+2), "E"+strconv.Itoa(totalsRow+2), styles.bold)
	set("F"+strconv.Itoa(totalsRow+2), "{{incomingInvoice.total}}")
	f.SetCellStyle(sheet, "F"+strconv.Itoa(totalsRow+2), "F"+strconv.Itoa(totalsRow+2), styles.right)

	footerRow := totalsRow + 5
	set("A"+strconv.Itoa(footerRow), "Notes: {{incomingInvoice.notes}}")

	f.SetColWidth(sheet, "A", "A", 28)
	f.SetColWidth(sheet, "B", "B", 28)
	f.SetColWidth(sheet, "C", "E", 14)
	f.SetColWidth(sheet, "F", "F", 16)

	applyFitToPageWidth(f, sheet)
	applyRepeatingHeaderRows(f, sheet, headerRow)
	applyPageFooter(f, sheet)
	addDefaultLayoutFieldsSheet(f, incomingInvoiceFieldRefs, map[string]fieldRef{
		"{{organization.vatin}}": {"Header", "{{organization.taxIdLine}}", "Buyer tax id with the country's own label (Matricule fiscal / USt-IdNr. / N° TVA intracommunautaire / VAT ID), blank if unset"},
		"{{organization.phone}}": {"Header", "{{organization.contactLine}}", "Buyer email and phone joined with \" | \", each blank one dropped"},
		"{{vendor.vatin}}":       {"Header", "{{vendor.taxIdLine}}", "Vendor tax id with the organization's country label (same term as organization.taxIdLine), blank if unset"},
		"{{vendor.phone}}":       {"Header", "{{vendor.contactLine}}", "Vendor email and phone joined with \" | \", each blank one dropped"},
	})
	finalizeWorkbook(f, sheet, "db/templates/gen/incoming_invoice_default.xlsx")
}
