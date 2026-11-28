// Domain models in the API (storage) shape — monetary values in integer cents,
// dates as Unix-millisecond numbers, nullable columns as `| null` (Go pointers
// marshaled to JSON). These mirror the structs in the Go `db` package. The
// atoms convert some fields for display (cents→units, ms→Dayjs), but the types
// stay numeric so a converted list value still satisfies the same interface.

export type { Client } from "./client";
export type { Vendor } from "./vendor";
export type { PurchaseOrderStatus } from "./purchase-order";
export type { InboundDeliveryStatus } from "./inbound-delivery";
export type { IncomingInvoiceState, MatchLine, MatchStatus } from "./incoming-invoice";
export type { Invoice, InvoiceLineItem, InvoiceState } from "./invoice";
import type { CashBookPaymentMethods } from "./cash-book-payment-methods";
export type { CashBookPaymentMethods } from "./cash-book-payment-methods";

export interface Product {
  id: string;
  organizationId: string;
  name: string;
  description: string | null;
  sku: string | null;
  price: number;
  unitCost: number | null;
  // Legacy free-text label — server-derived from unitOfMeasureId whenever
  // one is selected (see db/product.go's resolveProductUnit), so this
  // stays correct for every existing display site with no changes of its
  // own. Still directly settable when unitOfMeasureId is null.
  unit: string | null;
  // The structured Base Unit of Measure (see UnitOfMeasure) — null means
  // this product still only has the legacy free-text unit, if anything.
  unitOfMeasureId: string | null;
  familyId: string | null;
  type: "product" | "service";
  // Distinguishes a purchasable component/intermediate from a sellable
  // finished good — orthogonal to type (the server clears it whenever type
  // isn't "product"). null means "unclassified" — product pickers treat
  // that as eligible on both the purchasing and sales side.
  category: "finished" | "component" | null;
  taxRateId: string | null;
  stockEnabled: number;
  stockQuantity: number;
  // Individually-tracked units (see SerialNumber) rather than a fungible
  // quantity. Only meaningful when stockEnabled is set; the server blocks
  // toggling this while stockQuantity is non-zero, in either direction.
  serialized: number;
  createdAt: string | null;
  // Retired: a product with history can't be deleted, only archived (audit
  // F167). Pickers leave it out (ProductSelectCell) or offer it disabled;
  // saved documents and stock reports keep it.
  isArchived?: boolean;
  // Computed on read (never stored): true once the product has a costed
  // inflow, so unitCost is the weighted average replayed from the stock
  // movements and the server ignores any unitCost sent with a save (audit
  // F211). The drawer shows its Cost price read-only then.
  costFromMovements?: boolean;
}

export interface BillOfMaterialsLine {
  id: string;
  organizationId: string;
  finishedProductId: string;
  componentProductId: string;
  quantityPerUnit: number;
  createdAt: string | null;
  // Joined for display — resolved from componentProductId server-side.
  componentName: string;
  componentSku: string | null;
  componentUnit: string | null;
}

// The batch counterpart to BillOfMaterialsLine — one entry per finished
// product that has a BOM defined at all (see db/product_bom.go's
// GetBillOfMaterialsSummaries), not one per finished product in the org.
export interface BOMSummary {
  finishedProductId: string;
  componentCount: number;
}

// One historical snapshot header of a finished product's recipe — the list
// shape for browsing version history (see db/product_bom.go's BOMVersion).
export interface BOMVersion {
  id: string;
  finishedProductId: string;
  versionNumber: number;
  // The batch size this version's quantities were entered against — reused
  // to reload the editor's batch-size helper at the same scale it was last
  // saved at, rather than always resetting to 1.
  batchSize: number;
  componentCount: number;
  createdAt: string | null;
}

// One denormalized component/quantity line of a historical version.
// componentName/Sku/Unit are captured at snapshot time, not live-joined, so
// a version still reads correctly after the component product is renamed or
// deleted — componentProductId is null in exactly that deleted case.
export interface BOMVersionLine {
  id: string;
  versionId: string;
  componentProductId: string | null;
  componentName: string;
  componentSku: string | null;
  componentUnit: string | null;
  quantityPerUnit: number;
}

export interface BOMVersionDetail extends BOMVersion {
  lines: BOMVersionLine[];
}

