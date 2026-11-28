package db

import "testing"

// costOrNil prints a unit cost readably in a failure message (nil stays nil,
// never a pointer address).
func costOrNil(cost *int64) any {
	if cost == nil {
		return nil
	}
	return *cost
}

// updateProductFrom builds the full-replace request UpdateProduct expects
// from a stored product, overriding only unitCost — what the drawer, the
// archive atom and the Excel import actually send.
func updateProductFrom(p *Product, unitCost *int64) UpdateProductRequest {
	return UpdateProductRequest{
		Name: p.Name, Description: p.Description, SKU: p.SKU, Price: p.Price,
		UnitCost: unitCost, Unit: p.Unit, UnitOfMeasureID: p.UnitOfMeasureID,
		Type: p.Type, Category: p.Category, TaxRateID: p.TaxRateID,
		StockEnabled: p.StockEnabled, Serialized: p.Serialized,
		RevenueAccountID: p.RevenueAccountID, ExpenseAccountID: p.ExpenseAccountID,
		FamilyID: p.FamilyID,
	}
}

// TestUpdateProductKeepsReplayedAverageCost is F211's guard: a save must not
// write the request's unitCost over the average replayed from the movements,
// because resolveMovementCost values the next stock-out at the stored column.
// The COGS assertion is what proves it: a manual outflow posts
// Dr Inventory Adjustment / Cr Inventory for quantity × the average, not for
// the typed 1 cent.
func TestUpdateProductKeepsReplayedAverageCost(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	product := seedCostProduct(t, d, "org-cost-save-guard")

	for _, in := range []struct {
		qty  float64
		cost int64
	}{{10, 100}, {10, 200}} {
		if _, err := d.CreateStockMovement(CreateStockMovementRequest{
			OrganizationID: product.OrganizationID, ProductID: product.ID,
			Type: "in", Quantity: in.qty, UnitCost: ptr(in.cost),
		}); err != nil {
			t.Fatalf("CreateStockMovement in: %v", err)
		}
	}

	current, err := d.GetProduct(product.ID)
	if err != nil {
		t.Fatalf("GetProduct: %v", err)
	}
	if !current.CostFromMovements {
		t.Fatal("GetProduct: costFromMovements = false, want true after a costed inflow")
	}

	// The drawer's save with a typed 1 cent (the audit's reproduction).
	if _, err := d.UpdateProduct(product.ID, updateProductFrom(current, ptr(int64(1)))); err != nil {
		t.Fatalf("UpdateProduct: %v", err)
	}
	if got := productUnitCost(t, d, product.ID); got == nil || *got != 150 {
		t.Fatalf("unitCost after the save = %v, want the replayed average 150", costOrNil(got))
	}

	// The next stock-out must be valued at that average, not the typed cent.
	movement, err := d.CreateStockMovement(CreateStockMovementRequest{
		OrganizationID: product.OrganizationID, ProductID: product.ID,
		Type: "out", Quantity: -4,
	})
	if err != nil {
		t.Fatalf("CreateStockMovement out: %v", err)
	}
	entry, err := d.postedEntryForSourceDocument(string(SourceDocStockMovement), movement.Movements[0].ID)
	if err != nil || entry == nil {
		t.Fatalf("expected a posted adjustment entry, err=%v entry=%v", err, entry)
	}
	lines, err := d.GetJournalEntryLines(entry.ID)
	if err != nil {
		t.Fatalf("GetJournalEntryLines: %v", err)
	}
	org, err := d.GetOrganization(product.OrganizationID)
	if err != nil {
		t.Fatalf("GetOrganization: %v", err)
	}
	debit, credit := sumLines(lines, *org.DefaultInventoryAccountID)
	if debit != 0 || credit != 600 {
		t.Fatalf("inventory line = debit %d credit %d, want debit 0 credit 600 (4 × 150)", debit, credit)
	}
	adjustDebit, adjustCredit := sumLines(lines, *org.DefaultInventoryAdjustmentAccountID)
	if adjustDebit != 600 || adjustCredit != 0 {
		t.Fatalf("adjustment line = debit %d credit %d, want debit 600 credit 0", adjustDebit, adjustCredit)
	}

	// The list read carries the same flag.
	products, _, err := d.GetProducts(product.OrganizationID, ProductListOptions{})
	if err != nil {
		t.Fatalf("GetProducts: %v", err)
	}
	if len(products) != 1 || !products[0].CostFromMovements {
		t.Fatalf("GetProducts: costFromMovements = %+v, want one product with true", products)
	}
}

// A product with no costed inflow keeps accepting the typed cost exactly as
// before — the manual-cost case recomputeAverageCostTx leaves alone.
func TestUpdateProductStoresManualCostWithoutCostedInflows(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	org, err := d.CreateOrganization(CreateOrganizationRequest{ID: "org-cost-manual-save"})
	if err != nil {
		t.Fatalf("CreateOrganization: %v", err)
	}
	product, err := d.CreateProduct(CreateProductRequest{
		OrganizationID: org.ID, Name: "Widget", SKU: ptr("WID-1"), Type: "product",
		StockEnabled: 1, UnitCost: ptr(int64(4242)),
	})
	if err != nil {
		t.Fatalf("CreateProduct: %v", err)
	}
	if product.CostFromMovements {
		t.Fatal("costFromMovements = true for a product with no movement")
	}

	if _, err := d.UpdateProduct(product.ID, updateProductFrom(product, ptr(int64(5555)))); err != nil {
		t.Fatalf("UpdateProduct: %v", err)
	}
	if got := productUnitCost(t, d, product.ID); got == nil || *got != 5555 {
		t.Fatalf("unitCost = %v, want the typed 5555", costOrNil(got))
	}

	products, _, err := d.GetProducts(org.ID, ProductListOptions{})
	if err != nil {
		t.Fatalf("GetProducts: %v", err)
	}
	if len(products) != 1 || products[0].CostFromMovements {
		t.Fatalf("GetProducts: costFromMovements = %+v, want one product with false", products)
	}
}

// The Excel products import goes through the same UpdateProduct, so a
// re-import of a sheet exported a week ago must leave every stocked
// product's average alone (F211).
func TestImportProductsKeepsReplayedAverageCost(t *testing.T) {
	t.Parallel()
	d := newTestDB(t)
	product := seedCostProduct(t, d, "org-cost-mass-import")
	if _, err := d.CreateStockMovement(CreateStockMovementRequest{
		OrganizationID: product.OrganizationID, ProductID: product.ID,
		Type: "in", Quantity: 10, UnitCost: ptr(int64(300)),
	}); err != nil {
		t.Fatalf("CreateStockMovement in: %v", err)
	}

	row := make([]string, len(productsMassDataSpec{}.Headers()))
	row[0] = product.ID
	row[1] = product.Name
	row[3] = *product.SKU
	row[4] = "product"
	row[6] = "10.00" // Price
	row[7] = "1.00"  // Unit Cost, the stale exported value
	row[11] = "Yes"  // Stock Enabled
	xlsxBytes := buildTestXLSX(t, productsMassDataSpec{}.Headers(), [][]string{row})

	result, err := d.ImportProductsXLSX(product.OrganizationID, xlsxBytes)
	if err != nil {
		t.Fatalf("ImportProductsXLSX: %v", err)
	}
	if result.Failed != 0 || result.Updated != 1 {
		t.Fatalf("import result = %+v, want one updated row and no failures", result)
	}
	if got := productUnitCost(t, d, product.ID); got == nil || *got != 300 {
		t.Fatalf("unitCost after the import = %v, want the replayed average 300", costOrNil(got))
	}
}
