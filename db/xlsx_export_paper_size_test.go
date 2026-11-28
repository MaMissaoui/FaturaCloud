package db

import (
	"bytes"
	"testing"

	"github.com/xuri/excelize/v2"
)

// a4PaperSize is Excel's paper-size code for A4.
const a4PaperSize = 9

// letterPaperSize is Excel's paper-size code for US Letter.
const letterPaperSize = 1

// filledPaperSize returns the paper size code of the filled workbook's content
// sheet.
func filledPaperSize(t *testing.T, filled []byte) int {
	t.Helper()
	f, err := excelize.OpenReader(bytes.NewReader(filled))
	if err != nil {
		t.Fatalf("open filled: %v", err)
	}
	defer f.Close()
	layout, err := f.GetPageLayout(f.GetSheetName(0))
	if err != nil {
		t.Fatalf("GetPageLayout: %v", err)
	}
	if layout.Size == nil {
		t.Fatalf("paper size is nil, want a code")
	}
	return *layout.Size
}

// TestEmbeddedTemplatesAreA4 locks in F208 on the shipped bytes: no embedded
// template may rely on LibreOffice's locale default (US Letter in the
// locale-less runtime image). Both the committed file and its filled output
// (fillTemplate must never lose the template's own size) carry A4.
func TestEmbeddedTemplatesAreA4(t *testing.T) {
	t.Parallel()
	templates := map[string]map[string][]byte{
		"default": embeddedDefaultTemplates,
		"tunisia": embeddedTunisiaTemplates,
	}
	for layout, byType := range templates {
		for docType, tmpl := range byType {
			t.Run(layout+"/"+docType, func(t *testing.T) {
				t.Parallel()
				f, err := excelize.OpenReader(bytes.NewReader(tmpl))
				if err != nil {
					t.Fatalf("open embedded template: %v", err)
				}
				layout, err := f.GetPageLayout(f.GetSheetName(0))
				f.Close()
				if err != nil {
					t.Fatalf("GetPageLayout: %v", err)
				}
				if layout.Size == nil || *layout.Size != a4PaperSize {
					t.Errorf("embedded template paper size = %v, want %d (A4)", layout.Size, a4PaperSize)
				}

				filled, _, err := fillTemplate(tmpl, map[string]string{}, nil, nil, "")
				if err != nil {
					t.Fatalf("fillTemplate: %v", err)
				}
				if got := filledPaperSize(t, filled); got != a4PaperSize {
					t.Errorf("filled template paper size = %d, want %d (A4)", got, a4PaperSize)
				}
			})
		}
	}
}

// TestFillTemplateDefaultsAnOverrideWithoutPaperSizeToA4 covers an
// organization's uploaded override that carries no pageSetup paper size: the
// fill engine must add A4, because LibreOffice would otherwise print it on
// Letter.
func TestFillTemplateDefaultsAnOverrideWithoutPaperSizeToA4(t *testing.T) {
	t.Parallel()
	out, _, err := FillInvoiceTemplate(buildFixtureTemplate(t), testInvoice(), nil, testOrg(), testClient(), nil, nil, "")
	if err != nil {
		t.Fatalf("FillInvoiceTemplate: %v", err)
	}
	if got := filledPaperSize(t, out); got != a4PaperSize {
		t.Errorf("paper size = %d, want %d (A4)", got, a4PaperSize)
	}
}

// TestFillTemplateKeepsAnOverridePaperSize is the other half: an uploaded
// override that chooses a paper size keeps it, Letter included.
func TestFillTemplateKeepsAnOverridePaperSize(t *testing.T) {
	t.Parallel()
	f := excelize.NewFile()
	sheet := f.GetSheetName(0)
	_ = f.SetCellStr(sheet, "A1", "Invoice {{invoice.number}}")
	_ = f.SetCellStr(sheet, "A3", "{{#lineItems}}")
	_ = f.SetCellStr(sheet, "B3", "{{lineItems.description}}")
	size := letterPaperSize
	if err := f.SetPageLayout(sheet, &excelize.PageLayoutOptions{Size: &size}); err != nil {
		t.Fatalf("SetPageLayout: %v", err)
	}
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		t.Fatalf("write override template: %v", err)
	}
	f.Close()

	out, _, err := FillInvoiceTemplate(buf.Bytes(), testInvoice(), nil, testOrg(), testClient(), nil, nil, "")
	if err != nil {
		t.Fatalf("FillInvoiceTemplate: %v", err)
	}
	if got := filledPaperSize(t, out); got != letterPaperSize {
		t.Errorf("paper size = %d, want the override's %d (Letter)", got, letterPaperSize)
	}
}