// Consumes a finished product's BOM (snapshotted into componentLines at
// creation) and produces finished units — see db/production_order.go.
export interface ProductionOrder {
  id: string;
  organizationId: string;
  orderNumber: string;
  status: string;
  // Nullable — see BillOfMaterialsLine's identical convention: deleting a
  // product never fails elsewhere in this app, so this order stays readable
  // (via finishedProductName) even after its product is gone.
  finishedProductId: string | null;
  finishedProductName: string;
  quantity: number;
  date: number;
  importId: string | null;
  notes: string | null;
  createdAt: number;
  // Joined — the finished product's current serialized flag (0/1/null), and
  // the linked import's number for display.
  serialized: number | null;
  importNumber: string | null;
}

// One snapshotted BOM line — the recipe as it stood when the order was
// created, not a live reference to the product's current BOM.
export interface ProductionOrderComponentLine {
  id: string;
  productionOrderId: string;
  componentProductId: string | null;
  componentName: string;
  quantityPerUnit: number;
  totalQuantity: number;
  createdAt: string | null;
  componentSku: string | null;
  componentUnit: string | null;
}

export interface SerialNumber {
  id: string;
  organizationId: string;
  productId: string;
  serialNumber: string;
  createdAt: string | null;
  // 0/1, computed server-side from the sign of the unit's most recent
  // linked stock movement — not a value you set directly.
  inStock: number;
}

export interface TaxRate {
  id: string;
  organizationId: string;
  name: string;
  description: string | null;
  percentage: number;
  isDefault: number | null;
  createdAt?: string | null;
  // BT-118 VAT category code (UNTDID 5305: S/Z/E/AE/...), defaults to "S".
  // BT-120 exemption reason, required by EN 16931 when the category needs one.
  category_code: string;
  exemption_reason: string | null;
  // Accounting (general ledger): same rate row serves both sales (a
  // liability) and purchase (a reclaimable asset) line items, so two
  // separate FKs rather than one.
  outputTaxAccountId: string | null;
  inputTaxAccountId: string | null;
  // DATEV's own tax key (BU-Schlüssel), independent of `percentage`.
  datev_bu_key: string | null;
}

// A maintained, per-organization list of selectable labels (e.g. "Net 30")
// for the invoice form's Payment terms field. No FK from invoices —
// invoices.paymentTerms stays a plain string, so deleting a term here never
// touches an invoice that already stored its name.
export interface PaymentTerm {
  id: string;
  organizationId: string;
  name: string;
  isDefault: number | null;
  createdAt: string;
}

export interface UnitOfMeasure {
  id: string;
  organizationId: string;
  name: string;
  isDefault: number | null;
  createdAt: string;
}

export interface ProductFamily {
  id: string;
  organizationId: string;
  name: string;
  createdAt: string;
}

