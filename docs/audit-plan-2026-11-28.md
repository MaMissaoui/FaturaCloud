# FaturaCloud Re-Audit (2026-11-28)

**This is a whole-repo re-audit of `main` at `8a900d9` (v3.74.4).** The
last full sweep was 2026-10-17 (`e253f31`, v3.67.4). Since then, about 260
code files have changed (v3.68 to v3.74.4), and three narrower passes have
looked at parts of it: the 2026-10-23 security audit, the 2026-10-31 review
of payments, Cash Book and fiscal years, and the 2026-11-21 dependency audit.
This pass covers everything again, but spends most of its time where nobody
has looked since 10-17, and on the 10-17 "Not covered" list: PDF export
through the real image, backup and restore, and the UI in French, German and
dark mode.
Numbering continues at **F206**; no document under `docs/` uses F206 or
later.

**Baseline health** at `8a900d9`, measured before writing this document:

| Check                              | Result                                                                                         |
| ---------------------------------- | ---------------------------------------------------------------------------------------------- |
| `go vet ./...`, `gofmt -l .`       | Pass                                                                                           |
| `go test -race -count=1 -cover`    | Pass (api 58 s, db 66 s locally); coverage api 47.1%, db 76.2%, root 47.4%                     |
| `staticcheck`, `deadcode -test`    | No findings (F188's dead code is gone)                                                         |
| `govulncheck -show verbose ./...`  | No vulnerabilities in any section                                                              |
| `pnpm lint` (tsc + oxlint)         | Pass, 0 warnings                                                                               |
| `pnpm format:check`                | Pass                                                                                           |
| `pnpm test`                        | Pass (154/154)                                                                                 |
| `pnpm build`                       | Pass; no `.map` file left in `dist/`, no `sourceMappingURL`                                    |
| `pnpm extract`                     | 0 missing in de/fr; the three catalogs carry the same 1,765 ids                                |
| `pnpm audit`                       | No known vulnerabilities                                                                       |
| `pnpm outdated`                    | 10 minor/patch updates, all in Dependabot's npm group #598 (opened today)                      |
| Linked Go modules                  | All at their latest release (after #596)                                                       |
| **`security.yml` (daily)**         | **Red every day from 2026-11-23 to 2026-11-28** (F207); green again on v3.74.5                 |
| Browser route sweep                | 56 routes × 2 widths (1440×900, 390×844) in French and dark mode, plus 35 routes at 390×844 in German: no console error, no failed API call, no horizontal overflow, no error state |

**How this document was produced.**

- One pass by the authoring model, plus a read-only OpenCode sweep
  (`opencode-go/deepseek-v4.1-flash`, plan agent, about 25 minutes) over
  the code changed since `e253f31`. All three of its findings were
  reproduced before getting an F-number (see "Second sweep").
- A scratch server built from `8a900d9` (`HOME` pointed at a scratch
  directory) with two organizations seeded by `cmd/seed-demo` for 18 months:
  **Audit Moto** (5,035 invoices, 5,856 payments) and **Audit Retail** (5,250
  invoices, 8,916 payments, 507 cash movements, 30 opening loans). Both were
  seeded with the default German profile in EUR. Passing `--country TN`
  only set the country column; the profile needs `--country Tunisia`.
- The published image `ghcr.io/mamissaoui/fatura-cloud:3.74.4` was run in Docker
  on a copy of that database. A third organization, **Audit Tunisie**
  (Tunisia profile, TND, Tunisia layout, `Africa/Tunis`, 6 months of the
  retail scenario), was seeded into it. Every PDF finding below comes from that
  container's LibreOffice, read with `pdftotext` and rendered with `pdftoppm`.
- Playwright for the route sweeps and an invoice edit-and-save round trip.
- One throwaway `db/zz_*_test.go` probe (F213), deleted afterwards.
- **All timings are from a Mac**, not the Raspberry Pi.

Labels: **Confirmed** (reproduced on the scratch server, in the image or by
a probe test), **Code read**, **Decision** (works as written, needs an owner
call).

No application code was changed while producing this document. The security
release in F207 was shipped the same day under the repository's dependency
rule. Production was not read.

**Instructions for the executing model:**

- This document is an audit, not a remediation. Wait for the owner's
  go-ahead before starting any phase.
- One feature branch and PR per phase, never a push to `main`.
  Conventional commits, no Claude attribution lines.
- After every phase, `go vet ./... && go test -race ./...` and
  `pnpm lint && pnpm build` must pass, and `pnpm extract` must report 0
  missing.
- **Any template change needs the Docker check** (build the image, render
  the PDF, look at it). Unit tests and opening the `.xlsx` are not enough.
- **Phase 1 changes how cost is written.** Before merging it, run the
  inventory valuation report (`/accounting/inventory-valuation`) for each
  `perpetual` organization on a copy of production, to see whether F211 has
  already opened a gap there. Ask the owner before reading production.
- **Phase 2 starts with an owner-approved count of `document_templates`
  rows** by organization and type: an uploaded override that was derived
  from the Tunisia layout keeps F206's duplicated rows after the embedded
  templates are fixed.
- **Never touch Société ELECTRO MISSAOUI.**
- The exclusion lists of the 2026-09-19, 2026-09-24, v3.54, 2026-09-29,
  2026-10-11, 2026-10-17, 2026-10-23 and 2026-11-21 documents still bind,
  and so does this document's own list at the end.


## Outcome (2026-11-28)

The owner approved the phases the same day. Everything but F209 is fixed, released in **v3.75.0** and deployed to production, where `security.yml` is green.

| #    | Fix                                                                                        |
| ---- | ------------------------------------------------------------------------------------------ |
| F206 | #605: Tunisia totals start below the VAT recap's repeat row                                |
| F207 | v3.74.5 (#599); #602 opens or updates a `security` issue when the daily scan fails         |
| F208 | #605: A4 in every template, and on uploaded overrides with no paper size                  |
| F209 | Open: the owner's decision                                                                 |
| F210 | #606                                                                                       |
| F211 | #604: `UpdateProduct` keeps the replayed cost; Cost price is read-only once costed         |
| F212 | #606                                                                                       |
| F213 | #604                                                                                       |

Also found and fixed while testing: the first page click on Journal Entries jumped back to page 1 (#603).

**Production check** (that day's 04:00 automatic backup, read from a local copy that was then deleted):

- No F211 gap. Ben Salah's valuation report shows a difference of 12,674.01 TND. A replay of every movement at the running average matches stock × cost within 8 cents, so all of the difference comes from 14 bill postings that send price variances to Inventory, by design (`db/CLAUDE.md`, bill lines; the open question in `docs/inventory-cogs-integration.md`). The report will keep showing it.
- Atlas Moto holds no stock. ELECTRO MISSAOUI is quantity-only.
- No `document_templates` overrides exist, so F206's fix reaches every organization.

---

## Severity overview

| #    | Finding                                                                                                                                   | Area              | Severity          | Phase |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------------- | ----------------- | ----------------- | ----- |
| F211 | Saving a product writes its `unitCost` over the replayed average cost; the next stock-out books COGS at that value, then the replay discards it, so Inventory drifts from stock × cost | Ledger integrity  | **Medium-High**   | 1     |
| F206 | The Tunisia layout prints its second totals row once per VAT rate: "Remise" on invoices, "Total TVA" on bills and POs                       | Documents         | **Medium-High**   | 2     |
| F207 | The daily security scan was red for six days with no one acting on it; the image's OS fixes only reach users through a release             | Security / ops    | Medium            | done + 4 |
| F208 | Every document PDF is US Letter, not A4                                                                                                    | Documents         | Low-Medium        | 2     |
| F212 | An invoice or document number format without `{number}` is accepted, then stops all invoicing and Cash Book sales after the first one     | Numbering         | Low-Medium        | 3     |
| F213 | The register drill-down shows a foreign-currency payment in its own currency, so the rows don't add up to the day's In/Out                 | Cash Book reports | Low-Medium        | 1     |
| F209 | The generic layout always prints Tunisian fields ("Matricule fiscal", "Fiscal stamp") and leaves stray `\|` separators                     | Documents         | Low (Decision)    | 2     |
| F210 | A posted journal entry's header crowds at phone width: the Reverse button covers the status tag                                           | UI                | Low               | 3     |

---

## Phase 1: ledger

### F211: a product save overwrites the average cost, and COGS follows it (Medium-High, Confirmed)

`products.unitCost` is a weighted average replayed from the movements
(`recomputeAverageCostTx`) once a product has a costed inflow. But
`UpdateProduct` (`db/product.go:479-489`) is a full replace that writes the
request's `unitCost` like any other column, and `resolveMovementCost`
(`db/gl_posting.go:993`) values the next stock-out at the stored column.
Only after that stock-out does the replay put the average back.

Reproduced on the scratch server, on a stock product with 5 units and a
replayed average of 589.57:

1. `PUT /api/products/{id}` with `unitCost: 1` (the full product otherwise
   unchanged) → 200, `unitCost` = 1 cent.
2. A one-unit Cash Book sale → the `invoice_cogs` entry is **Dr 5150 / Cr
   1150 for 0.01**, not 589.57.
3. `GET` the product → `unitCost` is 58957 again; the replay restored it.

The Inventory account was credited 589.56 too little, and nothing will
ever correct it. The inventory valuation report shows the gap. Deliveries,
production consumption and negative adjustments value their stock-outs
through the same `resolveMovementCost` (code read; only the Cash Book sale
was reproduced).

Ordinary paths that send a `unitCost` the user didn't mean to set:

- **The product drawer.** "Cost price" is always editable and always sent
  (`src/components/products/form.tsx:312`, `:636`). Its comment says a typed
  value "would be overwritten by the next receipt", but every stock-out
  before that receipt books it. The drawer loads the product from the list
  atom, not a fresh `GET` (`form.tsx:117-119`), so saving it after a receipt
  posted elsewhere writes the old average back (code read).
- **Archive and Restore** (OpenCode's K3). `archiveProductAtom` resends the
  list's copy of the product (`src/atoms/product.ts:82-92`), which can be
  stale by any number of receipts.
- **The Excel round trip.** The products export carries "Unit Cost"
  (`db/mass_data_products.go:15, 91`) and the import writes it back
  (`:175, 226`). Export, edit prices for a week, re-import: every stocked
  product's cost goes back to the export's.

Only `perpetual` organizations are affected: under `quantity_only` no
COGS posts.

The rule this breaks is in `db/CLAUDE.md`: "Computed on read, never
stored: … `products.unitCost`." In fact it is stored, and the stored copy
can be written from outside.

**Fix:**

- `UpdateProduct` ignores `unitCost` for a product with any costed inflow,
  so the average governs, and accepts it otherwise (the "typed cost"
  case). The same check in the mass-data import.
- The drawer shows "Cost price" read-only once the product has costed
  inflows, with the tooltip it already has.
- Defense in depth: in `resolveMovementCost`, re-run the replay (or read
  it) for a product with costed inflows rather than trusting the column.
- Archive and Restore get a narrow write that changes only `isArchived`.
  That also closes K3's other stale columns (price, tax rate).

**Guard:** a DB test: costed receipt, `UpdateProduct` with another
`unitCost`, a stock-out, and the COGS equals the average; the same through
`ImportProducts`. Then a production check (see the instructions above) for
gaps already in the books. An existing gap is corrected with a manual
journal entry, not by code.

### F213: the register drill-down mixes currencies (Low-Medium, Confirmed)

`GetCashMovementDetails` (`db/cash_movement_details.go:139` and `:183`)
takes a row's amount from `payment_applications.amount` (inbound) or
`payments.amount` (outbound). Both are in the payment's currency. The
day's In/Out (`GetDailyCashMovements`) sums the register's functional
`journal_lines`, and the screen and the export format every row in the
organization's currency.

Probe (a throwaway test, deleted): a USD 1,000.00 bill paid from the
register at rate 3.4. The day's Out is **340,000** cents, but the drill-down
row says **100,000**, shown as 1,000.00 of the organization's currency.
`TestGetCashMovementDetailsIncludesOutboundVendorPayment` checks that the
rows add up, but in one currency only.

It takes a foreign-currency payment through the register, which the Cash
Book itself refuses, but the PaymentPanel on an invoice or bill allows it.

**Fix:** take each row's amount from the register's own journal line (the
payment's `journalEntryId`, the line on `p.bankAccountId`), the same source
as the totals. Extend the test with an FX payment in each direction.

---

## Phase 2: documents

### F206: the Tunisia layout repeats a totals row per VAT rate (Medium-High, Confirmed)

`db/templates/gen/tunisia_layout.go:166-181` places totals row *i* on sheet
row `vatHeader + i`, beside the VAT recap. The recap's repeat row
(`{{#taxLines}}`, `vatRepeat = vatHeader + 1`) therefore also holds the
**second** totals row, and `fillTemplate` expands the whole sheet row once
per VAT rate, totals cells included.

Reproduced in the 3.74.4 image:

- A new invoice with three lines at 19%, 7% and 0%, a 30.000 TND discount
  and a 1 TND stamp prints:

  ```
  Taux TVA %   Base TVA     Montant TVA    Total Brut HTVA    300,00 TND
  19%          90,00 TND    17,10 TND      Remise              30,00 TND
  7%           90,00 TND    6,30 TND       Remise              30,00 TND
  0%           90,00 TND    0,00 TND       Remise              30,00 TND
                                           Total Net HTVA     270,00 TND
  ```

  The document reads as three discounts, 90 TND in all, against a net that
  only subtracts one.
- A seeded bill (three rates) prints **"Total TVA 3 101,61 TND" three
  times**. Bills and purchase orders have "Total TVA" second in their
  totals list (`incoming_invoice.go:33-35`, `purchase_order.go:28-30`), so
  they repeat the tax total instead. Orders share that totals list but have
  no VAT recap (`hasVatRecap` is set only for invoices, bills and POs), so
  they are not affected.
- A seeded Cash Book sale with two rates prints "Remise 0,00 TND" twice.
- With a single VAT rate nothing repeats, which is presumably why earlier
  Docker checks of these templates didn't catch it.

The amounts themselves are right (Total TTC included), and the Excel export
has the same layout, since it is the same bytes. But these are the documents
customers and suppliers receive, and a Tunisian retail invoice routinely
mixes 7% and 19%.

**Fix:** keep the totals block off the recap's repeat row. Either start the
totals at `vatHeader` and skip `vatRepeat` (rows `vatHeader`,
`vatHeader + 2`, …), or put the totals below the recap's last row. The
engine already re-locates blocks after each expansion, so the second option
is the more robust one. Regenerate the templates (`go run ./db/templates/gen`).

An organization that downloaded a Tunisia template, customized it and
uploaded it back (`document_templates`) keeps the old row layout. The
regenerated templates don't reach it, so the owner has to re-export and
re-upload those (see the Phase 2 instruction above).

**Guard:** a test per Tunisia template that fills it with three tax lines
and asserts every totals label appears exactly once (a generalized
`TestEmbeddedTunisia<Type>TemplatePlaceholdersAllResolve`). Then the Docker
check with 1, 2 and 3 rates, with and without a discount.

### F208: document PDFs are US Letter (Low-Medium, Confirmed)

All seven PDFs exported from the 3.74.4 image (invoice in both layouts,
bill, PO, goods receipt, order, delivery note) are 612×792 pt, US Letter.
The embedded templates' `<pageSetup>` carries `fitToWidth`/`fitToHeight` but
no `paperSize`. LibreOffice then uses its locale default, and the slim image
has no locale, so it picks en-US's Letter. The code already knows this:
`db/report_export.go:108-111` sets A4 for the Cash Book reports and notes
that the document templates "don't set one either and so convert to Letter
— a separate pre-existing behaviour, not touched here". It was never filed.

Letter is 6 mm wider and 18 mm shorter than A4. Printed at actual size on
A4 paper, the right edge can clip. Printed with "fit", the page shrinks
about 3%. Both the Tunisian and the German organizations use A4.

**Fix:** set `Size: 9` (A4) in `applyFitToPageWidth` and in each default
builder, and regenerate. In `fillTemplate`, also set A4 when an uploaded
override has no `paperSize`, so a template that does choose a size keeps
it. Docker check: `pdfinfo` reports 595×842.

### F209: the generic layout prints Tunisian fields (Low, Decision)

`db/templates/gen/*_default.go` label the seller's and the buyer's tax id
"Matricule fiscal" and always print a "Fiscal stamp:" line. That line
appears even for an organization whose stamp is off, because
`fiscalStampEnabled` is a frontend gate only, so it shows as
"Fiscal stamp: 0.00 EUR". The labels are English whatever the
organization's country. Empty fields leave their separators behind: a line
with only `|` when email and phone are empty, and "IBAN: | Bank:".

The default layout exists for organizations that are *not* on the Tunisian
form (`0089`'s backfill), so the Tunisian terms are out of place there.

**Options:** (a) neutral labels ("Tax ID", no stamp line unless
`fiscalStampEnabled`) and placeholders that drop an empty separator; (b)
keep it, since the default layout is only a starting point and an
organization can upload its own (`document_templates`). Recommendation: (a)
for the stamp line and the separators, which are plain bugs; the label
wording is the owner's call.

---

## Phase 3: numbering and UI

### F212: a number format without `{number}` stops invoicing (Low-Medium, Confirmed)

`validateInvoiceNumberFormat` (`db/organization.go:138`) and
`validateDocumentNumberFormat` (`db/document_number.go:49`) reject unknown
tokens but never require a counter. The Settings forms
(`src/utils/invoice.ts`'s `validateInvoiceFormat`,
`src/utils/document-number.ts`) accept the same.

Reproduced: Audit Retail's invoice format set to `FAC-{year}` (200). The
next invoice is `FAC-2026`. The one after is a **409, "no free invoice
number after 1000 tries — check that the invoice number format in Settings
contains {number}"**. Every Cash Book sale fails the same way
(`CreateCashSale` shares `nextInvoiceNumberTx`), and a cashier has no
Settings access to fix it. Before F169 such a format produced duplicate
numbers; now it stops sales. The five counter-numbered document types do
the same through `firstFreeDocumentNumber` (code read, not reproduced).

The error message is accurate, and a format like `FAC-{year}-{clientCode}`
can look reasonable, which is why it's worth refusing at save time.

**Fix:** both validators, and both frontend twins, require `{number}` or
`{number:N}`, with the runtime message's wording.

### F210: the posted journal entry header crowds at 390 px (Low, Confirmed)

At 390×844, on a posted entry (`/accounting/journal-entries/:id`), the
disabled "Extourner" (Reverse) button overlaps the "Comptabilisée" (Posted)
status tag in the Card header (`src/routes/accounting/journal-entries/details.tsx`,
the `extra` `Space`). The route sweep's overflow check doesn't see it, because
nothing leaves the viewport. **Fix:** the `.card-head-wrap` class other
Cards use, or move the tag into the title's own line.

---

## F207: the security scan was red for six days (Medium, Confirmed; release done, process open as Phase 4)

`security.yml`'s image job (Trivy on `ghcr.io/mamissaoui/fatura-cloud:latest`)
failed every day from 2026-11-23 to 2026-11-28. The cause was 57 fixed HIGH
findings in Debian packages of the v3.74.4 image:

- krb5 (`libkrb5-3`, `libgssapi-krb5-2`, `libk5crypto3`,
  `libkrb5support0`: CVE-2026-107364, CVE-2026-71199, CVE-2026-71200 and
  others), fixed in `1.21.3-5+deb13u2`;
- `libzstd1` (CVE-2026-124851), fixed in `1.5.7+dfsg-1+deb13u1`, from
  2026-11-25.

The Go and npm jobs were green throughout. CLAUDE.md makes a red run a
same-day fix, but nothing acted on it for six days. Two gaps let that
happen:

1. **No alert reaches the owner.** A failed scheduled run only produces
   GitHub's default notification to whoever last edited the cron.
   Nothing else (an issue, a label) records it.
2. **OS fixes need a release.** F202 added a build-time `apt-get upgrade`,
   but only a tag push builds and publishes an image. Between releases the
   published image keeps the packages it was built with, and Dependabot's
   weekly digest bump (#595) only changes `main`.

The app itself doesn't use Kerberos (LibreOffice pulls the libraries in),
so the exposure was small. But the rule exists precisely so that nobody has to
judge reachability under time pressure.

**Done today (2026-11-28), under the dependency rule:** merged #595 (Debian
digest), #596 (`modernc.org/sqlite` 1.63.0, `libc` 1.82.14, `memory`
1.13.1) and #597 (actions), released **v3.74.5** (#599, tag and GitHub
release; no migrations, schema stays `0111`). The image built for both
platforms, and a dispatched `security.yml` run on it is green in all three
jobs (`:latest` and `:3.74.5` share the digest `sha256:019c346b…`).
**Production is exposed until v3.74.5 is deployed** (owner action
through homelab-deploy).

**Phase 4 (process), proposed:**

- A last step in `security.yml`, `if: failure()`, that opens an issue, or
  comments on the open one, labelled `security`, with the run link (`gh
  issue create`, `issues: write` on that job only). An issue notifies the
  owner and stays visible until closed.
- Treat a green Dependabot base-image PR as a patch release in the same
  week, not only a merge: write that into CLAUDE.md's dependency section.

---

## Second sweep (OpenCode)

`opencode-go/deepseek-v4.1-flash` (read-only plan agent) reviewed the code
changed since `e253f31` against the CLAUDE.md files and the three previous
audit documents. It reported three findings and re-raised nothing excluded.
Its "checked and fine" list matches this pass's (transaction discipline in
the rewritten write paths, F191 scoping, closed periods, the read pool, the
static and compression layer, session renewal, upload limits, Cash Book
sale assembly).

| OpenCode | Its rating | Outcome                                                                                                                                  |
| -------- | ---------- | ---------------------------------------------------------------------------------------------------------------------------------------- |
| K1       | Medium     | **F212**, reproduced; rated Low-Medium, since it takes an admin's misconfiguration and the error message names the fix                    |
| K2       | Medium     | **F213**, reproduced with a probe test; rated Low-Medium, since it takes an FX payment through the till                                    |
| K3       | Low        | Led to **F211**: archive's stale copy is one of three paths, and the probe showed the consequence is COGS booked at the written cost        |

This pass's own top findings (F206, F207, F208) came from running the image
and CI, not from reading code, which a read-only sweep can't do.

---

## Checked and fine

Each of these was a lead for this pass, examined and found sound:

- **Restore with the read pool** (F177 landed the day after the 10-17 audit
  listed restore as not covered). Run in the image: back up, create an
  invoice, restore by name. The invoice is gone and list and Dashboard reads
  (both on the read pool) reflect the restore at once, without a restart.
  `Close` closes both pools; `TestRestoreReopensTheReadPool` guards it.
- **Read-pool use:** all 25 handlers that call `ReadOnly()` are registered
  for `GET` only, so no check-then-write reads through the pool.
- **Session renewal (F175):** `authMiddleware` re-reads `isActive` and
  `tokenVersion` before renewing; renewal keeps the original `sessionStart`,
  so the 7-day cap holds; logout's version bump revokes a renewed token.
- **Archived products (F167) in pickers:** the document pickers and the
  Cash Book counter both go through `LineItemsTable`, which drops archived
  products. Probe: an archived product doesn't come up at the counter, by
  name or by SKU. The stock movement form keeps them on purpose. The server
  accepts an archived `productId` on a new document; archive is a
  picker-level retirement by design.
- **Unique numbers (0106/0108):** allocation runs inside the document's
  transaction on the single writer, is bounded (1,000 skips) and is backed by
  the unique index. (F212 is about the format, not the allocation.)
- **`compress.go`:** HEAD, 204, 304, non-text and already-encoded responses
  pass through; `Content-Length` is dropped only when compressing; pooled
  writers are reset.
- **Time zones:** no `.UTC()`, `time.Local` or `strftime` day derivation in
  code changed since `e253f31`. The remaining hits are epoch timestamps, the
  documented e-invoice fallback for an organization with no zone, and the
  backup scheduler's operational UTC date.
- **Exports outside the wrappers:** the inline `h.orgMember` goes through
  `orgAuthorized`, which applies the section guard.
- **The refactored detail pages (F185):** all six, plus a journal entry,
  load with no console error in the sweeps. An invoice edited in the UI (qty
  3 → 7) and saved stores exactly the totals the screen showed (5761 / 1095 /
  6856 cents).
- **Multi-page PDF:** a 60-line Tunisian invoice converts to three pages,
  with the identity block and column headers repeated and "Page n of 3".
  Each conversion takes about 0.3 s.
- **French, German and dark mode:** the sweeps ran with each, and
  screenshots confirm they applied.
- **Source maps:** none in `dist/` after `pnpm build`, so none in the binary.
- **API performance vs 10-17:** on Audit Retail, invoices 3.15 MB (344 KB
  gzipped, 22 ms), payments 5.25 MB (661 KB, 83 ms), the unpaged journal
  10.3 MB (1.0 MB, 61 ms), a 50-row journal page 25 KB, the Dashboard 114 KB
  (143 ms). The same sizes as 10-17, compressed about 9×; no regression.
  Invoices and payments are still returned whole (F176's accepted scope).
- Nits, not filed: the order and PO screens sum their subtotal with float
  `qty * price` (`src/routes/orders/details.tsx:188`, `purchase-orders/details.tsx:271`).
  This predates 10-17, is display-only, and is rounded by `Intl`.
  `vite.config.ts`'s `chunkSizeWarningLimit` comment still names
  `@react-pdf/renderer`; the limit now only covers the chart chunk.

## Explicitly excluded: do not re-raise

- The `fc_token` JWT in the Playwright profile's `localStorage`: a stale
  test-browser artifact (excluded 2026-10-17).
- Letter-size Cash Book reports: they set A4 themselves
  (`db/report_export.go`); F208 is the document templates only.
- Archived products on the stock movement form, and an archived
  `productId` accepted by the server (see "Checked and fine").
- TND amounts printed with two decimals: millimes can't be stored exactly
  (`db/CLAUDE.md`, Tunisia), a known limit.
- Everything the earlier documents exclude.

## Not covered

- **The Raspberry Pi.** All timings are from a Mac.
- **A live SSO sign-in** and the backup scheduler's daily run.
- **Keyboard-only use** of the Cash Book.
- **A real Tunisian 18-month dataset** in the browser: the Tunisia
  organization lived only in the container, used for PDFs.
- **Production's books**: whether F211 has already opened an Inventory gap
  there (Phase 1 starts with that check).

## Verification

- **F211:** the DB tests above fail on `main` and pass after the fix. In the
  app: the drawer shows the cost read-only for a received product. On the
  scratch data, the inventory valuation report's gap doesn't move after a
  drawer save followed by a sale.
- **F213:** the extended details test with a USD payment in and out; the
  rows add up to the day's In/Out.
- **F206:** the new per-template test fails on today's templates and
  passes after the fix. The `document_templates` count is recorded and any
  affected override re-uploaded. In the image: the 3-rate discounted invoice and a
  3-rate bill each show every totals label once. A 1-rate invoice is
  unchanged.
- **F208:** `pdfinfo` reports `595 x 842 pts (A4)` for every document
  type, and an uploaded template that sets Letter keeps it.
- **F209:** a German-profile invoice with the stamp off has no stamp line
  and no lone `|`.
- **F212:** saving `FAC-{year}` is refused in both Settings screens and by
  the API; `FAC-{year}-{number:4}` still saves.
- **F210:** the journal-entry header at 390 px, screenshot.
- **F207:** a deliberately failing dispatch of `security.yml` on a branch
  opens (then updates) the issue. After the deploy, `/api/version` on
  production answers `3.74.5`.
