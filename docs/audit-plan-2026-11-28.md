# FaturaCloud Re-Audit (2026-11-28)

**This is a whole-repo re-audit of `main` at `8a900d9` (v3.74.4).** The
last full sweep was 2026-10-17 (`e253f31`, v3.67.4). Since then, about 260
code files have changed (v3.68 to v3.74.4), and three narrower passes have
looked at parts of it: the 2026-10-23 security audit, the 2026-10-31 review
of payments, Cash Book and fiscal years, and the 2026-11-21 dependency audit.
This pass covers everything again, but spends most of its time where nobody
has looked since 10-17, and on the 10-17 "Not covered" list: PDF export
through the real image, backup and restore, and the UI in French and dark mode.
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
| Browser route sweep                | 56 routes × 2 widths (1440×900, 390×844), French and dark mode: no console error, no failed API call, no horizontal overflow, no error state |

**How this document was produced.**

- One pass by the authoring model, plus a read-only OpenCode sweep
  (`opencode-go/deepseek-v4.1-flash`, plan agent) over the code changed since
  `e253f31`. Its findings were each checked against the code before they got
  an F-number (see "Second sweep").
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
- Playwright for the route sweep and an invoice edit-and-save round trip.
- **All timings are from a Mac**, not the Raspberry Pi.

Labels: **Confirmed** (reproduced on the scratch server or in the image),
**Code read**, **Decision** (works as written, needs an owner call).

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
- **Never touch Société ELECTRO MISSAOUI.**
- The exclusion lists of the 2026-09-19, 2026-09-24, v3.54, 2026-09-29,
  2026-10-11, 2026-10-17, 2026-10-23 and 2026-11-21 documents still bind,
  and so does this document's own list at the end.

---

## Severity overview

| #    | Finding                                                                                                                                   | Area              | Severity          | Phase |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------------- | ----------------- | ----------------- | ----- |
| F206 | The Tunisia layout prints its second totals row once per VAT rate: "Remise" on invoices, "Total TVA" on bills, POs and orders              | Documents         | **Medium-High**   | 1     |
| F207 | The daily security scan was red for six days with no one acting on it; the image's OS fixes only reach users through a release             | Security / ops    | Medium            | done + 2 |
| F208 | Every document PDF is US Letter, not A4                                                                                                    | Documents         | Low-Medium        | 1     |
| F209 | The generic layout always prints Tunisian fields ("Matricule fiscal", "Fiscal stamp") and leaves stray `\|` separators                     | Documents         | Low (Decision)    | 1     |
| F210 | A posted journal entry's header crowds at phone width: the Reverse button covers the status tag                                           | UI                | Low               | 3     |

---

## Phase 1: documents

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
  times**. Bills, purchase orders and orders have "Total TVA" second in
  their totals list (`incoming_invoice.go:33-35`, `purchase_order.go:28-30`,
  `order.go:28-30`), so they repeat the tax total instead.
- With a single VAT rate nothing repeats, which is presumably why earlier
  Docker checks of these templates didn't catch it.

The amounts themselves are right (Total TTC included), and the Excel export
has the same layout, since it is the same bytes. But these are the documents
customers and suppliers receive, and a Tunisian retail invoice routinely
mixes 7% and 19%. Every such invoice the Tunisian organizations print shows
"Remise" twice.

**Fix:** keep the totals block off the recap's repeat row. Either start the
totals at `vatHeader` and skip `vatRepeat` (rows `vatHeader`,
`vatHeader + 2`, …), or put the totals below the recap's last row. The
engine already re-locates blocks after each expansion, so the second option
is the more robust one. Regenerate the templates (`go run ./db/templates/gen`).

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

## F207: the security scan was red for six days (Medium, Confirmed; release done, process open)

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
jobs. **Production is exposed until v3.74.5 is deployed** (owner action
through homelab-deploy).

**Phase 2 (process), proposed:**

- A last step in `security.yml`, `if: failure()`, that opens an issue, or
  comments on the open one, labelled `security`, with the run link (`gh
  issue create`, `issues: write` on that job only). An issue notifies the
  owner and stays visible until closed.
- Treat a green Dependabot base-image PR as a patch release in the same
  week, not only a merge: write that into CLAUDE.md's dependency section.
  Optionally a weekly rebuild of the latest tag, though a mutable version tag
  has costs of its own.

---

## Phase 3: UI

### F210: the posted journal entry header crowds at 390 px (Low, Confirmed)

At 390×844, on a posted entry (`/accounting/journal-entries/:id`), the
disabled "Extourner" (Reverse) button overlaps the "Comptabilisée" (Posted)
status tag in the Card header (`src/routes/accounting/journal-entries/details.tsx`,
the `extra` `Space`). The route sweep's overflow check doesn't see it, because
nothing leaves the viewport. **Fix:** the `.card-head-wrap` class other
Cards use, or move the tag into the title's own line.

---

## Second sweep (OpenCode)

_Pending: filled in once the read-only OpenCode run finishes and each
finding has been checked._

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
- **Archived products (F167):** the document pickers and the Cash Book
  counter both go through `LineItemsTable`, which drops archived products.
  Probe: an archived product doesn't come up at the counter, by name or by
  SKU. The stock movement form keeps them on purpose. The server accepts an
  archived `productId` on a new document; archive is a picker-level retirement
  by design.
- **Unique numbers (0106/0108):** allocation runs inside the document's
  transaction on the single writer, is bounded (1,000 skips) and is backed by
  the unique index.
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
  load with no console error in the sweep. An invoice edited in the UI (qty 3
  → 7) and saved stores exactly the totals the screen showed (5761 / 1095 /
  6856 cents).
- **Multi-page PDF:** a 60-line Tunisian invoice converts to three pages,
  with the identity block and column headers repeated and "Page n of 3".
  Each conversion takes about 0.3 s.
- **French and dark mode:** the sweep ran with both, and screenshots confirm
  they applied.
- **Source maps:** none in `dist/` after `pnpm build`, so none in the binary.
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
- Everything the earlier documents exclude.

## Not covered

- **The Raspberry Pi.** All timings are from a Mac.
- **A live SSO sign-in** and the backup scheduler's daily run.
- **The German locale** in the sweep (French was used), and keyboard-only
  use of the Cash Book.
- **A real Tunisian 18-month dataset** in the browser: the Tunisia
  organization lived only in the container, used for PDFs.

## Verification

- **F206:** the new per-template test fails on today's templates and
  passes after the fix. In the image: the 3-rate discounted invoice and a
  3-rate bill each show every totals label once. A 1-rate invoice is
  unchanged.
- **F208:** `pdfinfo` reports `595 x 842 pts (A4)` for every document
  type, and an uploaded template that sets Letter keeps it.
- **F209:** a German-profile invoice with the stamp off has no stamp line
  and no lone `|`.
- **F207:** a deliberately failing dispatch of `security.yml` on a branch
  opens (then updates) the issue. After the deploy, `/api/version` on
  production answers `3.74.5`.
- **F210:** the journal-entry header at 390 px, screenshot.