export interface Organization {
  id: string;
  code: string | null;
  name: string | null;
  country: string | null;
  email: string | null;
  phone: string | null;
  website: string | null;
  registration_number: string | null;
  vatin: string | null;
  bank_name: string | null;
  iban: string | null;
  currency: string | null;
  minimum_fraction_digits: number | null;
  due_days: number | null;
  overdueCharge: number | null;
  customerNotes: string | null;
  createdAt: string | null;
  // Not part of the server JSON — the logo BLOB is excluded from Organization
  // responses (json:"-" in Go; fetch it via GET /organizations/{id}/logo
  // instead). organizationAtom populates this with a data URI fetched from
  // that endpoint so PDF templates and the settings page can keep reading
  // organization.logo as a ready-to-use image source.
  logo: string | null;
  // Whether the organization has a logo at all (computed server-side, never
  // written): only then is GET /organizations/{id}/logo worth requesting —
  // without it, it answers 404.
  hasLogo?: boolean;
  invoiceNumberFormat: string | null;
  invoiceNumberCounter: number | null;
  date_format: string | null;
  // Theme support Phase 1: an accent color chosen from the curated swatch
  // set in src/components/organizations/brand-color-picker.tsx (which must
  // stay in sync with brandColorPalette in db/organization.go, the
  // server-side source of truth). Null or "" both mean "use antd's default
  // blue" — see app.tsx's ConfigProvider wiring.
  brandColor: string | null;
  // 3-way matching tolerance policy (percent) for incoming vendor invoices.
  match_price_tolerance_percent: number | null;
  match_quantity_tolerance_percent: number | null;
  // EN 16931 (XRechnung/ZUGFeRD) seller fields. Also the single source of
  // truth for address display everywhere (forms, PDFs) — there is no
  // separate free-text address field. `country` above stays a free-text
  // display name, distinct from the ISO `country_code` below.
  bic: string | null;
  tax_number: string | null;
  street: string | null;
  house_number: string | null;
  postal_code: string | null;
  city: string | null;
  country_code: string | null;
  // Accounting (general ledger) defaults — nullable so an org can use
  // manual journal entries before wiring auto-posting; seeded automatically
  // at org creation against the default chart of accounts.
  defaultArAccountId: string | null;
  defaultApAccountId: string | null;
  defaultRevenueAccountId: string | null;
  defaultExpenseAccountId: string | null;
  defaultCashAccountId: string | null;
  fxGainAccountId: string | null;
  fxLossAccountId: string | null;
  retainedEarningsAccountId: string | null;
  // Inventory/COGS GL integration (Phase 7) — same nullable-until-wired
  // convention as the accounts above.
  defaultInventoryAccountId: string | null;
  defaultGRNIAccountId: string | null;
  defaultCOGSAccountId: string | null;
  defaultInventoryAdjustmentAccountId: string | null;
  // F114 (China imports landed cost) — credited for the freight/customs
  // allocated to a receipt whose PO belongs to an import; separate from
  // defaultGRNIAccountId, which stays valued at vendor goods price only.
  defaultImportCostsPayableAccountId: string | null;
  // DATEV export. datevClearingAccountId is the synthetic Gegenkonto for a
  // manual entry with more than one line on both sides (no natural anchor).
  datevClearingAccountId: string | null;
  datev_consultant_number: string | null;
  datev_client_number: string | null;
  // Invoice feature toggles (fiscal stamp / withholding tax, first added for
  // Tunisia invoice support) and the document layout — three independent
  // settings. fiscalStampEnabled/withholdingTaxEnabled gate whether the
  // invoice form shows those fields at all (any organization, any layout);
  // defaultFiscalStampAmount prefills a new invoice's fiscalStampAmount
  // (cents); defaultStampDutyAccountId is the liability account the stamp
  // posts to (see db/gl_posting.go's resolveStampDutyAccount).
  // documentLayout selects which embedded template set every document
  // type's export uses ("tunisia", or null/""/"default" for the generic
  // layout) — see src/types/document-layout.ts.
  fiscalStampEnabled: number | null;
  withholdingTaxEnabled: number | null;
  // amountInWordsEnabled gates the printed "amount in words" line
  // (e.g. "Arrêtée la présente facture à la somme de ..." in French, the
  // language set by documentLanguage) on exported documents. A Formatting-section toggle; independent of the others.
  amountInWordsEnabled: number | null;
  defaultFiscalStampAmount: number | null;
  defaultStampDutyAccountId: string | null;
  documentLayout: string | null;
  // documentLanguage is the language the amount-in-words line is printed in
  // ("en" | "de" | "fr"; null/"" = automatic by layout) — see
  // src/types/document-layout.ts.
  documentLanguage: string | null;
  // timezone is the IANA zone the server reads every stored date's calendar
  // day in (migration 0092); null/"" means UTC days. See src/utils/timezones.ts.
  timezone: string | null;
  // inventoryValuation is "perpetual" (null/"" — the default: GRNI, COGS and
  // adjustment entries post, a stock-out needs a cost) or "quantity_only"
  // (stock tracked by quantity alone, no unit cost ever required) —
  // migration 0093, db/inventory_valuation.go. Changeable only before any
  // stock is recorded.
  inventoryValuation: string | null;
  // isTest marks a test/demo organization (migration 0099) — a visible
  // marker only (src/components/organizations/test-org-tag.tsx); nothing
  // else depends on it. cmd/seed-demo sets it on what it creates.
  isTest?: boolean;
  // masterDataSummaries enables the per-client financial summary on the
  // Clients screen (migration 0100). When false the summary endpoints 409.
  masterDataSummaries?: boolean;
  // cashBookPaymentMethods is "cash_only" (migration 0111, the default) or
  // "cash_and_bank": whether the Cash Book accepts card/transfer payments,
  // which post to defaultCashAccountId (the bank), not the register.
  cashBookPaymentMethods?: CashBookPaymentMethods;
  // The Cash Book screen's register balance/daily-movements report/cash
  // withdrawal feature — deliberately separate from defaultCashAccountId,
  // which every chart-of-accounts template wires to the Bank account, never
  // the literal Cash/Kasse/Caisse till account.
  defaultCashRegisterAccountId: string | null;
}

export interface Order {
  id: string;
  organizationId: string;
  clientId: string | null;
  orderNumber: string;
  status: string;
  orderDate: number;
  deliveryDate: number | null;
  currency: string | null;
  // 1 unit of `currency` = exchangeRate units of the organization's own
  // currency, frozen at save time. Nil when currency equals the org's.
  exchangeRate: number | null;
  exchangeRateDate: number | null;
  shippingAddress: string | null;
  trackingNumber: string | null;
  notes: string | null;
  clientName: string | null;
  createdAt: string;
}

export interface OrderLineItem {
  id: string;
  orderId: string;
  productId: string | null;
  description: string;
  quantity: number;
  unitPrice: number;
  position: number;
}

export interface Delivery {
  id: string;
  organizationId: string;
  orderId: string | null;
  deliveryNumber: string;
  deliveryDate: number;
  shippingAddress: string | null;
  trackingNumber: string | null;
  notes: string | null;
  status: string;
  createdAt: number;
  orderNumber: string | null;
  // clientId is the *effective* client — the linked order's client when
  // orderId is set, else ownClientId below. ownClientId is only ever
  // settable (and only ever meaningful) when there's no order — see the
  // client picker in deliveries/details.tsx.
  clientId: string | null;
  clientName: string | null;
  ownClientId: string | null;
}

export interface DeliveryLineItem {
  id: string;
  deliveryId: string;
  orderLineItemId: string | null;
  productId: string | null;
  description: string;
  quantity: number;
  unit: string | null;
  position: number;
  stockEnabled: number | null;
  availableStock: number | null;
  serialized: number | null;
}

export interface StockMovement {
  id: string;
  organizationId: string;
  productId: string;
  type: string;
  quantity: number;
  unitCost: number | null;
  note: string | null;
  reference: string | null;
  // Set only for a serialized product, where this row represents exactly
  // one physical unit (quantity is always ±1).
  serialNumberId: string | null;
  sourceDocumentId: string | null;
  createdAt: string | null;
  productName?: string | null;
  // Joined display value of serialNumberId, for the Inventory ledger.
  serialNumberValue?: string | null;
}

export interface PurchaseOrder {
  id: string;
  organizationId: string;
  vendorId: string | null;
  orderNumber: string;
  status: string;
  orderDate: number;
  expectedDate: number | null;
  currency: string | null;
  // 1 unit of `currency` = exchangeRate units of the organization's own
  // currency, frozen at save time. Nil when currency equals the org's.
  exchangeRate: number | null;
  exchangeRateDate: number | null;
  deliveryAddress: string | null;
  notes: string | null;
  // The shipment this order's goods travel in, if any — drives landed cost
  // (freight/customs) allocation at receiving time.
  importId: string | null;
  vendorName: string | null;
  importNumber: string | null;
  createdAt: number;
}

export interface Import {
  id: string;
  organizationId: string;
  importNumber: string;
  date: number;
  // Prefill default for purchase orders linked to this import — never
  // converted or posted itself. Each linked PO still stores/freezes its own
  // currency/exchangeRate (see PurchaseOrder above).
  currency: string | null;
  exchangeRate: number | null;
  exchangeRateDate: number | null;
  // Both cents, in the organization's own functional currency.
  freightCost: number;
  customsCost: number;
  notes: string | null;
  createdAt: number;
  // The serial-number range this import reserves for whatever gets
  // produced from its components — all null unless this import is used
  // for production. See CLAUDE.md's db/import.go note.
  serialNumberPrefix: string | null;
  serialNumberRangeStart: number | null;
  serialNumberRangeEnd: number | null;
}

export interface ImportSummary {
  totalCommittedValue: number; // Σ non-cancelled linked POs, org-currency cents
  freightCost: number;
  customsCost: number;
  landedCostRate: number; // (freight+customs) / totalCommittedValue, 0 if undistributable
  purchaseOrderCount: number;
}

export interface PurchaseOrderLineItem {
  id: string;
  purchaseOrderId: string;
  productId: string | null;
  description: string;
  quantity: number;
  unitPrice: number;
  unit: string | null;
  taxRate: string | null;
  position: number;
}

export interface InboundDelivery {
  id: string;
  organizationId: string;
  purchaseOrderId: string | null;
  vendorId: string | null;
  deliveryNumber: string;
  deliveryDate: number;
  vendorDeliveryNote: string | null;
  trackingNumber: string | null;
  notes: string | null;
  status: string;
  createdAt: number;
  // Nullable — null means "the organization's own currency". Drives how
  // unitCost on each line converts into stockMovements at receipt time.
  currency: string | null;
  exchangeRate: number | null;
  exchangeRateDate: number | null;
  orderNumber: string | null;
  vendorName: string | null;
}

export interface InboundDeliveryLineItem {
  id: string;
  deliveryId: string;
  purchaseOrderLineItemId: string | null;
  productId: string | null;
  description: string;
  quantity: number;
  unitCost: number | null;
  unit: string | null;
  position: number;
  stockEnabled: number | null;
  currentStock: number | null;
  productName: string | null;
  serialized: number | null;
}

export interface IncomingInvoice {
  id: string;
  organizationId: string;
  vendorId: string;
  purchaseOrderId: string | null;
  vendorInvoiceNumber: string;
  reference: string | null;
  state: string;
  date: number;
  dueDate: number | null;
  currency: string;
  exchangeRate: number | null;
  exchangeRateDate: number | null;
  notes: string | null;
  total: number;
  taxTotal: number;
  subTotal: number;
  matchOverride: number;
  matchOverrideReason: string | null;
  createdAt: number;
  vendorName: string | null;
  orderNumber: string | null;
}

export interface IncomingInvoiceLineItem {
  id: string;
  incomingInvoiceId: string;
  purchaseOrderLineItemId: string | null;
  productId: string | null;
  description: string;
  quantity: number;
  unitPrice: number;
  taxRate: string | null;
  position: number;
}

// ---- Accounting (general ledger) ----

export interface Account {
  id: string;
  organizationId: string;
  parentId: string | null;
  code: string;
  name: string;
  type: "asset" | "liability" | "equity" | "revenue" | "expense";
  isGroup: number;
  isActive: number;
  datevAccountNumber: string | null;
  description: string | null;
  createdAt: number;
}

export interface Journal {
  id: string;
  organizationId: string;
  code: string;
  name: string;
  type: "sales" | "purchases" | "cash" | "bank" | "miscellaneous";
  isSystem: number;
  createdAt: number;
}

export interface FiscalYear {
  id: string;
  organizationId: string;
  name: string;
  startDate: number;
  endDate: number;
  status: "open" | "closed";
  lockDate: number | null;
  closedAt: number | null;
  createdAt: number;
}

export interface FiscalPeriod {
  id: string;
  organizationId: string;
  fiscalYearId: string;
  name: string;
  startDate: number;
  endDate: number;
  status: "open" | "closed";
  closedAt: number | null;
  createdAt: number;
}

export interface JournalLine {
  id: string;
  journalEntryId: string;
  accountId: string;
  description: string | null;
  debit: number;
  credit: number;
  currency: string | null;
  foreignAmount: number | null;
  exchangeRate: string | null;
  clientId: string | null;
  vendorId: string | null;
  taxRateId: string | null;
  reconciliationGroupId: string | null;
  position: number;
  createdAt: number;
}

export interface JournalEntry {
  id: string;
  organizationId: string;
  journalId: string;
  fiscalYearId: string;
  fiscalPeriodId: string | null;
  entryNumber: number | null;
  date: number;
  reference: string | null;
  description: string;
  sourceDocumentType: string | null;
  sourceDocumentId: string | null;
  status: "draft" | "posted" | "reversed";
  reversalOfEntryId: string | null;
  reversalReason: string | null;
  postedAt: number | null;
  createdBy: string | null;
  createdAt: number;
}

export interface TrialBalanceRow {
  accountId: string;
  code: string;
  name: string;
  type: string;
  debit: number;
  credit: number;
}

export interface ProfitAndLossLine {
  accountId: string;
  code: string;
  name: string;
  amount: number;
}

export interface ProfitAndLoss {
  revenue: ProfitAndLossLine[];
  totalRevenue: number;
  expenses: ProfitAndLossLine[];
  totalExpenses: number;
  netIncome: number;
}

export interface BalanceSheetLine {
  accountId: string;
  code: string;
  name: string;
  amount: number;
}

export interface BalanceSheet {
  assets: BalanceSheetLine[];
  totalAssets: number;
  liabilities: BalanceSheetLine[];
  totalLiabilities: number;
  equity: BalanceSheetLine[];
  currentEarnings: number;
  totalEquity: number;
}

export interface Payment {
  id: string;
  organizationId: string;
  direction: "inbound" | "outbound";
  clientId: string | null;
  vendorId: string | null;
  bankAccountId: string;
  amount: number;
  currency: string;
  exchangeRate: string | null;
  exchangeRateDate: number | null;
  date: number;
  method: "bank_transfer" | "cash" | "card" | "direct_debit" | "check" | "other";
  reference: string | null;
  notes: string | null;
  status: "posted" | "voided";
  journalEntryId: string | null;
  voidingEntryId: string | null;
  createdAt: number;
  // "opening" for a loan brought forward from the paper register: its paid
  // to date, recorded at import with no GL entry and no register — shown as
  // "Opening balance", never voidable (db/opening_loan.go).
  origin?: string | null;
  // Numbers of the sales invoices this payment was applied to (the loan
  // number(s) on the Cash Book). Filled by the org payments list only.
  invoiceNumbers?: string[];
  // What the payment paid for: the product (or free-text line description)
  // of each invoice line a Cash Book line payment settled, and every product
  // of an invoice it was applied to as a whole — see wholeInvoice. Filled by
  // the org payments list only.
  products?: string[];
  // True when any of its applications covers an invoice as a whole (a cash
  // sale's upfront amount, a payment from the invoice page) rather than
  // named lines. Filled by the org payments list only.
  wholeInvoice?: boolean;
}

// GET /api/payments/{id}/invoice-lines — an invoice a payment was applied
// to, with its lines (db/payment_invoice_lines.go). Amounts are cents; a
// line's amount is its share of the invoice total, tax included, the same
// figure the Cash Book's Loan status shows.
export interface PaymentInvoiceLine {
  lineId: string;
  productName: string;
  sku: string;
  quantity: number;
  amount: number;
  paidByThisPayment: number;
}

export interface PaymentInvoiceDetail {
  invoiceId: string;
  invoiceNumber: string;
  invoiceTotal: number;
  applied: number;
  wholeInvoice: boolean;
  lines: PaymentInvoiceLine[];
}

export interface PaymentApplication {
  id: string;
  paymentId: string;
  documentType: "invoice" | "incoming_invoice";
  documentId: string;
  // The invoice line a Cash Book loan payment settles (migration 0090);
  // null for an invoice-level application.
  invoiceLineItemId?: string | null;
  amount: number;
  createdAt: number;
}

// GET /api/invoices/{id}/payments and its incoming-invoice twin: the
// application with the payment it belongs to joined in
// (db.DocumentPaymentApplication), so the payment history needs one request.
export interface DocumentPaymentApplication extends PaymentApplication {
  payment: Payment;
}

export interface CreatePaymentApplicationRequest {
  documentType: "invoice" | "incoming_invoice";
  documentId: string;
  amount: number;
}

export interface CreatePaymentRequest {
  organizationId: string;
  direction: "inbound" | "outbound";
  clientId?: string | null;
  vendorId?: string | null;
  bankAccountId: string;
  amount: number;
  currency: string;
  exchangeRate?: number | null;
  exchangeRateDate?: number | null;
  date: number;
  method: "bank_transfer" | "cash" | "card" | "direct_debit" | "check" | "other";
  reference?: string | null;
  notes?: string | null;
  applications: CreatePaymentApplicationRequest[];
}
