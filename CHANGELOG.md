# Changelog

All notable changes to FaturaCloud will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [3.75.6] - 2026-12-13

No migrations: the schema stays at `0111`, so rolling back to 3.75.5 only means switching the image tag.

### Security
- The image ships Debian's fixed GStreamer base plugins (1.26.2-1+deb13u3, DSA-6708-1), a LibreOffice dependency: CVE-2026-119729, CVE-2026-119842, CVE-2026-125040, CVE-2026-125712 and CVE-2026-85150, flaws in its media and subtitle parsers.

### Fixed
- `modernc.org/libc` goes back from 1.83.0 to 1.80.1, the exact version the SQLite driver is built against and requires. Dependabot had moved it ahead on its own; it no longer proposes libc updates, and CI fails if the two versions differ.

## [3.75.5] - 2026-12-13

No migrations: the schema stays at `0111`, so rolling back to 3.75.4 only means switching the image tag.

### Security
- The server is built with Go 1.27.5 instead of 1.27.4, fixing six denial-of-service and connection-handling CVEs in the standard library that the server's code reaches: GO-2026-7037 and GO-2026-7039 (multipart uploads), GO-2026-7038 (JSON decoding), GO-2026-7049, GO-2026-7051 and GO-2026-7052 (`net/http`). `golang.org/x/net` 0.65.0 carries the same fixes for the last two (#625).
- The image ships Debian's fixed glibc (2.41-12+deb13u6, CVE-2026-136270) and D-Bus library (1.16.6, CVE-2026-143951), two HIGH local privilege escalations found by the daily image scan (#622).

### Changed
- `golang.org/x/crypto` 0.61.0, `x/text` 0.45.0 and `x/sys` 0.51.0, a refreshed `node:26-alpine` build image, and Trivy 0.77.0 in the daily scan (#625).
- npm dependencies at their latest minor and patch releases: `antd` 6.7.3, `react-router` 8.5.4, `@sentry/react` 11.25.0 and the build tooling (#627).

## [3.75.4] - 2026-12-06

No migrations: the schema stays at `0111`, so rolling back to 3.75.3 only means switching the image tag. No change in the app's behavior.

### Changed
- The frontend is built on Node 26, the current LTS line, instead of Node 24. Node 26 ships no corepack, so the image build installs pnpm with npm at exactly package.json's `packageManager` pin (#619).
- pnpm 12, the latest major. `pnpm-lock.yaml` now also records the pnpm version itself; no dependency changed (#620).

## [3.75.3] - 2026-12-06

No migrations: the schema stays at `0111`, so rolling back to 3.75.2 only means switching the image tag.

### Security
- The image ships Debian's OpenSSL 3.5.10, fixing two HIGH denial-of-service CVEs in its QUIC handling (CVE-2026-107494, CVE-2026-124709) that the daily image scan found in 3.75.1 and 3.75.2 (#611).

### Fixed
- Release builds reinstall the runtime image's OS packages instead of reusing them from the build cache. The cache kept the old package layer while the Dockerfile was unchanged, so a Debian security fix reached the image only when the base digest moved; that is why 3.75.2 still had OpenSSL 3.5.9 (#617).

## [3.75.2] - 2026-12-06

No migrations: the schema stays at `0111`, so rolling back to 3.75.1 only means switching the image tag.

### Security
- **Not fixed in this release:** it was meant to ship Debian's OpenSSL 3.5.10 for two HIGH denial-of-service CVEs (CVE-2026-107494, CVE-2026-124709, #611), but the release build reused a cached OS-package layer and the image still has 3.5.9. Deploy 3.75.3 instead.
- `minimatch` 11.0.10 in the build tooling (GHSA-3924-r96c-gp9w, low, dev-only) (#614).

### Changed
- Go dependencies at their latest releases: `golang-jwt/jwt` 5.4.0, `modernc.org/sqlite` 1.64.0, `go-oidc` 3.22.0, `x/crypto` 0.60.0 (#612, #615).
- npm dependencies at their latest minor and patch releases, pnpm 11.29.0, a refreshed `node:24-alpine` build image and `actions/setup-node` 7.2.0 (#613, #614, #615).

## [3.75.1] - 2026-11-28

No migrations: the schema stays at `0111`, so rolling back to 3.75.0 only means switching the image tag.

### Fixed
- The default document layout labels tax ids by the organization's country: "Matricule fiscal" for Tunisia, "USt-IdNr." for Germany, "N° TVA intracommunautaire" for France, "VAT ID" otherwise. The stamp line appears only when the fiscal stamp is enabled or the invoice carries one ("Timbre fiscal" for Tunisia), and empty email, phone, bank or tax-id fields no longer leave a stray "|" or label behind. The Tunisian layout is unchanged (F209, #609).

### Changed
- npm dependencies at their latest minor and patch releases (#607).

## [3.75.0] - 2026-11-28

No migrations: the schema stays at `0111`, so rolling back to 3.74.5 only means switching the image tag. Fixes from the 2026-11-28 audit (`docs/audit-plan-2026-11-28.md`).

### Fixed
- Saving a product no longer overwrites its weighted-average cost once goods have been received at a cost. The drawer, Archive/Restore or an Excel import could write a typed or stale cost back, and the next stock-out booked its COGS at that value; Cost price is now read-only for such products (F211, #604). Production's books were checked: no gap from this.
- The Cash Book register drill-down shows foreign-currency payments in the register's currency, so its rows add up to the day's In/Out (F213, #604).
- Tunisian invoices, bills and purchase orders print each totals line once. With several VAT rates, "Remise" (invoices) or "Total TVA" (bills, POs) was repeated once per rate (F206, #605). An organization that customized and re-uploaded a Tunisia template keeps the old rows until it re-exports and re-uploads it.
- Document PDFs are A4 instead of US Letter. An uploaded template that sets its own paper size keeps it (F208, #605).
- An invoice or document number format without `{number}` (or `{number:N}` for documents) is refused in Settings. Such a format used to let one invoice through and then block every invoice and Cash Book sale (F212, #606).
- The first page click on Journal Entries works; it used to jump back to page 1 (#603).
- A posted journal entry's header no longer overlaps at phone width (F210, #606).

### Changed
- A failed daily security scan opens or updates a GitHub issue labelled `security` (F207, #602).
- oxlint 1.95, with the code it now flags reworked (#603).

## [3.74.5] - 2026-11-28

No migrations: the schema stays at `0111`, so rolling back to 3.74.4 only means switching the image tag. **Security release: deploy it promptly.**

### Security
- The runtime image is rebuilt on the current Debian trixie base (#595), and its build-time `apt-get upgrade` picks up Debian's fixes for krb5 (`libkrb5-3`, `libgssapi-krb5-2`, `libk5crypto3`, `libkrb5support0`: CVE-2026-107364, CVE-2026-71199, CVE-2026-71200 and others) and `libzstd1` (CVE-2026-124851). The daily `security.yml` image scan had been red on 3.74.4 since 2026-11-23.
- `modernc.org/sqlite` 1.63.0, `modernc.org/libc` 1.82.14 and `modernc.org/memory` 1.13.1 (#596).

### Changed
- `dataaxiom/ghcr-cleanup-action` 1.3.0 (#597).

## [3.74.4] - 2026-11-21

No migrations: the schema stays at `0111`, so rolling back to 3.74.3 only means switching the image tag. **Security release: deploy it promptly.**

### Security
- The image now builds with Go 1.27.4. Every image up to 3.74.3 was built with Go 1.27.3, which is exposed to GO-2026-6859, a remote HTTP/1 crash in `net/http`. 3.74.3 fixed it in `go.mod` only (#584, #587).
- Every Go module is at its latest release: excelize v2.11.1 (GO-2026-6695), `golang.org/x/net` 0.63.0 (GO-2026-6860, GO-2026-6866) and `golang.org/x/crypto` 0.59.0 (GO-2026-5932) (#578, #587).
- The runtime image upgrades Debian's packages at build time, which picks up the zlib fix for CVE-2026-85091 and CVE-2026-76844 (#589).
- Every npm dependency is at its latest release, which clears the glob and minimatch advisories in the build tooling (#588).

### Changed
- CI scans the binary the image ships, and a daily `security.yml` scans Go, npm and the published image (#589).
- Dependency rule in `CLAUDE.md`, and audit `docs/audit-plan-2026-11-21.md` (F197–F205) (#589).

## [3.74.3] - 2026-11-12

No migrations: the schema stays at `0111`, so rolling back to 3.74.2 only means switching the image tag.

### Changed
- The language switcher names each language in its own language: Français, English, Deutsch, and FR / EN / DE when collapsed. The flag emoji are gone because Windows shows them as letters (#581).
- Go 1.26.11 in CI, for GO-2026-6859 in `net/http`. The image already built with Go 1.27.3 (#582).

## [3.74.2] - 2026-10-31

No migrations: the schema stays at `0111`, so rolling back to 3.74.1 is just the image tag. Dependency updates only, with no change in behavior.

### Changed
- Runtime image: `debian:trixie-slim` moves to the current digest (#553).
- Go: `modernc.org/sqlite` 1.61.0 and `go-jose/v4` 4.1.6, plus their indirect updates (#554).
- Frontend: Lingui 6.10, antd 6.6.7, React Router 8.5, `@sentry/react` 11.8, Vite 8.3.5, Vitest 5.0.5, oxlint 1.89 and oxfmt 0.74 (#555).
- `@sentry/vite-plugin` moves from 5.4.1 to 11.10.0. The build still deletes every source map, so none ships in the image (#556).

## [3.74.1] - 2026-10-31

No migrations: the schema stays at `0111`, so rolling back to 3.74.0 is just the image tag.

### Fixed
- Loan repayments at the Cash Book follow the "Cash Book payment methods" setting. A card or transfer repayment went to the cash register as cash, even with "Cash, card and transfer" selected. The loan payment form now asks for the method in that mode (#570).
- Card and transfer payments need a default bank account that is not the cash register. The Cash Book warns when the bank account is missing, and the organization settings refuse the same account for both (#570).
- The server always posts Cash Book cash to the register and card or transfer to the bank account; a request naming another account is refused (#570).
- The Cash Book no longer shows an empty column where the payment method would be in "Cash only" mode, and confirms "Sale recorded" instead of "Cash sale recorded" (#570).

## [3.74.0] - 2026-10-31

Migration `0111` adds one organization column: the schema moves from `0110` to `0111`. 3.73.x can't start on a `0111` database, so a rollback means restoring a backup taken before the upgrade.

**After upgrading:** every organization's Cash Book now accepts **cash only**. An organization that takes card or transfer payments at the counter must switch Organization → Accounting → "Cash Book payment methods" to "Cash, card and transfer", and have a default bank account set.

### Added
- "Cash Book payment methods" organization setting. "Cash only" (the default) refuses any other method at the Cash Book. "Cash, card and transfer" posts card and transfer payments to the organization's bank account, so the cash register only holds the cash in the drawer. Before, card and transfer money was posted to the register (#568).

### Fixed
- A journal entry posted from a document (a payment, an invoice, a delivery, the year-end closing, …) can no longer be reversed by hand from the Journal; undo it through its document. Reversing a payment's entry left the payment posted and impossible to void, and reversing the closing entry moved a closed year's revenue into the next year (#565).
- Closing a fiscal period blocks posting into it. Entries used to post into the year with no period, and that period's Trial Balance left them out. Periods of a closed year can't be created or changed. Closing the year after its periods still works (#565).
- A closed year's Profit and Loss shows its figures; it used to read zero after closing (#565).
- Payments, cash sales and cash movements must use an asset account for the bank, till or register. A Cash Book user could post a cash movement against any account (#566).
- A payment's client or vendor must be the one on the invoice or bill it settles (#566).
- A payment and a change of the invoice's or bill's state at the same moment can no longer leave a payment on a draft or cancelled document (#566).
- Applying the same document twice in one payment, or a foreign-currency amount too small to post, is a clear error instead of an internal error (#566).
- The cash movement details and their export list vendor payments made from the register, so they add up to the daily totals (#567).
- The Cash Book's Record payment form no longer keeps the previous customer's reference (#567).
- A new Cash Book customer whose phone number is written differently ("+216 55 123 456" and "21655123456") is recognized as an existing customer (#567).

### Changed
- A document's payments panel loads in one request instead of one per payment (#567).

## [3.73.3] - 2026-10-31

No migrations: the schema stays at `0110`, so rolling back to 3.73.2 is just the image tag.

### Fixed
- A stock movement made by a production order, delivery or goods receipt can't be deleted on its own, whatever the document's status. A completed production order's movements could be deleted, and so could either half of a cancelled delivery's or receipt's movement pair, which left stock and average cost permanently off. Renaming a delivery no longer lets its movements through. Delivery and receipt movements now record the document they came from (#562).
- Moving an approved bill to another purchase order is refused, like any other edit to a bill with a posted journal entry. The entry had already cleared GRNI against the old order's receipts (#562).

## [3.73.2] - 2026-10-31

No migrations: the schema stays at `0110`, so rolling back to 3.73.1 is just the image tag.

### Fixed
- Deleting a manual stock movement checks the sale, delivery and goods receipt it might belong to inside the delete itself. A delivery shipped or a receipt received while the delete ran could have lost its movement and left stock permanently off (#560).

### Changed
- Looking up a document's posted journal entry with a missing organization, type or id, or an unknown type, is now a server error instead of quietly finding nothing (#559, #560).

## [3.73.1] - 2026-10-31

No migrations: the schema stays at `0110`, so rolling back to 3.73.0 is just the image tag.

### Fixed
- Deleting an invoice that another organization's journal entry named (the F191 case) deletes it. The delete used to remove the invoice's line items, keep the invoice and answer "not deleted". A bill in the same situation can be deleted too (#557).
- Editing an invoice's or bill's line items, totals, currency or partner is refused even when a state change posts its entry at the same moment. The check used to run only before the save started (#557).
- A manual stock movement whose reference matches another organization's shipped delivery or received receipt number can be deleted (#557).

## [3.73.0] - 2026-10-24

Migration `0110` rebuilds one index: the schema moves from `0109` to `0110`. 3.72.0 can't start on a `0110` database, so a rollback means restoring a backup taken before the upgrade.

### Security
- A document's posted journal entry is looked up only in the document's own organization, and the one-live-entry rule is per organization. An entry another organization had tagged with a document's id stopped that document posting and was reversed when the document changed state (F191, second step, #551). A production check found no such entry.

## [3.72.0] - 2026-10-24

No migrations: the schema stays at `0109`, so rolling back to 3.71.1 is just the image tag. This release carries the fixes from the 2026-10-23 security audit (`docs/audit-plan-2026-10-23.md`, #545).

### Security
- The Daily Cash Movements report refuses a range longer than 10 years. The report builds one row per day, so a single request with a huge range could exhaust the server's memory and take it down for every organization (F190, #546).
- A manual journal entry no longer accepts a source document. Naming an invoice there stopped the invoice's own receivable and revenue from ever posting, in the same organization or, with its id, another one. Old clients that still send the fields keep working; the fields are ignored (F191, #546).
- An organization's default GL accounts must be its own. Setting one to another organization's account was accepted and locked that account in its owner's chart (F193, #546).
- A Cash Book sale counts only its own organization's stock movements, and the server always picks a stock movement's id. A movement given a sale's id could be counted as the sale's, so cancelling the sale moved stock that wasn't its own, in another organization too (F196, #546, #549).
- PDF exports share two LibreOffice slots. A request that can't get one within 20 seconds gets a "busy, try again" answer instead of starting another process, so a burst of exports can no longer run the server out of memory (F192, #548).
- The live database and its WAL and SHM files are created readable by the app's user and group only (0640, like backups), instead of by every account on the host (F195, #548). On a bind-mounted host, `deploy.md` now creates `./data` as 0750.
- Go 1.26.10 (CI) and 1.27.3 (image) fix a certificate-verification advisory, and excelize moves to a commit that fixes four advisories in reading uploaded workbooks: a row-number loop, a fatal stack overflow on circular formulas, and two crashes on malformed encrypted files. No tagged excelize release has those fixes yet (#547).

## [3.71.1] - 2026-10-18

No migrations: the schema stays at `0109`, so rolling back to 3.71.0 is just the image tag.

### Fixed
- Every client's address line prints on documents. A client added from the Cash Book's quick "New customer" form has only a free-text address, which five of the six client layouts left blank, while the Tunisia invoice left the street of a client added from Clients blank. All six layouts now print the street and house number, and fall back to the free-text address. A client with both now shows the street on the Tunisia invoice too (#539).
- In Organizations → New, ticking "Show amount in words" is saved. The setting used to stay off until the organization was edited, because creating an organization ignored it, along with the fiscal stamp and withholding flags (#543).
- The Cash Book search no longer crashes on a matched client with no name, which only an API-created client can be (#542).
- One amount formatter showed amounts without trailing decimals for an organization with no decimal-places setting ("1 250,5 DT" instead of "1 250,500 DT") (#542).

### Changed
- Internal: the rest of the frontend is typed, and the linter now refuses `any` everywhere, with no exemptions (#540, #541, #542).

## [3.71.0] - 2026-10-18

No migrations: the schema stays at `0109`, so rolling back to 3.70.0 is just the image tag.

### Changed
- Heavy screens no longer hold up a sale. The Dashboard, payments, the loan status, journal entries and the reports now read through a separate pool of read-only database connections, while writes still go through the single writer. On a copy of the production database on the Pi, a write queued behind twelve heavy reads went from about 1 s (1.8 s worst) to under 1 ms (#534).
- The image runs on Debian 13 (trixie) instead of Debian 12, which is on long-term support only since June 2026. PDF export was checked in both layouts. The one visible difference: on the Tunisia layout, bold headers and totals now print in the same font as the body instead of a serif, closer to what Excel shows for the same file (#536).
- Internal: the document detail pages and the line-items table are fully typed, and the linter now refuses new uses of `any` (#537). A test-only race that occasionally failed CI is fixed (#535).

## [3.70.0] - 2026-10-18

Migration `0109` runs at startup.

### Removed
- The unused `timeEntries`, `projects` and `tags` tables, left over from the desktop app this project was forked from. No code used them, and production had no rows in any of them (#532).

## [3.69.0] - 2026-10-17

Migration `0108` runs at startup. It fails if an organization already has two orders, purchase orders, deliveries, goods receipts or production orders with the same number. Production had none at the 2026-10-17 check, so re-run that check before deploying.

### Fixed
- Orders, purchase orders, deliveries, goods receipts and production orders can no longer share a number within an organization. A new document's number is assigned on save, so two people creating at once get consecutive numbers instead of the same one. A typed number already in use, or renaming to one, is refused with the reason, and the database now enforces it (#530).

### Changed
- The number field of a new order, purchase order, delivery, goods receipt or production order is empty and shows the next number as a placeholder, as the invoice form does (#530).
- Dependencies:
  - Jotai 3 (#527) and Sentry 11 (#528);
  - minor and patch npm updates (#526) and Go module updates (#523);
  - the GitHub Actions used by CI (#524).

  The upgraded linter's new check for reading the clock during render is fixed on six pages (#526).
- The image builds with Go 1.27 and Node 24 LTS on an updated Debian base. Dependabot no longer proposes Node major versions, since Node 25 dropped the corepack the build needs (#522).
- Internal: the CLAUDE.md files are rewritten as current rules, a quarter of their former size (#529).

## [3.68.0] - 2026-10-17

The fixes from the full re-audit of v3.67.4 (`docs/audit-plan-2026-10-17.md`). Three migrations (`0105`–`0107`) run at startup.

### Added
- Products can be archived. A product with history can't be deleted any more (that broke the documents and stock movements that refer to it), so the drawer offers **Archive** for it, **Delete** for an unused one and **Restore** for an archived one. Archived products drop out of the line-item pickers and the low-stock list but stay on saved documents and in the stock value; the Products list has an Archived chip (#515).
- `GET /api/healthz` and a Docker `HEALTHCHECK`. On a stop the server finishes in-flight requests (up to 25 s) and its background tasks before closing the database (#520).

### Fixed
- The percentage of a tax rate used on documents can no longer be changed, which silently changed the totals of those documents. Create a new rate and make it the default instead (#515).
- Invoice numbers are assigned on the server and can't be duplicated: a new invoice gets the next free number, a number already in use is refused, and the database now enforces it. Production had no duplicates (#515, #516).
- Organization-wide configuration is changed only by admins, power users and general users, plus the role that owns it: products by Sales and Purchasing, tax rates and payment terms by Accounting. Other roles see these screens read-only; before, any member could change them through the API (#517).
- Sign-in emails are case-insensitive and trimmed; stored emails are normalized (#519).
- A session no longer ends mid-shift: it renews while in use, for up to 7 days after sign-in. When it does end, signing in again returns to the same page and organization (#519).
- An Excel upload that unpacks to a huge size is refused, and so is an import over 20,000 rows; each template upload no longer leaves a temporary file behind (#519).
- An install from before 3.67.4 now gets its backups folder made group-readable too (#520).
- The invoice discount and the fiscal stamp take two decimals; a third was silently lost (#521).
- Saving an invoice that the server refuses now shows the server's reason (#515).
- `seed-demo --reset` deletes only an organization flagged as a test one, and only after its id is confirmed with `--confirm-reset <id>`. The production reseed command needs that flag from now on (#517).

### Changed
- Faster: scripts and styles are cached by the browser across visits and served compressed, as are larger API answers. The Cash Book frees its button as soon as a sale is saved and refreshes only what changed. The journal entries page loads one page at a time (#518).
- The Dashboard's aging cards are spread evenly and its revenue axis is shorter; the Cash Book search placeholder fits; the date ranges and the organization switcher are labelled for screen readers (#521).
- Security: a stricter Content-Security-Policy, and the unused in-browser PDF and QR-code libraries removed (#519).
- Internal: the full Docker image (including PDF conversion) is tested in CI, govulncheck is pinned, development dependencies are audited, and Dependabot proposes updates weekly (#520). The document detail pages share their edit and export logic, dead code is gone, and the Cash Book's sale totals have tests (#521).

## [3.67.4] - 2026-10-11

### Fixed
- Backups are now group-readable instead of owner-only (files `0640`, the backups folder `0750`), so a backup tool on the host, such as Syncthing running as another user with an ACL grant, can copy them off. Owner-only backups cancelled that grant, and nothing was being copied. Other users still can't read them (#512).

## [3.67.3] - 2026-10-11

### Fixed
- Activity history: a Cash Book sale is now recorded against its invoice, with its number, and a member added against the user, with their email; both used to name the wrong record with no label. Rows recorded before are repaired where they can be traced (#508).
- A document due today is no longer counted as overdue. The aging reports, the client and vendor summaries, the Vendors list and the Dashboard now agree with the invoice and bill lists: it becomes late the day after its due date, in the organization's time zone (#509).
- Cash Book loans: a free item no longer shows a few cents owed, and the real lines are no longer a cent short. Loans that include a free item move by a cent (#509).

### Changed
- Internal: CI runs about four times faster, a merge no longer cancels the previous commit's CI run, changes to documentation alone skip CI, and release image builds keep their dependency cache across version bumps (#504–#506). The background tasks (history pruning, the login rate-limit sweep, scheduled backups) now have tests (#510).

## [3.67.2] - 2026-10-11

### Fixed
- After signing in, a platform admin now sees Backup, Users and Countries in Settings, and the Activity page's Platform view, straight away; they used to appear only after a reload or an organization switch. The sign-in answer now describes the user exactly as `/api/auth/me` does (#501).

## [3.67.1] - 2026-10-10

### Fixed
- A loan import's dry run (checking the file before importing) no longer appears in the activity history; only the import itself and its undo do (#498).

## [3.67.0] - 2026-10-10

### Changed
- The activity history names every document instead of showing a raw id (#495):
  - a cash movement by its journal entry number (#12), as the journal shows it; journal entries use the same #12 form;
  - a stock movement by its product;
  - a loan import by its file;
  - a logo change or an organization reset by the organization;
  - a backup taken on demand, or a restore from an uploaded file, by the file.

## [3.66.0] - 2026-10-10

### Added
- Activity history: an edit now shows what it changed.
  - The Change column lists the changed fields. Expand a row to see each field's value before and after.
  - Amounts, dates, states and roles are shown formatted, and references by name (client, account, tax rate).
  - Bank accounts (IBAN) are masked to their first two characters and last four digits. Passwords, hashes and tokens are never recorded.
  - Creates, deletions and rows recorded before this release show no fields. Line items aren't compared; a document's totals are.
- The Activity page shows each change's request id (Ref.), as STBvirement does, to find its log line.

### Security
- Built with Go 1.26.9 and golang.org/x/net v0.60.0, which fix the
  net/http and x/net advisories GO-2026-6610 to GO-2026-6617 (#493).

## [3.65.0] - 2026-10-06

### Added
- Activity history: Settings ▸ Activity lists every change made in the
  organization over the last two years (who, when, what, which document, and
  a state change's before and after), for organization admins. Platform
  admins also see users, backups and database restores. Kept two years (#487).
- The server writes one log line per request (route, status, user,
  organization, request id), logs failed sign-ins as warnings, and logs
  crashes in a user's browser as errors. A server error now shows a reference
  (`internal error (ref …)`) that finds its log line. `LOG_LEVEL` and
  `LOG_FORMAT` set the level and format; `docs/logging.md` explains how to
  read the logs (#486).

## [3.64.1] - 2026-10-05

### Changed
- Recording a payment that covers an invoice's or a bill's whole total now
  marks it Paid, and voiding that payment puts it back to Sent (Approved for
  a bill). An invoice someone marked Paid by hand on a part payment stays
  Paid. The invoice and bill pages show the new state straight away (#484).
- Invoices and bills already paid in full before this change are marked Paid
  once, for every organization, when the update is installed (#484).

## [3.64.0] - 2026-10-05

### Added
- The document lists follow the look of the redesigned master data screens.
  - Invoices and Incoming invoices open with what your clients owe you and
    what you owe your vendors (the Dashboard's figures), and filter chips with
    counts replace the state dropdown: Draft, Unpaid (To pay), Overdue, Paid
    and Cancelled. Unpaid, Overdue and Paid follow the actual balances, not
    the state, so an invoice paid in full shows under Paid even if it still
    reads "Sent". A late due date shows how many days late it is, and a
    part-paid invoice shows what is left (#481).
  - Orders, Outbound deliveries, Purchase orders, Goods receipts and
    Production orders show their count and status chips with counts in place
    of the status dropdown (#482).

## [3.63.0] - 2026-10-04

### Added
- Clients, Vendors, Products and Bill of Materials are redesigned around
  what each record means for the business, with a list beside a summary
  panel. A new organization setting, "Master data summaries" (on by
  default), switches the summaries off and brings back the plain lists.
  - Clients: what clients owe you (the Dashboard's figure), filters for
    clients who owe money, businesses and private clients, a "Possible
    duplicate" tag, and a panel with what the client owes by age, unpaid
    invoices and buying history (#476).
  - Vendors: what you owe your vendors (the payables aging total), filters
    for vendors you owe and overdue bills, and a panel with unpaid incoming
    invoices and purchase history (#477).
  - Products: stock value at average cost, filters for out-of-stock, low
    stock and services, a margin column, and a panel with prices with and
    without tax, average cost, margin and the latest stock movements with
    the document and client or vendor behind each (#478).
  - Bill of Materials: each recipe's parts cost against its sale price and
    how many units the stock on hand allows, the part that limits it, which
    products sell below their parts cost or can't be built, and "Start
    production" straight from a recipe (#479).

## [3.62.0] - 2026-10-04

### Added
- An organization can be marked as a test organization (edit drawer ▸
  Details ▸ "Test organization"). It then shows an orange "Test" tag next
  to its name in the organization switcher, its dropdown and the
  Organizations list, so demo data isn't mistaken for a real business.
  Nothing else changes for it. Organizations the demo seed tool creates are
  marked automatically (#473).

## [3.61.3] - 2026-10-03

### Fixed
- The Dashboard's period picker sits in the Revenue section, next to what
  it changes, and the top client and product lists name the period they
  show. In the page header, beside what clients owe and the till (which
  are as of today), switching periods looked like it did nothing (#469).

## [3.61.2] - 2026-10-03

### Fixed
- Cash Book loans: paying one line of a loan that had a deposit no longer
  moves a cent onto another line. An untouched line could show 0,01
  outstanding, and paying a line's whole balance could be refused by a
  cent (#467).

### Changed
- The retail demo seed (`cmd/seed-demo --scenario retail`) now covers the
  app's use cases: a seasonal, growing business, business customers on
  account, running costs, payroll and VAT returns, the loan register
  import, product families and a yearly import. A seed scheduler bug that
  left some goods receipts unbilled is fixed (#466).

## [3.61.1] - 2026-10-03

### Fixed
- Editing a tax rate down to 0% saves again: since 3.60.4 it kept its old
  percentage behind a success message (#464).

### Changed
- The Dashboard builds its list of clients to chase only for the roles
  that see it, and looks up the till once instead of three times (#464).

## [3.61.0] - 2026-10-03

### Changed
- The Dashboard leads with what clients owe you: the total, one bar split
  by how late it is, and the invoices of the age group you pick. Under it
  are the clients who haven't paid for more than 60 days, and those close
  to it (#462).
- Beside it, for roles that use the Cash Book, the till: what's in it now,
  today's movements and how yesterday closed. It stays hidden for an
  organization whose till has never been used (#462).
- Below: revenue for the chosen period with month names, stock with the
  products down to 2 units or fewer, and the top 5 clients and products
  (#462).

## [3.60.4] - 2026-10-03

### Fixed
- Number fields read a comma as the decimal point when the organization
  writes its numbers that way (Tunisia, France, Germany and others): typing
  "12,5" stored 125 before. A typed "." still works, so the numpad is
  fine. Organizations whose numbers use "." see no change (#460).
- The tax rate percentage is a number field: "19,5" was saved as 19 (#460).
- An organization without a logo no longer gets a failed logo request
  on every page and when its settings drawer opens (#459).

## [3.60.3] - 2026-10-03

### Fixed
- Cash Book, new layout: exporting the loan register now exports the tab
  on screen. "Settled" exports only the settled customers and "No payment for
  60+ days" only the stalled ones, with the tab named in the file name
  and the report heading. The server applies the same 60-day rule as the
  screen (#457).
- Cash Book: while a new customer is being entered, the loan status and
  payment history tables are empty instead of listing every customer's
  records (#456).
- Cash Book, new layout: on a phone the three loan register filters stack
  and fill the width, so none is cut off; in German, the slip's paid
  column is no longer covered at 1280 and 1366px (#456).
- German: the balance column is now "Restschuld" (#456).

## [3.60.2] - 2026-10-02

### Fixed
- Cash Book, current layout: the loan status table shows what each line
  still owes again at 1280 and 1366px wide. The row button is now
  "Encaisser" (as in the new layout) and the remaining balance stays in
  view next to it. On a phone, the day's movement amounts stay in view too
  (#454).
- Cash Book, new layout: in a customer's loan slips, the paid column is no
  longer covered by the balance; the till shows "0,00 DT" rather than
  "−0,00 DT" when nothing moved; and on a phone the cash/loan sale buttons
  stack instead of running off the screen (#454).
- On a phone, the panel listing what a payment paid for stays on screen
  (#454).
- German: the loan sale hint now says "Verkauf auf Kredit", like its
  button (#454).

## [3.60.1] - 2026-09-30

### Fixed
- The panel that opens from a Cash Book payment history row shows every
  column again. A long product name used to push the unit price and line
  total out of view; names now wrap, with the product code on a second line
  (#452).

## [3.60.0] - 2026-09-30

### Added
- A new Cash Book layout, available beside the current one so both can be
  tried at the counter before choosing. Switch with "Current layout / New
  layout" in the Cash Book header; each browser remembers its choice, starts
  on the current layout, and can't switch in the middle of a sale (#449).
  The new layout has two tabs:
  - **Counter**: find or add the customer and ring up the sale. The
    customer's open loan items show as slips, each with its own Collect
    button, and the till stays visible during the sale (beside it on wide
    screens, below it on smaller ones).
  - **Customer loans**: every customer with a loan, filtered by owing, no
    payment for more than 60 days, or settled. Each customer's loans can be
    collected item by item, with their payment history and a button to serve
    them at the counter.

### Fixed
- The Cash Book's payment history shows the amount again. Since the product
  column started listing every product of an invoice paid as a whole, the
  table grew wider than its card and pushed Method, Reference and Amount out
  of view. The product list is now shortened (the full list stays on hover
  and on click), and the amount stays pinned on the right at any screen
  width (#448).
- In French, amounts still owed read "Reste à payer" instead of "En
  attente" (pending) on the Cash Book, the dashboard and the loan import
  report, and unpaid invoices read "impayées" (#450).

## [3.59.1] - 2026-09-30

### Fixed
- Going from a document to that type's "new" page (for example with the
  browser's Back button after saving a new document) no longer jumps straight
  back to the previous document, and the new form opens blank instead of
  still showing the previous document's fields. This affected invoices,
  orders, purchase orders, outbound deliveries, goods receipts, incoming
  invoices, production orders and journal entries (#444).
- After creating an order, purchase order, outbound delivery, goods receipt or
  production order, the next new one proposes the next free number instead of
  the one just used, which, if saved unchanged, gave two documents the same
  number (#446).

## [3.59.0] - 2026-09-30

### Added
- Import a paper loan register (Settings ▸ Import loan register, org admins
  only): download an Excel template, fill it from the register (one row per
  loan item, open and settled loans), pick the cutover date, check the file
  (a dry run that writes nothing and shows every problem and the totals per
  customer to compare with the book), then import it in one go. A corrected
  file can be uploaded again (loans already imported are skipped), and an
  import can be undone until one of its loans is collected. Customers are
  matched by CIN, then name and phone, then a unique name; a customer written
  several times in the register is created once (#440, #441).
- Loans brought forward this way are receivables, not new sales: an open loan
  records what's still owed on the cutover date, a settled one is history
  only; no stock, revenue, VAT or register cash moves. They're collected
  from the Cash Book like any loan, appear in the Loan status and AR aging,
  stay out of the sales reports and Tax Summary, carry a "Migrated" tag and
  open read-only; their paid-to-date shows as "Opening balance" (#439, #441).
- A French guide to the cutover day: docs/guide-reprise-registre-credits.md
  (#442).

### Fixed
- The invoice page title now shows the invoice number (#441).

## [3.58.4] - 2026-09-30

### Fixed
- New organizations get a time zone: the "create organization" screen (for a
  new user, and the header's "New organization") now has a Time zone field
  prefilled with the browser's zone. Without one, an organization read dates
  in UTC and printed picked dates a day early east of UTC (#434).
- Cash Book register and Daily Cash Movements: a picked day is read
  correctly in every time zone, including UTC+12 and beyond, where it used to
  show the next day (#434).
- Cash Book: serialized products are no longer offered at the counter (the
  sale refuses them), and picking a stock product with no unit cost now warns
  straight away when the sale would be refused, instead of at checkout (#435).

### Changed
- What a payment paid for (the Payment history product panel, its export and
  the product names in the payments list) is visible only to Sales and Cash
  Book users; Purchasing and Accounting no longer see sales line details
  through payments (#435).
- Internal: page data loading moved to shared hooks, and lint now fails the
  build on any warning (#428–#431, #436).

## [3.58.3] - 2026-09-29

### Changed
- Cash Book ▸ Payment history: a payment applied to a whole invoice (a
  sale's upfront amount, one recorded from the invoice page) now names the
  invoice's products instead of just "Whole invoice", with a "whole invoice"
  tag. Clicking the products opens a panel with each line's quantity, unit
  price and line total (tax included, matching Loan status), the invoice
  total and how much this payment covered; a line the payment settled
  directly is marked "Paid here". The PDF/Excel exports name the products
  too (#425).

## [3.58.2] - 2026-09-28

### Fixed
- Product families: names are unique regardless of case ("Four" and "four",
  or "Réfrigérateur" and "RÉFRIGÉRATEUR", are the same family), and the
  products Excel file's Family column matches names ignoring case (#418).
- Products: a new product's proposed code waits until the product list has
  loaded, so it continues the right series instead of suggesting a code
  that's already taken (#422).
- Signing out: a slow sign-out can no longer clear the session of a user who
  signs in right after (#419), and an expired session also forgets the
  selected organization, so the next user doesn't start on one they may not
  belong to (#421).

## [3.58.1] - 2026-09-28

### Fixed
- Signing out and in as a different user now shows that user's own menus
  straight away, instead of the previous user's until the organization was
  selected again (#415). After signing out, the next sign-in starts on the
  user's first organization.
- A user who isn't a member of any organization yet is no longer stuck on
  the New Organization screen: it explains that an administrator needs to
  add them (or that they can create their own) and offers Sign out (#414).

## [3.58.0] - 2026-09-27

### Added
- Products: **product families**. Each organization keeps its own list of
  families (e.g. "Washing machine", "Refrigerator") under Settings ▸
  Product families, and each product can belong to one.
  - The product form has a **Family** field; the Products list has a
    Family column and a Family filter, including "No family".
  - The products Excel file has a new **Family** column. On upload, a family
    name must match an existing family exactly; a blank cell removes the
    family, and older files without the column keep each product's family.
  - Deleting a family only removes it from its products.
- Products: a new product gets a proposed **product code (SKU)** such as
  "MAL-016". It continues the code series of the most similarly named
  existing product (e.g. "Machine à laver …" next to MAL-003), or starts a
  new series from the name's first three letters. It can still be edited.

### Fixed
- Demo data: the retail scenario keeps realistic stock levels now that
  Cash Book sales take stock out.

## [3.57.0] - 2026-09-27

### Added
- Organizations: an **Inventory valuation** setting (Accounting section).
  **Valued** (the default, and what every existing organization keeps)
  works as before. **Quantities only** tracks stock by quantity alone, for
  businesses that don't keep unit costs:
  - deliveries, stock-count shortages and production orders never need a
    unit cost;
  - no stock-value accounting entries are posted;
  - bills for stock products are expensed.

  The setting can only be changed before any stock is recorded. In this
  mode the Inventory Valuation report shows quantities instead of the
  ledger comparison.
- Inventory: **Download Excel / Upload Excel** for a physical stock count.
  The download lists every stock-tracked product with its current stock.
  Fill in **Counted Quantity** and upload: each product is brought to the
  counted quantity by recording the difference as a stock-count movement.
  - Products are matched by ID, product code or exact name.
  - A blank count leaves the product alone.
  - Uploading the same file again changes nothing.
  - Rows that fail are listed with the reason.
- Cash Book: a sale now takes its stock-tracked products out of stock.
  Cancelling the sale puts exactly that stock back, and setting it back to
  sent or paid takes it out again.
  - A sale is never blocked for lack of recorded stock; stock can go
    negative, and the counter shows a warning when that happens.
  - Serialized products can't be sold at the counter yet; use a delivery.
  - In a Valued organization the sale also records its cost of goods, so a
    stock product needs a unit cost before it can be sold there. The
    message says how to fix it: give the product a cost, or switch the
    organization to Quantities only. That switch is now allowed while
    nothing has been posted to its Inventory account, even if it already
    has stock.
  - Normal invoices, and Cash Book sales made before this release, never
    move stock.

### Fixed
- Cash Book: sales in an organization with no invoice number format got
  an empty invoice number. They are now numbered `#1`, `#2`, … by default,
  and a new organization created without a format gets `#{number}`.
## [3.56.0] - 2026-09-26

### Added
- Organizations: a **Time zone** setting (Formatting section). The server
  now reads every date's calendar day in the organization's own time zone.
  New organizations start with the browser's zone. Existing organizations in
  single-time-zone countries (Tunisia, France, Germany, and others) get
  theirs automatically. Everyone else keeps UTC days until the setting is
  chosen.

### Fixed
- Dates picked from a calendar printed one day early on exported
  documents, FEC/DATEV exports and in document numbers for organizations
  east of UTC (e.g. Tunisia, France, Germany). A date entered between
  midnight and 1:00 local time had the same problem.
- E-invoices dated an invoice one day late when it was created in the
  afternoon with its default date.
- Cash Book: a sale entered just after midnight, or backdated with the date
  picker, counted in the previous day's register totals. The movements
  export also showed times in UTC.
- Revenue trend and the dashboard's calendar-year view counted an invoice
  dated 1 January in the previous December.
- Re-exporting a FEC or DATEV file can now give different dates from a file
  exported before this release, because the earlier dates were a day early.

## [3.55.1] - 2026-09-26

### Fixed
- Organizations: the **Reset data** confirmation now lists every kind of
  record the reset deletes. It used to list 11 of 29 and left out payments,
  journal entries, cash movements, accounts, fiscal years and bills of
  materials, among others. The reset itself always deleted them.
- Products: the edit drawer fits a 1440×900 screen without scrolling again.
  Category no longer wraps onto a row of its own, and the Cost price
  explanation moved into a tooltip.
- Vendors: the drawer fits a 1440×900 screen without scrolling. Country now
  shares the Postal code / City row, as on Clients.

## [3.55.0] - 2026-09-25

### Added
- Cash Book: the Payment history table and its export have a **Product**
  column showing what each loan payment paid for. A payment covering a
  whole invoice, such as a sale's upfront amount, shows "Whole invoice".
- Cash Book: the loan table's **Record payment** window has a Reference
  field.

### Changed
- Cash Book: the New sale form keeps a single **Reference** field for the
  payment. The Notes field, which was stored but never shown on this
  screen, is gone.

### Fixed
- Cash Book: the "Fully settled" tag no longer appears on a sale with no
  items yet.

## [3.54.1] - 2026-09-25

### Fixed
- E-invoices: with a discount spread over several VAT rates, the payable
  amount could be a cent off the invoice total, and with four or more
  rates one discount line could come out negative. The discount is now
  split in whole cents that are never negative, and the tax per rate
  matches the invoice, so the payable amount always equals the invoice
  total (the Tunisian fiscal stamp is still not part of the e-invoice).

### Removed
- The unused `GET /api/clients/{id}/open-invoices` endpoint. The Cash Book
  has used the loan status list instead for some time.

### Changed
- Dependencies: `golang.org/x/crypto` updated to v0.56.0.

## [3.54.0] - 2026-09-24

### Added
- Cash Book: loans are now settled **per invoice line**. Each line in the
  Loan status table has its own Record payment button, one line per
  payment, and an amount above that line's outstanding balance is
  refused. A user with only the Cash Book role can now do this; before,
  the server refused every step of settling a loan for that role. The
  invoice turns Paid once every line is cleared.
- Cash Book: the invoice number is shown as the loan number in the daily
  movements, Loan status and Payment history tables, the payment dialog,
  and the three Cash Book exports.
- Organizations: a **Document language** setting (Formatting: English,
  Deutsch, Français or Automatic) for the amount-in-words line on
  invoices. Automatic prints French on the Tunisia layout and English on
  the Default layout.

### Changed
- Invoices: the amount in words now follows the organization's document
  language instead of always being French. On upgrade, Tunisian and
  French-speaking organizations are set to French and German-speaking
  ones to German. Any other organization that shows the line now gets it
  in English.
- Dashboard: each role sees only the widgets for the sections it can
  open, and links to screens it can't open are no longer shown.

### Fixed
- Clients: importing the clients spreadsheet erased the Cash Book fields
  (address, phone 2, phone 3, guarantor). The sheet now includes them, and
  an older sheet without those columns leaves them as they were.
- Reports: the Tax Summary and Sales by Product reports ignored the
  invoice discount, overstating output VAT and sales. Both are now net of
  the discount, matching the posted journal entries.
- E-invoices: the UBL export ignored the invoice discount, so the payable
  amount was the undiscounted total. The discount is now included,
  split by VAT category.
- Amount in words (French): "cent" and "quatre-vingt" are no longer
  pluralized before "mille" (deux cent mille, not deux cents mille).
- Cash Book: a loan with no deposit that was paid off in a single payment
  disappeared from the Loan status table.
- Payments: the record and void buttons are hidden from roles the server
  doesn't allow to use them.
- Settings: the document-numbering hint failed to display in German and
  French.
- Setup: an organization's default units of measure and payment terms are
  created all at once, so an interrupted startup can no longer leave only
  some of them.

## [3.53.1] - 2026-09-24

### Changed
- Clients: the Cash Book fields (phone 2, phone 3, identity number, IBAN,
  guarantor and the free-text address) are now in a collapsed "Cash Book"
  section of the client edit drawer, so the drawer fits on screen without
  scrolling. Their values still load and save while the section is closed,
  and it opens automatically if one of its fields has an error.

## [3.53.0] - 2026-09-24

### Added
- Documents: a per-organization **Document layout** setting (Organizations →
  Formatting) chooses between two built-in templates for all six document
  types: **Default**, the generic layout restored from before 3.52.0
  (seller block, title top-right, Bill To / Vendor block,
  Product/Description/Quantity/Unit Price/Tax Rate/Line Total table,
  Subtotal/Discount/Tax/Total), and **Tunisia**, the "Facture" layout.
  An uploaded custom template still takes precedence, and "download
  template" returns the file for the organization's current layout.

### Changed
- Upgrade: organizations with no layout set whose country is Tunisia keep
  the Tunisia layout they had in 3.52.0; every other organization moves
  back to the Default layout. The old "Invoice PDF layout" setting's
  never-functional "Custom" option is gone.
- Tunisia layout: the vendor bill gains a Code column, so long product
  descriptions no longer run into the rows below.
- Clients: the edit drawer fits more on screen, with the same fields
  arranged in fewer rows.

### Fixed
- Tunisia layout: purchase orders and vendor bills printed an empty VAT
  recap table and a stray "{{#taxLines}}"; the recap is now filled.
- Phones: most list pages scrolled sideways because wide tables widened
  the page; tables now scroll inside their own box. The top bar stays on
  one line, and a section's submenu no longer sits open over the page.
- Documents: the Save/status action bar now actually stays pinned to the
  bottom of the screen, and wraps on phones instead of running off-screen.
- Cash Book: the Loan status table's Record payment button and
  Outstanding column were cut off at desktop width; the day's movements
  list is now paginated; card headers and the Daily Cash Movements report
  fit on phones.
- Login: signing in with a previously selected organization could leave
  the app on "Loading..." until a manual reload.

## [3.52.0] - 2026-09-22

### Added
- Documents: the embedded default Excel/PDF template for every document type
  (invoice, purchase order, order, incoming invoice, outbound delivery, goods
  receipt) is now the Tunisian "Facture" layout — seller block with logo,
  boxed buyer/vendor block, code/description/quantity/unit-price/line-total
  table, a per-tax-rate VAT recap, a totals block (Total Brut HTVA / Remise /
  Total Net HTVA / Total TVA / D.Timbre / Total TTC), an optional
  amount-in-words line and a signature area. Generated from one shared frame;
  regenerate the defaults with `go run ./db/templates/gen`.
- Documents: exported documents can now embed the organization's uploaded
  logo (`{{organization.logo}}` in a template cell).
- Invoices: a Discount (remise) field — a flat pre-tax amount subtracted from
  the subtotal before VAT, spread across the tax-rate groups proportionally
  and reflected in the posted revenue and output tax.
- Settings: a "Show amount in words" toggle (Organizations → Formatting) that
  prints the total spelled out in words ("Arrêtée la présente facture à la
  somme de ...").

### Changed
- Roles: the focused per-role views (General, Sales, Purchasing, Accounting)
  are now enforced server-side — a restricted role is 403'd on the section
  routes its UI hides, instead of only having them hidden and redirected.
  Master data, accounts reads, payments and the settings/organization routes
  stay membership-level for every role.

## [3.51.0] - 2026-09-22

### Added
- Roles: the "General" role now also drops Production Orders, alongside the
  Accounting, Imports and Bill of Materials sections it already hid, and the
  Sales, Purchasing and Accounting roles get the same frontend-only focused
  views — each sees its own domain plus a few shared basics (Dashboard,
  relevant master data and reports). A typed URL outside a role's scope
  bounces back to that role's home section. Admin/power_user keep the full
  menu; reads stay membership-level server-side.
- Cash Book: the Record payment form now hides the Method and Bank/cash
  account pickers, defaulting to cash and the organization's register
  account (the till), and the "New customer" and "Withdraw" buttons are now
  primary.

## [3.50.0] - 2026-09-22

### Added
- Cash Book: the Payment history card now has the same Excel/PDF export
  buttons as the register and loan-status panels, scoped to the customer
  being served (or the loan report's customer filter) when one is selected.
  The exported report carries a Status column so a voided payment is
  identifiable, and totals only posted payments.

## [3.49.0] - 2026-09-21

### Changed
- Cash Book: removed the "Open loans" list that filled the screen when no
  search was typed — the search screen is now just the header and the
  standing register / loan-status / payment panels. The ranked search
  results are unchanged.
- Cash Book: the sale screen (the "New sale" card and its "Back to search"
  header) is now centered in a max-width container instead of stretching the
  full content width.

### Fixed
- CI: the frontend test job no longer fails intermittently with an
  unhandled "window is not defined" — pending React work is flushed before
  the jsdom environment tears down.

## [3.48.0] - 2026-09-21

### Added
- Cash Book search is now a ranked pick-list: results are ordered by exact
  name/number, then name prefix, then other substring, with the most-owed
  first within a tier; the matched text is highlighted, a live
  "N matches · M with an open loan" count sits above the list, results are
  capped at 25 with a "keep typing" footer, no matches offers a
  "Create <query>" button, and with nothing typed the list shows the top 8
  debtors from the loan report already loaded.
- Cash Book search is a keyboard combobox: ArrowUp/Down move the active
  result and Enter selects it, with the results exposed as a listbox of
  labelled options (one tab stop instead of one per row).

### Changed
- Cash Book result rows use a two-zone layout — name and customer
  number/phone/CIN on the left, the open-loan amount in a fixed-width
  right-hand rail — so the figures line up as a column.
- Cash Book: a failed loan-status fetch now shows a warning instead of
  silently rendering every customer as debt-free.

### Fixed
- Line items: a missing required product/description/price/total now shows
  its validation error instead of failing Save silently.
- The Cash Book page no longer overflows the viewport by ~200px — its
  loan-status table scrolls inside its own container, so the table's
  right-hand columns and the search rows' money rail stay visible.

## [3.47.0] - 2026-09-21

### Added
- Cash Book: the loan status and payment history tables now carry an explicit
  default sort on their Date column (oldest-first and newest-first
  respectively), so the active order is visible in the header.

### Changed
- Loan status now defaults to oldest-first: the longest-outstanding loan is on
  top instead of the largest. `GetLoanStatus` sorts the same way, so the
  Excel/PDF exports and the API agree with the screen.

### Fixed
- Invoice line items: editing Qty/Price/Total on a row after deleting an
  earlier row back-computed against the wrong row (the handlers used the
  Form.List row key instead of its positional index) — the edited row's total
  no longer updated and a phantom row could appear.

## [3.46.0] - 2026-09-21

### Fixed
- Line-item Product cell no longer duplicates the product name: the closed
  cell shows the SKU (`optionLabelProp="label"`), while the dropdown shows
  `name · SKU` so a product is still identifiable by name. Affects the Cash
  Book sale screen and the invoice detail line items.

### Changed
- Cash-movement detail ranking CTE is now bounded to invoices with a payment
  in the requested account/date window, so a register drill-down no longer
  ranks every payment application in the organization.

## [3.45.0] - 2026-09-21

### Added
- Unit tests for the shared document-filter predicate (now in
  `src/utils/document-filters.ts`, re-exported from the component).

### Changed
- Dropped the remaining `role="link"` overrides on table rows (journal
  entries, tax rates, dashboard, products, bill of materials) so rows keep
  their proper table semantics; the docs note for the Cash Book screen
  reflects its current behaviour.

## [3.44.1] - 2026-09-21

### Fixed
- Cash Book: money values in the loan status, payment history and register
  tables no longer wrap onto two lines; the tables scroll horizontally so
  columns keep their natural width.

## [3.44.0] - 2026-09-21

### Changed
- The document-list date filter now has a visible label naming the field it
  applies to ("Order date", "Delivery date", …) and the same date presets as
  the Reporting pages; its two inputs share one accessible name.
- `DocumentFilters`' status/party groups are optional, so pages without one
  no longer pass empty placeholders.

### Fixed
- Imports uses the shared document-filter predicate for its search and date
  (keeping its vendor-by-linked-PO rule).

## [3.43.0] - 2026-09-21

### Changed
- Invoices, Orders and Production Orders use the shared document-filter logic
  (Orders' tracking number is now searchable too); status colours are aligned
  across document types.

### Fixed
- Imports' Committed value column shows "—" until the summaries request has
  loaded, instead of a misleading 0,00.
- The widest lists (Invoices, Incoming Invoices, Imports) scroll horizontally
  rather than widening the page.

## [3.42.0] - 2026-09-21

### Changed
- Document list headers: the date/state/customer-vendor filter bar now sits on
  its own full-width row under the title, with the search and primary action
  on the top row — it no longer wraps into several lines beside the title.
- Removed the duplicate per-column status filters (the filter bar is the one
  status filter), and the search boxes now have a clear button.

### Fixed
- Consistent `—` placeholder for empty cells (plus missing null fallbacks on
  the delivery Client and production-order Finished product columns); overdue
  invoice due dates use an accessible error colour and a visible "Overdue"
  tag.

## [3.41.0] - 2026-09-21

### Added
- Imports now has a vendor filter (an import matches when any of its linked
  purchase orders belongs to the selected vendor), completing the vendor
  filter across the purchasing lists.
- All document list pages preload their customer/vendor list on mount, so the
  header picker always has options.

### Fixed
- Production Orders' empty state now accounts for its status and date filters.
- The status filter bar wording is now consistent with the column it filters
  ("All statuses" / "Filter by status" on the Status pages).

## [3.40.0] - 2026-09-21

### Added
- Document lists (Invoices, Orders, Purchase Orders, Outbound Deliveries,
  Goods Receipts, Incoming Invoices, Imports, Production Orders) now have a
  filter bar: date range, state/status, and a searchable customer/vendor
  picker showing the party's name plus code or phone.
- Document line items and the Cash Book: the Product column shows the SKU code
  (name when a product has no SKU), the picker searches by SKU or name, the
  description is filled with the product name, and each cell has a
  copy-to-clipboard action.
- Cash Book Withdraw: the receiving account now defaults from the
  organization's Default cash account (Bank, 1020) for a deposit and Default
  expense account (5100) for an expense.

### Fixed
- Cash Book: a gross-priced sale's tax rate is always determined (the line's
  or product's rate, falling back to the organization's default) and the
  net/tax split computed in the background, instead of being recorded
  tax-free when a line carried no rate.

## [3.39.0] - 2026-09-21

### Added
- Empty states with a create action on the Chart of Accounts, Journals, Tax
  rates and Units of measure lists, and "No periods in this year" on the
  fiscal-year periods table.
- Users: the New user form now asks to confirm the password.

### Fixed
- Document Templates: the on-screen help no longer tells users to set the
  invoice layout to "Custom" (an uploaded template is used for both Excel and
  PDF regardless of that setting).

## [3.38.0] - 2026-09-21

### Added
- Sorting on table columns across the app — case-insensitive text, numeric,
  date and money comparators, via a shared `src/utils/sort.ts`. Covers the
  Cash Book tables, accounting lists and reports, reporting pages, document
  detail-line tables and settings lists. Editable line-item tables are
  excluded (sorting a form's rows would reorder the fields being typed).

## [3.37.1] - 2026-09-21

### Fixed
- Cash Book: the customer filter in the loan status report is searchable again
  (typing a name, code, phone, CIN, IBAN or guarantor filters the list).

## [3.37.0] - 2026-09-20

### Changed
- The embedded default document templates now print the VAT number as
  **"Matricule fiscal"** (invoice, purchase order, order, incoming invoice,
  outbound and inbound delivery). Organizations that uploaded a template
  override are unaffected.

## [3.36.0] - 2026-09-20

Loan status detail and cash book payment history.

### Changed
- The loan status report is now at invoice **line-item** level: the invoice
  number column is replaced by Product (name · SKU), Qty, Amount, Paid and
  Outstanding. Each line's paid amount is the invoice's paid amount allocated
  proportionally by net line amount. The Excel/PDF export matches.

### Added
- Cash Book: a **Payment history** card below the loan status report, on both
  the search and sale screens, scoped to the customer being served.

## [3.35.0] - 2026-09-20

Cash Book customer capture and report improvements.

### Added
- Cash Book "New customer": Address, Phone 2, Phone 3 and Guarantor fields
  (new `clients` columns), with name and phone now mandatory. The full
  Clients form gains the same fields so they survive an edit.

### Changed
- The Cash Book loan-status customer filter now shows the same identifying
  details as the search results (customer no., all phones, CIN, IBAN,
  address, guarantor).
- The Cash Book product picker shows the product name (with its SKU) instead
  of the SKU alone.

## [3.34.0] - 2026-09-20

First batch of the requirements round.

### Added
- New per-organization **Power User** role — full non-admin access, a copy of
  what the general role used to have.
- Incoming invoices now have a Product (SKU) column in their line items,
  filling the description and unit cost on selection.

### Changed
- The **general** role no longer sees Accounting, Imports or Bill of
  Materials (hidden from the sidebar and redirected to Invoices).
- French translation of VAT Number / VATIN is now "Matricule fiscal".

### Fixed
- Line-item Product cells resolve the saved product's SKU/name even when the
  picker's category filter excludes it (purchase orders, orders, deliveries,
  inbound deliveries, invoices, cash book).

## [3.33.0] - 2026-09-20

Third audit follow-up, plus a navigation change.

### Changed
- Organizations moved from the sidebar's Master Data group into the header
  Settings menu (it's organization configuration, not day-to-day master
  data); the Settings gear now highlights on the Organizations screen too.
- Displayed timestamps (inventory movements, user last-login, backup times
  and schedule) now follow the organization's date format instead of a
  hardcoded pattern or the browser's own locale.

### Fixed
- The user edit drawer now surfaces a failed user load and closes, instead
  of silently staying open on a blank form.

### Performance
- Stock writes batch their reads/inserts: one `IN (...)` query for the
  inserted movements and one multi-row insert for new serial numbers, rather
  than one statement per row/unit.

## [3.32.0] - 2026-09-20

Second audit follow-up: database indexes/pragmas and UI/accessibility polish.

### Added
- Invoices and Products lists now show a proper empty state with a create
  action.

### Changed
- Added hot-path database indexes (stock movement history, name-ordered
  lists, inbound-delivery status, and FK columns used by delete guards) and
  tuned SQLite pragmas (`synchronous=NORMAL`, in-memory temp store, larger
  cache, `mmap_size`) for speed.

### Fixed
- Theme-corrected hardcoded colors and the product form's leave-confirmation
  modals; added missing `aria-label`s and login `autoComplete` hints.
- New Organization: a failed create now surfaces an error instead of
  navigating away, and the form is responsive with a labeled Name field.
- Journal entry lines table scrolls horizontally on narrow screens.

## [3.31.0] - 2026-09-20

Performance and consistency follow-ups from a UI/database audit.

### Changed
- Outstanding, AR/AP aging and loan-status queries now use correlated
  subqueries instead of an unscoped aggregate join, so they no longer scan
  every organization's payment applications on each call.
- Every document detail and settings page's sticky footer now shares the
  `ResponsiveFooter` component, restoring the separator above the bar.

### Fixed
- Backup settings: a failed load of the backup list or schedule now shows an
  error with a Retry, instead of rendering as "no backups" / defaults.

## [3.30.0] - 2026-09-20

Cash Book refinements: a clearer sale button, a more usable loan-status
export, and a reduced view for the cashbook role.

### Added
- Loan status export: the column labels now repeat on every printed page, a
  totals row sums Original/Paid/Outstanding at the end, and the active filter
  (customer, or "All customers") is named in the first-page header.

### Changed
- The `cashbook` role now gets a deliberately reduced view: only Cash Book and
  Clients appear in the sidebar, its other routes redirect back to the Cash
  Book, and its users land on `/cash-book` after sign-in.

### Fixed
- Cash Book: the sale submit button is labelled by the selected sale type
  ("Record cash sale" / "Record loan sale") instead of by the amount entered.

## [3.29.2] - 2026-09-20

Cash Book follow-ups: a payment-refresh fix and two layout tweaks.

### Changed
- Cash Book: the sale's submit button now sits at the foot of the "New sale"
  card instead of a sticky footer below the loan-status report, so it reads
  as part of the sale it records.
- Cash Book: the "Back to search" button is now a primary button, matching
  the other action buttons on the screen.
- Clients and Vendors lists: the Website column was removed. The Clients
  list gained an Identity number (CIN) column.

### Fixed
- Cash Book: the cash register's movement list now refreshes after a payment
  is recorded — partial or full — and the user returns to the search screen.
  A partial payment closes the embedded payment panel through `onClose`
  rather than `onSettled`, so the register kept its pre-payment rows while a
  sale was in progress and the stale list only surfaced on the way back.

## [3.29.1] - 2026-09-20

Cash Book UI polish and a fix for its PDF report exports.

### Added
- Cash Book: each search result's detail line now shows the customer's
  number, phone, CIN, IBAN and address, plus their total open loan
  highlighted at the end — so the right customer can be picked without
  opening each one.

### Changed
- Cash Book: larger section titles and card borders, and a reworked sale
  header layout.

### Fixed
- Cash Book report exports (Daily cash movements, Loan status): the PDF
  now fits one page wide with minimal print margins, instead of
  overflowing the printable width and spilling the Loan status table's
  columns onto a second page.

## [3.29.0] - 2026-09-20

Remediation of the 2026-09-19 full-repo audit (F96–F139), plus Cash Book
sale-flow improvements.

### Added
- Cash Book: a "Record payment" action on every open loan in the Loan status
  report, so a customer loan can be settled without leaving the screen — on
  both the search and the sale view. The report defaults to "Open only" and is
  scoped to the customer being served while a sale is in progress.

### Changed
- Cash Book sale flow: the Cash/Loan sale-type choice is now a filled toggle
  with a line naming the active mode, the Cash register report is hidden while
  a sale is in progress, and the separate "Open invoices" card was removed
  (settle a loan via the report's "Record payment", or an invoice from its own
  page).
- Creating or voiding a payment now requires the organization's `accounting`
  role.
- Deactivating an account no longer blocks reversing a posted entry or closing
  the fiscal year; the inactive-account check applies only to new postings.
- Money in exports/PDFs now matches the on-screen amount: the organization's
  "Decimal places" setting is treated as a minimum (as `Intl` does) instead of
  rounding to it.
- Quantities, percentages, the Cash Book and the products list use the
  organization's country-derived locale; `<html lang>` follows the selected
  language; the organization's default cash register account is required for a
  cash sale rather than falling back to Bank.

### Fixed
- Fresh installs: the seeded administrator is now a platform admin — it was
  created without the flag and locked out of user management, backups, restore
  and countries.
- The product form no longer wipes a real bill of materials when its fetch
  fails.
- The Cash Book daily-movement detail list and its export were always empty
  (a zero-width date window); they now cover the whole selected day.
- Document numbers can no longer be rewound or reissued by a format-only
  settings save.
- The last-admin guards are transactional, so concurrent demotions can no
  longer leave an organization (or the platform) with zero admins.
- Inbound-delivery serial capture can no longer be submitted twice; a failed
  stock movement no longer closes the drawer and discards the entry.
- AP/AR aging, P&L, balance sheet, daily cash movements, the BOM list and the
  document detail pages no longer render a failed fetch as real empty/zero
  data — they show an error with Retry.
- Document deletes re-verify status and posted entries inside the delete's own
  transaction.
- Tax-rate usage counts manual journal lines and products; the organization
  usage count covers every table; three hot predicates gained indexes.
- Create-side validation errors return 409 with the real message instead of a
  500.
- Incoming-invoice match summaries are one set of queries instead of an N+1.
- OIDC discovery is time-bounded and no longer holds the provider lock across
  the network call; `email_verified` accepts bool or string and fails closed.

### Security
- JWT sessions are revocable: logout and password change bump a per-user
  `tokenVersion` that `authMiddleware` re-checks.
- The login rate limiter keys on the proxy-appended client address, not the
  spoofable leftmost `X-Forwarded-For` entry.

### Documentation / CI
- Corrected the authorization-model, PDF-architecture and role-gating docs and
  documented the Cash Book, Document Numbering and the six-role model.
- CI now builds the backend Docker target and validates both compose files on
  every PR; base images are pinned to multi-arch digests.

## [3.28.0] - 2026-09-19

### Added
- Empty states on the Clients, Vendors, Orders, Purchase Orders, Deliveries,
  Goods Receipts, Incoming Invoices, Production Orders and Imports lists:
  a "No … yet" prompt with a "Create your first …" button, and a distinct
  "No … match your search" message when a search filters everything out.
- Date-range presets (Last 7 days, Last 30 days, This month, Last month,
  This year) on the Reporting pickers.
- Ctrl/Cmd+S saves the open form, and closing or reloading the tab warns
  about unsaved changes on the main editing screens.
- Sticky, responsive action footer on document and settings screens.

### Changed
- Accessibility: table rows that navigate are now keyboard-focusable
  (Enter/Space) with link/button roles, and charts carry a text
  description for screen readers.
- Consistent search placeholder, page headers and layout across the
  Accounting, Reporting, Settings and document screens.

### Fixed
- German and French translations for the 65 remaining untranslated
  strings (empty states, report presets, chart descriptions, settings help
  text).

## [3.27.2] - 2026-09-19

### Added
- Purchase Order detail: Cards showing linked Goods Receipts and Incoming
  Invoices, and a "New incoming invoice" shortcut next to the existing
  "New goods receipt" one.
- Incoming Invoices list: a "Variance" tag flagging a blocking 3-way-match
  variance, without having to open the invoice to find out.
- Tax Summary report: each tax line now shows its VAT category code (with a
  tooltip explaining it), and a "Net VAT liability" figure (output VAT
  minus input VAT) — the number that actually matters for a filing, which
  the separate totals never combined.
- Sales by Client, Sales by Product, and Purchases by Vendor reports: each
  row now links to the underlying client/product/vendor record.
- German and French translations for every remaining untranslated string
  in the app (previously ~27 missing, mostly on the Cash Book screen —
  movement-type tags like "Sale"/"Loan (deposit)" and several column
  headers were showing in English regardless of locale).

### Fixed
- Purchase Orders: a partially-received order (status never auto-advances
  past "confirmed") could still be deleted, orphaning the goods receipt's
  line links and its posted GRNI accrual. Now rejected on both the
  frontend and the API.
- Incoming Invoice detail: the state control was a read-only tag near the
  top plus a disconnected dropdown buried in the footer — consolidated
  into one clickable control. A 3-way-match override also used to
  disappear from the form (with no way to review or clear it) the moment
  its underlying variance resolved.
- Products: deleting one from the edit drawer closed the drawer even when
  the delete had actually failed, silently reporting success.
- Products list: opening the edit drawer no longer fetches the entire
  unpaginated catalog on every visit — only when the drawer is open.
- Bill of Materials and Organizations lists: the Name column was
  mouse-only, with no way to open a row from the keyboard.
- Vendors: added the Code column and the Tunisia "Matricule Fiscal (MF)"
  relabeling that Clients already had.
- Organizations edit drawer: the two same-labeled "Country" fields (one
  picks a starter chart of accounts, the other drives currency/date
  defaults and e-invoicing) now have tooltips explaining which is which.
- Trial Balance and Tax Summary reports: a failed load rendered identically
  to a genuinely empty/balanced period (0.00 everywhere) — both now show a
  real error with a Retry action instead.
- Revenue Trend, Sales by Client, Sales by Product, and Purchases by
  Vendor reports: the same false-empty-on-failure issue, fixed the same
  way.
- Journal Entries: a reversed entry had no link forward to whatever
  reversed it, only the reversal linked back to the original. Amounts on
  this screen also bypassed the app's currency formatter.
- A deactivated account could still be posted to, from any posting path
  (manual entry, auto-post, payments, fiscal-year close) — now rejected
  server-side, and excluded from the manual journal entry's account
  picker.
- Fiscal Periods: the period-level Close/Reopen button had no role gate,
  unlike the year-level Close button next to it (the backend already
  enforced the correct role either way).

## [3.27.1] - 2026-09-19

### Fixed
- Invoice detail screen: the total/subtotal/tax block was low-contrast in
  dark mode, the line-item description field was forced to a 4-line-tall
  box regardless of content, and Status was a 12px tag tucked into a card
  corner instead of a proper field — the least prominent status control
  in the app despite being the highest-traffic screen.
- Client form: IBAN and Identity number looked like real banking/tax
  fields but are actually Cash Book lookup keys only, with no indication
  of that; the client list had no Code column despite Code driving
  invoice-number formatting.
- Cash Book: the sale form rendered below the Cash register/Loan status
  reports even once a customer was picked; the submit button used a
  color combination that failed contrast and ignored the organization's
  own brand color; the submit button could scroll out of reach with
  enough line items; amounts could render with the wrong decimal
  precision for an organization with a non-default setting; customer
  search results were only clickable on a narrow "Select" link rather
  than the whole row.
- Line-item tables (all document types): pressing Enter in the last
  row's Quantity or Price field now appends a new row instead of
  requiring a click on "Add line item".

## [3.27.0] - 2026-09-18

### Added
- Clients, Vendors, Products, Tax Rates, Payment Terms, Units of
  Measure, and Chart of Accounts can now be downloaded to Excel,
  edited in bulk, and re-uploaded to mass-create or mass-update
  records — a "Download Excel"/"Upload Excel" pair next to each of
  these master-data list's own "New ..." button. Each spreadsheet row
  is matched to an existing record by its ID column (blank creates a
  new record); every row still goes through that table's own
  validation, so a bad row is reported without blocking the rest of
  the file.
- `cmd/seed-demo` (internal demo-data tool, not part of the served
  application): a `--volume-scale` flag to shrink or grow generated
  data volume, and Tunisia/French master data (French product and
  service catalogs, Tunisian document number formats and tax/payment
  labels).

## [3.26.0] - 2026-09-18

### Added
- The Cash Book screen's customer search and "New customer" action moved
  into the page header, next to the title, instead of a separate block
  below it.
- The Cash Book screen can now export the daily register and the loan
  status list to Excel or PDF, and the loan status list can be filtered
  to open (outstanding) loans only.
- Orders, Purchase Orders, Outbound/Inbound Deliveries, and Production
  Orders each get their own configurable number format and counter,
  editable from a new Settings → Document Numbering page — previously
  only Invoices had this, and the other five types had a hardcoded
  prefix with no way to change it. Number formats can now also express
  a zero-padded width (`{number:4}` → `0007`), and every type's number
  is generated from a persisted counter instead of scanning existing
  documents, so a deleted document's number is never reissued.

### Changed
- Currency and decimal places are now edited only from the Organization
  screen. They used to also appear on Settings → Invoice, writing to the
  exact same organization-level fields — confusing, not a second setting.

### Fixed
- Thousands separators could render as invisible in red/colored amounts
  (e.g. overdue balances), making a grouped number look ungrouped (a
  browser rendering quirk with the narrow space some locales use as a
  separator, not a data or calculation issue). Every money display in
  the app now goes through one shared formatter that avoids it.

## [3.25.1] - 2026-09-18

### Fixed
- The app version badge in the header showed "vv3.25.0" instead of
  "v3.25.0" — the server already returns the full tag name and the
  frontend was prepending a second "v".

## [3.25.0] - 2026-09-18

### Added
- Organization membership roles are no longer just admin/user. Members can
  now be assigned **Sales**, **Purchasing**, **Accounting**, or **Cash
  Book**, each able to write only within their own domain while still
  reading everything else in the organization, same as before. The old
  "user" role is renamed **General** and keeps its full read/write access
  unchanged. Accounting also gained the two actions previously reserved
  for org admins: closing a fiscal year and GL export (FEC/DATEV).

## [3.21.0] - 2026-09-15

### Added
- A purchase order's line items are now locked once goods have actually
  been received against it. Those lines are what the receipt's GRNI
  accrual, the bill's GRNI clearing and 3-way matching are all computed
  from, so changing a quantity or price after the fact silently rewrote
  the basis of entries that had already posted. Header fields (notes,
  delivery address, expected date, the linked import) stay editable, and
  cancelling the goods receipt unlocks the line items again. Note this
  is all-or-nothing: a partially received order can't have its
  outstanding lines adjusted without cancelling the receipt first.

### Changed
- The Production Orders list and the Units of Measure settings page now
  filter without re-rendering every row on each keystroke, matching the Bill
  of Materials screen.
- German and French are fully translated again: the 77 messages left
  untranslated in both catalogs (most of the Imports and Document
  Templates features, plus a handful that render on the new Production
  Order and Bill of Materials screens) now have translations, so those
  screens no longer show English text to a de/fr user.

### Fixed
- An organization's default accounting accounts can now be cleared.
  Clearing one in the edit drawer previously did nothing at all — the
  field silently kept its old value, with a direct database edit as the
  only way to remove it.
- Sending an empty string for an optional link — a purchase order's
  vendor or import, a line's product or tax rate, a product's unit of
  measure, and so on — now means "not set", the same as leaving it out.
  It previously got as far as the database and came back as a generic
  "internal error". Only reachable through the API directly; the app's
  own forms were never affected.
- Saving a shipped outbound delivery's tracking number or notes failed
  with "cannot edit line items of a shipped delivery". Header-only edits
  on a shipped delivery were always meant to work — the check rejected
  any save that carried line items at all, and the page always sends
  them. Only a genuine line-item change is refused now.
- Editing a purchase order no longer breaks its goods receipts and vendor
  bills. Saving an order used to replace its line items wholesale, which
  silently detached every receipt and bill linked to it — so a receipt that
  had already been billed could then be cancelled, leaving the accrued
  goods-received liability stranded on the books, and 3-way matching stopped
  flagging anything. Line items now keep their identity across an edit.
- Editing a sales order no longer resets its delivered quantities to zero.
  The "Delivered" column stayed correct only until the first save; afterwards
  a new delivery created from that order offered the full quantity again,
  including what had already shipped, and the order could never advance to
  "Delivered" on its own.
- Renaming a unit of measure now updates every product using it. Previously
  the old name stayed on screen in Inventory, the Products list and Bill of
  Materials until each product happened to be saved again.
- Clearing a product's base unit of measure now clears the unit text with it
  instead of leaving the old value behind.
- Editing a product or a tax rate now shows why a save was rejected — an
  invalid category, or switching serial number tracking while stock is
  non-zero — instead of a generic "internal error".
- Production orders can no longer be created for a finished product that has
  stock tracking switched off, which used to produce stock movements and an
  inventory posting for a product otherwise outside inventory.
- Deleting a production order or a goods receipt can no longer race a
  concurrent status change and remove a completed or received document.
- The Bill of Materials editor no longer shows an empty recipe when it fails
  to load one. It now says so and disables Save, so a failed load can't
  overwrite a real recipe with nothing, and offers a Retry.
- Selecting a past Bill of Materials version that fails to load no longer
  leaves the drawer spinning forever with no way out but closing.
- The Production Order screen no longer reports a failed Bill of Materials
  fetch as "this product has no Bill of Materials". It distinguishes the two
  and offers a Retry.
- Confirming serial numbers when completing a production order can no longer
  be submitted twice, which produced an error message on top of a success.
- Opening a production order that is still loading, or that fails to load,
  now shows a placeholder or an error instead of a completely blank page.
- Saving a unit of measure or a payment term as the new default no longer
  leaves two rows marked "Default" until the next refresh — which could also
  prefill a new product with the old default.
- "Manage units of measure" now asks before navigating away from a product
  with unsaved changes, instead of silently discarding them.
- A production order's component lines now keep the component's code and
  unit after that component product is deleted, instead of showing only its
  name.
- Completing a production order now checks the organization's Inventory
  accounts consistently. It used to check them only on the rare batch whose
  cost didn't divide evenly, so an organization missing that setup worked
  for months and then failed on one batch with no obvious cause.
- Restoring a Bill of Materials version now always records the restore in
  the version history, including when the restored recipe happens to match
  the current one.
- Two people saving a Bill of Materials at the same time no longer fails one
  of them with an internal error.
- CI now fails a pull request whose translation catalogs are stale,
  whose Go files are not `gofmt`'d, or whose frontend sources are not
  `oxfmt`'d — missing catalog entries have been this repository's own
  recurring regression.

## [3.20.0] - 2026-09-14

### Added
- Production Orders: a new document type (Inventory → Production
  Orders) that consumes a finished product's Bill of Materials and
  produces finished units — real stock/cost validation, GL posting,
  and serialized-output support that validates produced serials
  against a linked Import's reserved range.
- Products can now define a structured "Base unit of measure" — a
  maintained, per-organization list (mirroring Payment Terms) — instead
  of only a free-text field with a frontend-only suggestion list.
- Bill of Materials: a searchable "New recipe" button starts a recipe
  without first finding the product in the table, and every save is
  now kept as browsable, restorable version history.

### Fixed
- Bill of Materials screen: a long component label could wrap the
  delete button onto its own line below the quantity input instead of
  letting the picker truncate.
- Production order detail page: the "Mark as completed"/"Cancel order"
  confirmation popups could render off the right edge of the viewport,
  unclickable.
- `cmd/seed-demo` (internal demo-data tool, not part of the served
  application): assembly simulation now drives the real Production
  Order API instead of raw manual stock movements, gaining a real
  stock-availability check the old simulation never had.

## [3.19.6] - 2026-09-14

### Added
- A dedicated "Bill of Materials" screen (Master Data, next to Products)
  listing every finished-good product with its component count, flagged
  when a recipe is still missing — click through to a focused drawer to
  define or edit just that recipe, without opening the full product
  form. The product edit drawer keeps its own "Bill of Materials" card
  too, now with a link over to this screen.

### Fixed
- Dashboard "Outstanding invoices" card: the five summary figures
  (Current, 1-30/31-60/61-90/90+ days) could overflow horizontally into
  each other for a large organization's totals instead of wrapping.

## [3.19.5] - 2026-09-14

### Added
- Order detail page: a "Deliveries" card lists every outbound delivery
  already linked to the order (number, date, status), each linking
  through to the actual document — previously only reachable by
  searching the Deliveries list separately.
- Orders now automatically advance status as their linked deliveries
  ship and deliver: confirmed → shipped the moment the first delivery
  ships, shipped → delivered once every line item is fully covered by
  deliveries that have themselves reached "delivered." Cancelling a
  delivery deliberately does not revert the order's status backward.

## [3.19.4] - 2026-09-13

### Added
- Products list: filter by Type (Product/Service) and Category
  (Finished good/Component/Unclassified), alongside the existing
  search box — server-side, so it composes correctly with
  search/sort/pagination.
- Dashboard: filter by calendar year (Current year, Last year, or a
  few years further back), alongside the existing rolling "Last N
  months" window.

### Removed
- The invoice detail page's "View" toggle, which had done nothing
  since the 2026-09-08 PDF/Excel unification removed the client-side
  preview it used to show — it only hid the form and displayed a
  static "export to see the result" message. PDF/Excel export are one
  click away via the buttons already next to it.

## [3.19.3] - 2026-09-13

### Fixed
- A domestic (non-import-linked) purchase order, order, or inbound
  delivery has a `null` currency at the DB layer — the normal case, not
  bad data — but loading one rendered the Currency field completely
  blank instead of falling back to the organization's own currency, the
  way every other currency fallback on those pages already does.
- Trial Balance was the one accounting report still rendering raw
  numbers (`1234.56`) instead of formatted currency (`TND 1,234.56`),
  and ignoring the organization's configured decimal places.
- PaymentPanel showed amounts with 3 decimal places for TND (its ISO
  4217 minor unit) instead of the 2 decimal places the organization has
  configured — every other amount on the same invoice page already
  respected that setting.
- Products page formatted prices via the *browser's* locale rather
  than the app's own selected language, producing separator styles
  (e.g. "8.409,53") that depended on each viewer's OS settings; it also
  displayed no currency code, unlike every other money display in the
  app.
- Outbound Deliveries and Orders list pages ignored the organization's
  configured date format, unlike every other list page.
- The "Top 20" ranked bar charts (Sales by Client, Sales by Product,
  Purchases by Vendor) used a fixed height regardless of how many rows
  were shown, causing the charting library to silently hide overlapping
  category labels once a report neared 20 rows.

## [3.19.2] - 2026-09-12

### Changed
- Inventory's "Filter by product type" control moved from the Recent
  movements section to Stock levels, where it now also narrows that
  table (previously it had no effect there at all). Both tables share
  the same filter, and the Recent movements product picker now only
  offers products the current filter would actually match.

## [3.19.1] - 2026-09-12

### Added
- Imports can now define a serial-number range (prefix, start, end) —
  intended for a future production/assembly step that will validate
  produced units' serial numbers against the shipment they came from.

### Fixed
- A tab left open across a deploy could fail to switch UI language (or
  fail to load any other lazily-loaded chunk) with no way to recover
  short of a manual refresh, since its in-memory JavaScript still pointed
  at the previous build's now-gone chunk files. The app now detects this
  failure and reloads automatically.
- `cmd/seed-demo` (internal demo-data tool, not part of the served
  application): the demo organization's import-linked purchase orders now
  use foreign (China-based) vendors and USD, matching how import-sourced
  goods are actually modelled, instead of the same local vendors and
  currency as domestic purchasing.

## [3.19.0] - 2026-09-12

### Added
- Products can now define a Bill of Materials: a "finished" product's
  recipe of which "component" products, and how many of each, build one
  unit of it — editable from the product's edit drawer.

### Fixed
- `cmd/seed-demo` (internal demo-data tool, not part of the served
  application): finished-goods products can now actually be produced and
  shipped in seeded data via a simulated assembly step, so a seeded
  organization's Profit & Loss shows real Cost of Goods Sold instead of
  permanently empty expenses; and the tool's HTTP client timeout was raised
  so a `--reset` against a full-sized organization no longer times out
  mid-delete.

## [3.18.0] - 2026-09-12

### Fixed
- The Product column on every document's line items — invoices, orders,
  purchase orders, outbound/inbound deliveries, both the web app and the
  printed Excel/PDF exports — now shows the product's SKU instead of its
  name, since Description already carries the name; the two columns no
  longer show the same value twice.
- Product SKUs are now uppercased and trimmed on save, so two SKUs
  differing only by case can no longer coexist for the same organization.
- Inventory's "Filter by product" control is now positioned next to the
  "Recent movements" table it actually filters, instead of sitting far
  away from it next to an unrelated table.

### Changed
- Table columns across the app — and the printed document templates —
  now consistently right-align numeric/currency/quantity values and
  left-align text, identifiers, dates, and status, matching standard
  data-table conventions; a few existing columns that had drifted from
  this (a status column, a couple of action-menu columns) were corrected
  to match.
- The release Docker build's layer cache moved from GitHub Actions cache
  to the GHCR registry, fixing a permanent 0%-hit-rate cache leak that
  had been silently filling the repository's Actions cache quota on every
  tagged release.

## [3.17.0] - 2026-09-10

### Added
- Per-document-type page orientation (Portrait/Landscape) for Excel/PDF
  exports, set from a new control on each Document Templates settings
  card — overrides the template's own layout at export time, whether
  that's the embedded default or an org's own uploaded template.
- `cmd/seed-demo`: an imports generator (consolidated shipments that
  purchase orders link to, with landed cost spread across them) and
  locale-aware client/vendor master data driven by `--country`.
- Inventory's stock-levels view is now a searchable, sortable, paginated
  table instead of a card grid — usable at real product-catalog volume
  (hundreds of products).
- The currency dropdown, and other comparable `Select` fields, now
  support typing to filter.

### Fixed
- Invoice PDF/Excel exports no longer print a broken
  "Withholding tax (): " line for organizations that don't use Tunisia's
  withholding-tax feature — the line is now entirely blank when unset.
- Line-item Product/Description pickers no longer repeat the product's
  name in both columns, and the Product picker is now searchable by
  name or SKU.
- `cmd/seed-demo`'s AR/AP aging is more realistic over a long run (a
  small permanent bad-debt tail plus a larger slow-but-eventually-paid
  tail, instead of a flat never-paid rate that dominated the 90+ day
  bucket), and due dates now follow the organization's configured terms
  instead of a hardcoded default.

## [3.16.0] - 2026-09-10

### Security
- **Cross-organization foreign-key ownership validation** (issue #189, the
  follow-up gap flagged in 3.15.0's route-membership work): every
  create/update request body that references another organization's data
  by id — a fiscal period's fiscal year, an invoice's client/product/tax
  rate, a purchase order's vendor/import, a payment's document — is now
  checked to actually belong to the caller's own organization, closing the
  gap route-level membership gating alone didn't cover. Rolled out in 4
  PRs (fiscal/journal entries, sales-side documents, purchasing-side
  documents, master data + payments).

### Added
- Imports list now shows each import's linked purchase orders (clickable
  order-number tags) and committed value (sortable), backed by a new batch
  `GetImportSummaries` endpoint — one request per page load instead of one
  per row.
- `cmd/seed-demo`: a motorcycle-parts-assembler product catalog plus
  `--country`/`--currency` flags for generating demo data in a different
  locale.
- A Vitest + Testing Library component-test harness (`renderWithProviders`,
  `vitest.setup.ts`) with a first smoke test on `PaymentPanel` and on the
  invoice detail page.
- A batch endpoint for checking the caller's role across every organization
  at once, replacing a per-organization request.

### Changed
- Settings moved from a sidebar group into a header gear icon — same items,
  same visibility rules, one less permanently-expanded section in the
  sidebar.
- Document atoms (`clientsAtom`, `invoicesAtom`, etc.) are now typed against
  their real wire shapes instead of `any[]`, closing out issue #143.
- `PaymentPanel` and `StatusFlow` are now memoized — no more full re-render
  of either on every unrelated keystroke elsewhere on the page.

### Fixed
- The Import drawer's "Rate date" field was visually truncated inside its
  narrower layout — antd's `xl` column breakpoint sizes against the browser
  viewport, not the containing element, which only showed up once the field
  landed inside a Drawer rather than a full-width page.
- A skip-navigation link and aria-labels across icon-only controls
  (status-flow popover trigger, several form buttons) for basic screen
  reader/keyboard support (issue #159).
- A React 19 + Testing Library bug where a component suspending on a
  promise inside a test never recovered unless the render and the awaited
  promise were the exact same object inside one `act()` scope — root-caused
  against the upstream `testing-library/react-testing-library#1375` issue
  and fixed in this repo's own test harness.

## [3.15.0] - 2026-09-10

The headline fix: any authenticated user could previously read and write
**every** organization's data — every client, invoice, payment, journal
entry — through most of this app's ~150 API routes, since only a handful
of genuinely org-admin-scoped routes checked membership at all. This
release closes that hole completely, plus a round of testing-coverage and
CI reliability work that preceded it.

### Security
- **Every API route is now gated on organization membership** (issue
  #141). A user can only read or write data belonging to an organization
  they're actually a member of; org-admin-only actions (deleting/resetting
  an organization, managing members, closing a fiscal year, GL exports)
  still require an `admin`-role membership specifically, not just any
  membership. Enforced by a shared `orgAuthorized` middleware plus an
  AST-based test that fails the build if a future route is added without
  an explicit org-scoping decision. Verified with 98 automated cross-tenant
  test cases and a live manual check: revoking a user's membership locks
  them out on their very next request, with no stale token-baked role to
  fall back on.
- A known follow-up gap is tracked separately (issue #189, not yet fixed):
  membership gating proves the caller belongs to the organization they
  claim, but doesn't yet validate that every foreign-key id *referenced
  inside* a create/update request body (e.g. a fiscal period's linked
  fiscal year) belongs to that same organization.

### Added
- Vitest unit tests for currency and invoice utility functions.
- Go API handler tests covering core document domains (clients, vendors,
  invoices, orders, deliveries).
- Reset-behavior test coverage for organization data reset.
- `db.GetStockMovement(id)` — a previously-missing single-row getter for
  stock movements, alongside the list-only version that already existed.

### Changed
- `organizations/index.tsx`, a 1389-line component, split into a page plus
  four focused presentational components (list table, edit drawer, members
  panel, danger zone).
- Go test fixtures (`db` package) now clone a cached, pre-migrated golden
  database instead of running every migration fresh for each test — the
  `go` CI job dropped from a ~28-minute timeout budget to ~3.5 minutes of
  actual runtime. `db` package tests also run in parallel.

### Fixed
- The two remaining `react(purity)` oxlint warnings (impure `Date.now()`
  calls during render).
- CI: `actions/upload-artifact`/`download-artifact` bumped past their
  Node 20 deprecation warnings; the Docker build's optional Sentry
  auth-token secret no longer warns when unset.
- CI: the GHCR package-cleanup step had been silently doing nothing since
  PR #171 (GITHUB_TOKEN can't delete versions of a personal-account-owned
  package) — fixed with a dedicated `delete:packages` PAT and verified via
  a real throwaway release.
- CI: multi-arch Docker builds now run on native per-platform runners
  instead of emulation.

## [3.14.0] - 2026-09-09

A batch of fixes and hardening from a full triage of the automated
code-review backlog: a real (if narrow) organization-switching bug, several
security and correctness fixes on the Go API, frontend correctness fixes,
orphaned React-PDF component cleanup, and CI test coverage reporting.

### Fixed
- Switching organizations no longer falls back to a different organization
  and looks like it silently "reverted" when the organization fetch hits a
  transient error right after the switch — the app now only clears the
  selection once it's confirmed the organization is actually gone, not on
  any fetch failure.
- `api/users.go` handlers now select an explicit column list instead of
  `SELECT *`, and `updateUser` wraps its conditional updates in a single
  transaction instead of several independent statements.
- The login rate limiter now refuses new IP buckets once it holds 10,000
  entries, instead of growing unbounded.
- The backup-restore endpoint now explicitly rejects a `".."` path segment
  and validates the resolved path stays inside the backup directory, and
  several endpoints no longer leak raw internal error text to the client.
- Every `Content-Disposition` filename (invoice/PO/order/delivery/backup
  exports) is now sanitized against header injection via embedded quotes or
  newlines.
- A failed invoice save no longer silently clears the form's dirty flag —
  the save button-disable state now matches every other document type.
- Product pickers on invoice/order/delivery/purchase-order/inbound-delivery
  detail pages no longer rebuild their filtered list on every render.

### Changed
- `del()` in the frontend API client now has typed overloads for a 204 (no
  body) vs. a JSON response, instead of silently over-promising a body type
  that isn't actually returned server-side.
- Four unused legacy React-PDF components (purchase order, order
  confirmation, and two delivery-note variants) were removed now that every
  document type exports through the shared server-side Excel/PDF template
  engine. Invoice's own two React-PDF components stay — they're still used
  by the Organizations "Formatting" layout picker.

### Added
- CI now records Go test coverage (`-coverprofile`/`-covermode=atomic`
  alongside the existing race-enabled test run), prints a one-line summary,
  and uploads the full report as a workflow artifact.

## [3.13.0] - 2026-09-09

Multi-page Excel/PDF exports repeat their header on every page, every
document screen now identifies what kind of document it is, and a new tool
seeds a realistic demo organization for testing workflows end to end.

### Added
- A `seed-demo` tool (`cmd/seed-demo`) populates a demo organization with
  months of realistic, daily business activity — sales invoices, purchase
  orders, goods receipts, vendor bills, sales orders, deliveries, payments —
  by driving the real API, so there's something that looks like a real,
  aged business to validate a workflow or a new feature against.
- Excel/PDF exports for every document type now repeat the seller/buyer
  header and column labels on every page of a multi-page document, and show
  a "Page X of N" footer. Templates also support
  `{{export.generatedDate}}`/`{{export.generatedTime}}` placeholders for
  when the file was exported.
- Every document creation/edit screen (invoice, purchase order, order,
  incoming invoice, delivery, goods receipt) now shows its document type in
  the header, matching the icon and name already used on the corresponding
  list page.

### Fixed
- The invoice detail page's Delete button now matches the red "danger"
  styling already used by every other document type.
- An organization with a corrupted empty id — possible only from data
  created before an older bug fix — is no longer shown anywhere in the app;
  such a row made the organization switcher, its edit form, and its delete
  button silently unusable.

## [3.12.0] - 2026-09-09

Excel/PDF export now covers every document type in the app, and the
status-flow popover is easier to read.

### Added
- Incoming invoices (vendor bills), outbound deliveries (delivery notes),
  and inbound deliveries (goods receipts) can now export to Excel and PDF
  through the same custom-template engine invoices, purchase orders, and
  orders already used — completing template-based export across every
  document type. Settings → Document Templates gained upload/download/reset
  cards for all of them (Purchase Order and Order had the export capability
  already but were missing their Settings card until now).

### Fixed
- The status-flow popover on Purchase Orders/Orders no longer repeats
  "Cancelled" as a target on every row that can reach it — it's now
  summarized once at the bottom instead.

## [3.11.0] - 2026-09-08

Per-organization roles, working PDF export for custom invoice templates,
and a currency-display crash fix.

### Added
- Organizations now have real per-organization membership instead of a
  single global admin/user flag: each user can be an admin or a regular
  member of a specific organization, and org-scoped admin actions
  (deleting/resetting an organization, closing a fiscal year, exporting
  France FEC / Germany DATEV) now require admin membership in *that*
  organization rather than a global admin flag. A separate,
  narrower platform-admin flag still covers the handful of genuinely
  global actions (user management, backups, database restore,
  countries). New Members management UI in the Organizations edit
  drawer lets an org admin invite existing users by email, change
  roles, and remove members.
- Custom Excel invoice templates (Settings → Document Templates) can
  now export to PDF as well as Excel — previously Excel-only.

### Changed
- The runtime Docker image is now based on Debian instead of Alpine
  (~630MB larger) so the LibreOffice conversion behind the PDF export
  above actually runs in the shipped image, rather than 503ing.

### Fixed
- A blank or unrecognized currency code on a record could crash the
  whole page instead of falling back to a plain number.

### Security
- Closed a gap where any authenticated user could delete/reset an
  organization, close its fiscal years, or export its GL data
  regardless of whether they administered that organization — these
  actions now require admin membership in the specific organization,
  not just being logged in. (General read/write access to other
  organizations' day-to-day data is unchanged in this release —
  membership-based visibility across the rest of the app is a
  follow-up.)

## [3.10.0] - 2026-09-08

Standalone delivery clients, product categories, multi-currency aging,
China import landed-cost allocation, and per-organization Excel
document templates.

### Added
- Standalone deliveries (no linked order) can now record a client
  directly, instead of showing up anonymous on the list, detail page,
  and delivery-note PDF.
- Products can be marked "Component / intermediate" or "Finished good"
  (Category), so purchase-side pickers can exclude finished goods and
  sales-side pickers can exclude components. Defaults to unclassified
  and stays eligible everywhere, fully backward compatible.
- AR/AP Aging now shows the remaining balance in a document's own
  currency alongside the functional-currency total, for any invoice or
  bill in a foreign currency. Aging buckets stay functional-currency.
- New Imports feature (Purchasing) models a consolidated China shipment
  — one exchange rate, one freight cost, one customs cost per shipment
  — and allocates that landed cost into Inventory, proportional to each
  purchase order line's own vendor value, when goods are received. GRNI
  stays valued at vendor-only cost so a matching vendor bill still
  clears it exactly; the landed-cost markup posts to a new Import Costs
  Payable account instead.
- Organizations can now upload a custom Excel (.xlsx) template for the
  Invoice document (Settings → Document Templates), with placeholders
  for invoice/organization/client fields and the line-item table, and
  export any invoice through it. Falls back to a bundled default
  template when no override is set. Export is Excel-only for now — PDF
  conversion is implemented but not yet wired into the shipped image
  (see the Document Templates settings page for details).

## [3.9.0] - 2026-09-08

Tunisia invoice support: fiscal stamp duty, withholding tax, and a
pluggable PDF layout system.

### Added
- Fiscal stamp duty (timbre fiscal) and withholding tax (retenue à la
  source) can now be enabled per organization (Organizations →
  Accounting), independently of each other. The stamp is a flat charge
  added to the invoice total and posted to a configurable GL liability
  account; withholding tax is informational only, shown as a "Net amount
  due" figure and never affecting totals or GL postings.
- Invoices can now use a Tunisia-style PDF layout (Organizations →
  Formatting → Invoice layout), matching a local reference invoice
  format, alongside the existing default template. The layout choice is
  independent of the two settings above — either can be turned on
  regardless of which layout is active.
- Client/vendor VAT number field now labels itself "Matricule Fiscal
  (MF)" for Tunisia-based parties.

## [3.8.0] - 2026-09-07

Per-organization brand color theming, plus a second pass of drawer/dashboard
scroll reduction.

### Added
- Organizations can now pick an accent color from a curated, contrast-checked
  swatch set (Organizations → Appearance); it seeds the app's theme
  (`colorPrimary`) while that organization is selected, composing with the
  existing light/dark mode switch.

### Changed
- Reduced vertical scrolling across several drawers and the dashboard: the
  Organizations edit drawer's secondary sections (Logo, Banking, Address,
  E-invoicing, Formatting, Accounting) are now collapsed by default instead
  of always expanded, cutting a regressed ~1382px of overflow down to
  ~120px; the client/vendor drawers' single-field "Sales"/"Purchasing" cards
  were merged into Contact; the tax rate drawer moved to a two-column
  layout; and the dashboard/payment panel got tighter card/table spacing.

## [3.7.5] - 2026-09-07

Routine dependency-currency maintenance plus GitHub Actions resource
optimization; no user-facing behavior change.

### Changed
- Refreshed npm dependencies to latest: `antd` 6.6.0→6.6.3,
  `@react-pdf/renderer` 4.6.0→4.9.0, `@sentry/react`, `dayjs`, `jotai`,
  `react-pdf`, `react-router`, `pdfjs-dist` (6.2→6.3, catalog kept in
  sync with react-pdf so the PDF worker version can't drift), plus
  build-tooling bumps (`vite`, `@vitejs/plugin-react`, `oxfmt`,
  `oxlint`, `sass`, `tsx`, `@types/react-dom`).

### Performance
- CI's Go job was ~10 min of every ~10.5 min run — almost entirely a
  race-enabled test compile rebuilt from scratch. `setup-go` now caches
  the Go build/module caches across runs; CI also cancels superseded
  runs on a fresh push instead of duplicating the full test compile, and
  the Docker release build's layer cache is scoped and capped so a
  multi-arch build can't evict CI's Go cache from the shared actions
  cache budget.

## [3.7.4] - 2026-08-13

Concurrency/ledger, accounting-validation, frontend-reliability, and
performance/ops audit (`docs/audit-plan-2026-08-13.md`), plus a same-day
follow-up review of that round's own fixes for coverage gaps
(`docs/audit-plan-2026-08-13-fix-review.md`).

### Fixed
- Several GL-posting and status-transition paths could double-post or
  double-reverse a journal entry, or double-move stock, under concurrent
  requests against the same document: invoice/bill state changes, payment
  voids, fiscal year closing, draft journal entry deletion, and goods
  receipt/delivery/order/purchase-order status transitions now all
  re-verify their target row's state inside the same transaction that
  writes it, instead of trusting a read taken before the transaction
  opened.
- `UpdateAccount` could retype an account or toggle it between
  group/leaf while it already had posted journal history, retroactively
  reclassifying past P&L/balance sheet figures; it now refuses when the
  account has any usage.
- Overlapping open fiscal years/periods were allowed, and the period
  resolver's `LIMIT 1` with no ordering made which one applied
  non-deterministic; both are now rejected/ordered deterministically.
- The 3-way match report's "already invoiced" count included draft bills,
  disagreeing with GRNI clearing's own approved/paid-only definition and
  occasionally flagging a spurious variance.
- Line-item unit price/cost conversion from the frontend's float64 cents
  truncated toward zero instead of rounding, occasionally landing a cent
  off from the validated total.
- The invoice PDF preview leaked a resize listener and an object URL on
  every regeneration, and shipped a debug `console.log` in production
  builds.
- A failed save in the Products, Tax Rates, Clients, or Vendors drawer
  form (duplicate code, FK violation, server error) silently closed the
  drawer and discarded the user's input instead of keeping it open.
- The Users settings page used a module-level Jotai atom for drawer
  state, the one remaining page violating this app's drawer/modal
  local-state rule (risk of an orphaned mask freezing the UI).
- `CreateInvoice`/`CreateDelivery`/`CreateOrder`/`CreateOrganization`/
  `CreateTaxRate` now guard a client-supplied empty `id`, which would
  otherwise insert an empty-string primary key.
- The inventory-accounting-defaults backfill could permanently skip an
  organization that had exactly one of its four GL default accounts set
  manually, leaving the other three unset forever.
- The backup scheduler could mistake a partial file left by a failed
  `VACUUM INTO` for a completed backup and silently stop retrying;
  retention cleanup now only ever touches files this app itself created.

### Security
- `X-Forwarded-Proto` was trusted unconditionally, which could mark a
  session cookie `Secure`/send HSTS on a misconfigured plain-HTTP
  deployment; it's now only honored from a configured trusted proxy, the
  same trust boundary already applied to `X-Forwarded-For`.
- OIDC login now rejects sign-in when the provider's `email_verified`
  claim is present and `false`, instead of provisioning the account
  regardless.

### Performance
- Added a missing index on `journal_entries.fiscalYearId`, used by
  fiscal year closing, both GL exports, and every GL report.
- OIDC first-login password hashing no longer runs while holding the
  global write lock, which previously stalled all other API traffic for
  the duration of a bcrypt hash on every first sign-in.

## [3.7.3] - 2026-08-13

Routine dependency-currency maintenance from a security audit; no
user-facing behavior change.

### Security
- Bumped `golang.org/x/crypto`, `golang.org/x/text`, and
  `modernc.org/sqlite` to their latest patch versions.
- Refreshed npm dependencies to latest, including `pdfjs-dist` (5→6) and
  `@babel/core` (7→8).

## [3.7.2] - 2026-08-09

### Fixed
- The v3.7.1 spacing fix between the wordmark and version label was too
  subtle to read as a visible gap once rendered with the actual version
  string; widened it further.

## [3.7.1] - 2026-08-09

### Fixed
- The sidebar's version label sat flush against the FaturaCloud wordmark
  with no visible gap; increased the spacing between them.

## [3.7.0] - 2026-08-09

### Added
- The sidebar now shows the running app version next to the FaturaCloud
  wordmark, fetched from the existing `GET /api/version` endpoint.
- A new organization created with Country "Germany" or "France" now seeds a
  curated starter chart of accounts drawn from that country's real,
  citable statutory numbering — SKR04 (Standardkontenrahmen 04) for
  Germany, Plan Comptable Général for France — instead of the generic
  placeholder chart every organization got before. SKR04 codes double as
  DATEV account numbers, so the existing DATEV exporter works out of the
  box for a German organization. Every other country is unaffected.

## [3.6.1] - 2026-08-09

Follow-up to a security/dependency/i18n audit of the Reporting menu and
recent GL work (`docs/audit-plan-2026-08-09.md`).

### Fixed
- The Reporting menu's endpoints (Revenue Trend, Sales by Client/Product,
  Purchases by Vendor, Tax Summary) could run an unbounded aggregate over an
  organization's entire document history if called with no date range.
  A missing start date now defaults to a 5-year lookback instead of staying
  unbounded.
- Reporting and dashboard chart tooltips showed the raw field name
  ("revenue"/"spend") instead of a translated label.
- The Revenue Trend report's table view rendered the month column as a raw
  "YYYY-MM" string instead of a locale-formatted month name.

### Security
- Pinned all GitHub Actions in CI/release workflows to commit SHAs instead
  of floating version tags.
- Bumped the Docker runtime base image from Alpine 3.21 to 3.24.

## [3.6.0] - 2026-08-09

A new Reporting menu with sales/purchasing analytics, deliberately kept
separate from Accounting's GL-derived reports since the two are computed
from different sources and aren't expected to reconcile without that
context.

### Added
- **Reporting menu**: Revenue Trend, Sales by Client, Sales by Product,
  Purchases by Vendor, and Tax Summary — computed directly from source
  documents (invoices, incoming invoices) with a real date range and no
  top-10 cap, rather than the Dashboard widget's fixed rolling window.
- **Tax Summary**: output VAT (sales) vs input VAT (purchases), grouped by
  tax rate, including zero-rated/exempt turnover that a GL posting would
  otherwise omit.

### Changed
- The Dashboard's revenue/top-client/top-product queries now share the same
  underlying functions as the new Reporting endpoints, so the two never
  drift apart.

## [3.5.0] - 2026-08-09

A full double-entry general ledger, closing the gap between FaturaCloud's
sales/purchasing documents and real bookkeeping — chart of accounts through
statutory export, plus inventory/COGS integration.

### Added
- **General ledger core**: chart of accounts, journals, fiscal years/periods,
  and journal entries with post/reverse. A single balance-enforcing choke
  point guarantees every posted entry balances and blocks posting into a
  closed fiscal year.
- **Auto-posting**: invoices and vendor bills post and reverse GL entries
  automatically on state change. A payments ledger supports partial
  payments, one payment settling multiple documents, and realized FX
  gain/loss computed against each document's own frozen exchange rate.
- **Reports**: trial balance, profit & loss, balance sheet, AR/AP aging, and
  inventory valuation — all computed live from journal lines, never cached.
- **Fiscal year closing**: rolls revenue/expense accounts into retained
  earnings (irreversible, admin only).
- **Statutory export**: France FEC and Germany DATEV Buchungsstapel (EXTF),
  both admin-only downloads gated by fiscal year; DATEV's format was
  cross-verified against two independent open-source implementations plus a
  real example file.
- **Inventory / COGS integration**: goods receipts accrue GRNI (Goods
  Received Not Invoiced); vendor bills clear it and capitalize stock-tracked
  purchases to Inventory instead of expensing them immediately; shipments
  recognize COGS (weighted-average cost, or specific-identification for
  serialized units); manual stock adjustments post a GL trace. The new
  Inventory Valuation report compares the GL's Inventory balance against
  independently computed stock value.

## [3.4.1] - 2026-08-03

### Fixed
- Product unit words ("hour", "day", "week", "month", "piece") were
  hardcoded in the product form's Unit dropdown and re-displayed raw on
  the products list and inventory grid regardless of the active locale —
  they bypassed LinguiJS extraction entirely rather than being untranslated
  entries in the catalog. Now translate correctly in German and French,
  same as everywhere else in the app. Two hardcoded error messages in the
  invoice PDF-preview panel and a hardcoded "Tax" fallback label got the
  same fix.

## [3.4.0] - 2026-08-03

Per-unit serial number tracking for stock-enabled products, plus a currency
field layout fix across purchase orders and goods receipts.

### Added
- **Serial number tracking**: a stock-enabled product can now be marked as
  individually serialized. Manual stock movements, goods receipts, and
  deliveries for a serialized product require exact serial numbers on
  in/out movements instead of a bare quantity, posting one stock movement
  per physical unit rather than one aggregate row per line. A product's
  serial history is available per unit, with in-stock status computed from
  its latest movement rather than stored. Toggling serialization is
  blocked in either direction while a product's stock is non-zero, since
  either direction would strand the registry against untracked stock.

### Fixed
- Purchase orders and goods receipts gave the Currency field its own
  dedicated row alongside the (usually hidden) exchange rate fields — when
  the document currency matched the organization's, that row rendered
  nothing but a lone dropdown with most of the row empty. Currency now
  shares its header row with the document's other fields on every
  document page, and the exchange rate row only appears when there's
  actually a conversion to show.

## [3.3.0] - 2026-08-02

Closes the last gap in 3.2.0's multi-currency rollout, tightens a couple of
delete guards, and fixes a backlog of missing/broken translations.

### Added
- **Order exchange rate**: orders got a currency column in 3.2.0 but were
  missed when `exchangeRate`/`exchangeRateDate` were added to every other
  document — a foreign-currency order had no way to record its conversion to
  the organization's currency. Orders now go through the same rate
  validation/prefill as purchase orders and incoming invoices.

### Fixed
- Deleting a stock movement generated by a shipped delivery or a received
  goods receipt bypassed those documents' own cancel-first guards and could
  desync `stockQuantity`/average cost from a document that still claims it
  happened. Blocked, same as deleting the document itself.
- A paid incoming invoice (vendor bill) could be deleted outright, silently
  dropping it from other invoices' double-billing check against the same
  order/receipt line — mirrors the existing guard on sales invoices.
- German and French translations had gone stale since before 3.2.0 (extraction
  wasn't re-run after that release): the org data-reset feature, the
  exchange-rate fields on purchase orders/incoming invoices, and the order/
  delivery status labels all fell back to raw English. Backfilled, plus three
  form fields that bypassed translation entirely.
- The delivery note and order confirmation PDFs never actually used the i18n
  they imported — every label was hardcoded English regardless of locale.
  Both now translate like the invoice and purchase order PDFs.

## [3.2.0] - 2026-08-02

Multi-currency support across master data and documents, plus a per-organization
data reset tool.

### Added
- **Multi-currency support**: organizations get a currency + decimal-precision
  setting (precision defaults from the currency, e.g. JPY → 0, BHD → 3, still
  user-overridable); clients get a default currency (mirroring vendors); orders,
  purchase orders, and incoming invoices all get a currency picker (incoming
  invoices' free-text currency field is now a proper picker). Invoices, purchase
  orders, incoming invoices, and goods receipts gain `exchangeRate`/
  `exchangeRateDate` fields (1 unit of document currency = `exchangeRate` units
  of organization currency), manually entered and frozen at save time, prefilled
  from the last rate used for that currency pair. Goods-receipt unit costs
  convert to organization currency before feeding `stockMovements`/average
  cost; 3-way matching and dashboard aggregates (revenue, outstanding, top
  clients/products) now compare/sum in organization-currency terms rather than
  mixing raw amounts across currencies — resolving the mixed-currency
  limitation called out in the 3.1.0 Dashboard notes above.
- **Per-organization data reset** (Organizations page, admin only): a "Danger
  zone" section with **Master data** (clients, vendors, products, tax rates)
  and **Transactional data** (invoices, orders, deliveries, purchase orders,
  goods receipts, incoming invoices, stock movements) checkboxes to wipe an
  organization's records without deleting the organization itself. Selecting
  master data always includes transactional data, since clients cascade onto
  invoices and vendors are referentially protected against purchasing
  documents. Resetting transactional data also zeroes the invoice number
  counter and product stock quantities.

### Fixed
- Invoice detail page formatted every amount using the organization's currency
  instead of the invoice's own.

## [3.1.0] - 2026-07-27

Tier 4 of the UI-consistency plan: server-side scale for Products/Inventory,
and a new Dashboard page.

### Added
- **Dashboard** (`/dashboard`) — a new standalone top-level page (not nested
  in a sidebar group) with revenue over time, outstanding invoices aged into
  buckets (Current, 1-30, 31-60, 61-90, 90+ days), stock valuation, and top
  clients/products by revenue, over a selectable 3/6/12/24-month window.
  "Revenue" is defined consistently as `sent`/`paid` invoices only. First use
  of a charting library (`@ant-design/plots`) in this app, chosen for its
  built-in antd dark-mode theming. Known limitation: totals sum naively
  across an organization's invoices regardless of currency — there is no
  currency-conversion logic anywhere in this codebase, so a mixed-currency
  organization's totals are not currency-converted.
- Server-side pagination, search, and sorting for the Products and Inventory
  (stock movements) list pages, replacing full-table client-side fetch and
  filtering — the five line-item product pickers elsewhere in the app
  (invoices, orders, deliveries, purchase orders, inbound deliveries)
  continue to receive the complete, unpaginated product list unaffected.

## [3.0.0] - 2026-07-26

A large release spanning e-invoicing groundwork, a PDF redesign, and a full UI
consistency pass across the app (master-data forms, settings, and all six
document detail pages now share the same layout and line-item table
components). **One breaking change**: the free-text address field is gone
(see Removed).

### Removed
- **BREAKING:** the free-text `address` field on clients, organizations, and
  vendors has been removed from the API and the database — structured
  `street`/`house_number`/`postal_code`/`city`/`country_code` fields (added
  for e-invoicing) are now the single source of truth everywhere (forms,
  lists, PDFs). **Migration:** on upgrade, any existing free-text address with
  no structured data yet is best-effort backfilled into `street`; this is a
  one-time backfill, not a parser, so review addresses on multi-line legacy
  records after upgrading. The column drop cannot be reversed without data
  loss
- Duplicate Logo card removed from Settings → Invoice — Organizations → edit
  already covers the same upload/delete for every organization, and the
  removed card's caption wrongly implied a per-invoice override that never
  existed

### Added
- **Country-aware e-invoicing** — `GET /api/invoices/{id}/e-invoice` renders
  an invoice as an EN 16931 UBL 2.1 XML document, profile resolved from the
  **buyer's** country (falling back to the seller's when unset): `"DE"` gets
  XRechnung 3.0 (CustomizationID + mandatory buyer reference), every other
  country gets a generic EN 16931 core profile rather than a guessed CIUS.
  Peppol BIS Billing 3.0, Tunisia's TEIF/TTN, and ZUGFeRD are explicitly out
  of scope — see `CLAUDE.md` for why. No EN 16931 validator is available in
  this environment; validate externally before relying on this for real B2G
  submission
- **Redesigned PDF documents** — invoice, purchase order, order confirmation,
  and delivery note now share a dark header block, boxed party cards, and a
  dark table header with striped rows. Invoices additionally get a SEPA
  payment QR code (EPC069-12 "GiroCode"), shown for EUR invoices on an
  organization with an IBAN set
- **Organization logo** moves to dedicated `GET/POST/DELETE
  /api/organizations/{id}/logo` endpoints (raw bytes, sniffed content type,
  2 MB cap) instead of a base64 blob inside the organization JSON, and gains
  an upload card on the Organizations list edit drawer, not just Settings
- **Country activation picklist** (Settings → Countries, admin-only) — every
  ISO 3166-1 alpha-2 country can be individually activated; the Client,
  Vendor, and Organization country fields become a `Select` scoped to the
  active set instead of free text, with names resolved via
  `Intl.DisplayNames` (no translation table to maintain)
- **Product is now required on new line items** across invoices, purchase
  orders, orders, and both delivery types (incoming invoices excluded — they
  have no manual product picker). Applies only to newly added lines; existing
  saved lines aren't retroactively required to have one. Invoice line items
  also now actually persist their product link (`invoiceLineItems` was
  missing the column entirely, silently discarding it on save)
- **Unified line-item table** — all six document detail pages (invoices,
  orders, deliveries, purchase orders, inbound deliveries, incoming invoices)
  now share one config-driven `LineItemsTable` component instead of six
  hand-rolled copies that had drifted apart on column order, labels, and
  affordances. Cell inputs stay borderless until hovered or focused; the
  drag-to-reorder handle (invoices only) moved into the row-number column,
  visible on row hover or keyboard focus
- **Responsive layout** for master-data drawers (clients, vendors, products),
  Settings → Invoice, and every document detail page's header fields — none
  of these reflowed below their designed desktop width before; they now stack
  to fewer columns down to phone width

### Changed
- Invoices now lead with **Product**, matching purchase orders, orders, and
  both delivery types (previously the only document leading with Description)
- Toasts and confirm dialogs (`message.*`, `Modal.confirm`) now render with
  the active theme — previously always light-styled regardless of dark mode,
  since antd's static APIs can't see `ConfigProvider`'s theme context

### Fixed
- Settings → Invoice's Save button is now reachable via a sticky footer,
  matching every other edit screen — previously the only Save button in the
  app with no sticky affordance, scrolling out of view below ~750px viewport
  height
- Delivery line items are now frozen (matching the server's existing rule)
  once a delivery is shipped or delivered — previously the UI let you edit
  and hit Save only to get a 409, with no prior indication the fields were
  off-limits
- Order and delivery confirmation PDF pages had the same infinite-fetch-loop
  bug already fixed for invoices/purchasing pages in 2.2.1/2.2.2, just not yet
  hit by testing — same cause, same `loadable()`-based fix, now replaced
  repo-wide by a non-deprecated userland implementation

## [2.2.2] - 2026-07-25

### Fixed
- Purchase order, goods receipt, and incoming invoice detail pages had the
  same infinite fetch loop as the v2.2.1 invoice fix (#31), just not yet
  confirmed by reproduction — opening an existing record hung indefinitely
  instead of rendering. Same cause and same fix, applied to all three

## [2.2.1] - 2026-07-25

### Fixed
- Invoice details page (`/invoices/{id}`) hung indefinitely on load, stuck
  re-fetching the invoice and its line items in an infinite loop instead of
  ever rendering. Caused by reading an async Jotai atom in a way that
  suspended the app's top-level route boundary on every update

## [2.2.0] - 2026-07-25

Adds the buy-side mirror of FaturaCloud's existing sell side: vendors, purchase
orders, goods receipts, and incoming invoices with 3-way matching. Non-breaking.

### Added
- **Vendors** — new master data alongside clients, with the same fields (address,
  emails, VATIN, …) plus default currency and payment terms. A vendor can't be
  deleted while any purchase order, goods receipt, or incoming invoice still
  references it
- **Purchase orders** — draft → confirmed → received → cancelled, server-numbered
  (`PO-0001`, …), with a translated PDF (with prices) to send to the vendor. Each
  line shows quantity received to date against quantity ordered
- **Goods receipts** (inbound deliveries) — recording a receipt posts incoming
  stock movements and, unlike shipping stock out, needs no availability check;
  cancelling a received receipt reverses those movements but is blocked if the
  goods have since been shipped out on an outbound delivery, which would drive
  stock negative. Receipts can be created standalone or prefilled from a purchase
  order's outstanding quantities
- **Moving-average product costing** — `products.unitCost` is now derived by
  replaying a product's full stock-movement history (`db/product_cost.go`)
  instead of being a hand-typed number nobody could trust. Costed receipts move
  the weighted average; uncosted inflows and all outflows move at the current
  average without changing it. A product with no costed purchase history keeps
  whatever cost was typed into it
- **Incoming invoices** (vendor bills) with **3-way matching** — each line is
  compared against what was ordered and what was actually received, computed on
  read so it can never go stale. Approving an invoice is blocked while any line
  has an unresolved variance (over-billed, over-received, price mismatch)
  unless explicitly overridden with a required reason; a draft can still be
  saved with variances so they can be investigated first. Match tolerances are
  configurable per organization under Settings → Invoice
- New **Purchasing** sidebar group: Purchase Orders → Goods Receipts → Incoming
  Invoices

## [2.1.0] - 2026-07-25

### Security
- Bumped `react-router` 8.2.0 → 8.3.0, patching a CSRF bypass that allowed action execution before the framework's 400 response ([GHSA-qwww-vcr4-c8h2](https://github.com/advisories/GHSA-qwww-vcr4-c8h2))
- Response security headers now match STBVirement's baseline: added `Permissions-Policy` and a CSP `form-action 'self'` directive, and switched `Referrer-Policy` to `strict-origin-when-cross-origin`

### Changed
- Header layout unified with STBVirement: the organization selector moved to the left (next to the sidebar toggle), and the right-side controls now appear in the same order on both apps — theme toggle, language, then user/logout

## [2.0.0] - 2026-07-19

A follow-up audit (security, UI, performance, dependency freshness) building on the
1.2.x backend hardening, a reduction of the supported-language set, and a rework of
how sessions are authenticated. Two breaking changes relative to 1.2.x: the
supported-language reduction and the move to cookie-based session authentication
(see Removed and Security).

### Removed
- **BREAKING:** supported languages reduced to English, German, and French. The eight other locales (en-GB, Estonian, Finnish, Greek, Dutch, Portuguese, Swedish, Ukrainian) and their translation catalogs have been removed. A user who had selected one of the removed languages falls back to English on next load — no data, API, or configuration change is required

### Security
- **BREAKING:** session authentication now uses an httpOnly, `SameSite=Lax` cookie (`fc_token`) instead of a JWT in `localStorage` with an `Authorization: Bearer` header. Because page JavaScript can no longer read the token, an XSS flaw can no longer exfiltrate a session. State-changing requests (POST/PUT/PATCH/DELETE) now require a custom `X-CSRF-Protection` header, which the browser will only attach for same-origin requests — a stateless CSRF defense. The OIDC callback sets the cookie and redirects to `/` rather than passing the token in a URL fragment. **Migration:** all existing sessions are invalidated on deploy and users simply log in again; any non-browser API client must switch from the `Authorization` header to the cookie plus the `X-CSRF-Protection` header
- HSTS: on HTTPS requests the server now sends `Strict-Transport-Security` (`max-age=63072000; includeSubDomains`), so once a browser has loaded the app over HTTPS it refuses to downgrade to plain HTTP. The header is only emitted for requests that arrived over HTTPS, so plain-HTTP LAN deployments are unaffected
- Request bodies are now size-capped (10 MiB) on every JSON endpoint, including the unauthenticated login endpoint, closing a memory-exhaustion vector — previously only the database-restore upload was bounded
- Invoice state is validated server-side against the allowed set on create and on the state-change endpoint, and can no longer be set through a plain `PUT` — mirroring the order/delivery hardening from 1.2.x
- Issued JWTs are now bound to this application via issuer/audience claims, enforced on every request, so a token minted for another service that happens to share the signing secret is rejected (invalidates outstanding tokens once — users simply log in again)
- Source maps are no longer shipped in the deployed image: the Go binary embedded ~14 MB of maps that exposed the full original TypeScript source at `/assets/*.js.map`. They are now uploaded to Sentry at build time and deleted from the artifact
- `jotai-devtools` (which pulled in a vulnerable `jsondiffpatch`) moved to dev-only dependencies, taking the advisory out of the production dependency tree

### Added
- Overdue invoices are now visually flagged in the invoices list: a sent (unpaid) invoice past its due date shows its due date in a danger color with an "Overdue" tooltip
- Per-account login rate limiting: login attempts are now throttled per email address in addition to per source IP, so rotating source addresses can no longer grind a single account's password unchecked
- Dependency vulnerability scanning in CI — `govulncheck` on the Go module (call-graph aware) and `pnpm audit --prod` on the frontend

### Changed
- German and French translations are now complete (zero untranslated strings against the English source)
- Much faster initial load: the frontend is now route-code-split, so the login screen no longer downloads the PDF-rendering stack, drag-and-drop, and every settings page up front — the main bundle dropped from ~1.19 MB to ~190 kB gzipped, and the PDF engine loads only when an invoice is opened
- List tables (invoices, orders, deliveries, clients, products, tax rates, organizations, users) are now paginated instead of rendering every row at once
- Upgraded Ant Design 5 → 6
- Typed the frontend API layer and list-page table callbacks against shared domain models, removing pervasive `any` and catching several latent null-handling bugs at compile time (internal; no behavior change)
- Dependency upgrades: react-pdf 9→10 (with pdfjs 4→5, picking up upstream PDF.js security fixes), react-router 7→8, TypeScript 5.9→7, and routine minor/patch bumps across Lingui, Sentry, Vite, and the Go modules

### Fixed
- Invoice state is now consistent across the app: the list filter, the state dropdown, and the details page share one vocabulary (draft / sent / paid / cancelled). Previously a cancelled invoice could render as a raw untranslated tag, the list filter offered a dead "Confirmed" option and no way to filter "Sent", and the state labels went stale after switching language
- The organizations list no longer ships each organization's logo image — a potentially multi-MB payload that was re-downloaded on every login/refresh for organizations the user wasn't even viewing

## [1.2.6] - 2026-07-12

### Fixed
- OIDC login no longer silently demotes the last active admin: `provisionOrSyncUser` re-syncs a user's role from the IdP's `groups` claim on every SSO login, and previously did so unconditionally — a token missing the claim (or not mapping to `OIDC_ADMIN_GROUP`) could strip the only admin account of its role with no safeguard, unlike the local admin-user endpoints which already refuse to demote the last admin. The SSO sync path now applies the same guard: it logs a warning and leaves the role untouched instead

## [1.2.5] - 2026-07-12

A full security and robustness audit of the backend, database layer, and Docker/CI
setup, plus everything shipped as untagged v1.2.3/v1.2.4 builds.

### Added
- CI workflow that runs `go vet`, `go test -race`, and the frontend lint/build on every push and pull request — previously the only workflow was the tag-triggered Docker image publish
- Content-Security-Policy header on all responses; backup files/directories are now created with owner-only permissions instead of world-readable

### Fixed
- Eliminated a data race on the database handle: every request now holds a read lock for its duration, and a failed database restore no longer leaves the app running with a nil database handle — it validates the upload before swapping and rolls back to the pre-restore safety backup on failure instead of bricking the process
- Delivery and order status can now only change through their dedicated PATCH endpoints, with transitions validated server-side; `PUT` requests can no longer set `status` directly (which previously bypassed stock adjustments and allowed shipping the same delivery twice), and line items of an already-shipped delivery can no longer be edited
- Deactivating or deleting a user now revokes their existing session immediately instead of leaving their token valid until it expires (up to 24h later)
- `updateUser`: a role-only change is no longer silently dropped, role is validated, an admin can no longer demote or deactivate their own account, and updating a nonexistent user now returns 404 instead of an empty 200
- Login no longer leaks via response timing whether an email is registered; new users now require a valid email and an 8+ character password
- Delivery creation and line-item replacement are now transactional; delivery numbers are derived from the highest existing number instead of a row count, so deleting a draft delivery can no longer cause the next one to collide with it
- Database errors during user management are now handled and logged instead of silently discarded; "email already exists" is only returned for an actual conflict, not any insert failure
- API error responses no longer echo raw JSON-decoder messages back to the client
- Added the missing down-migration for the orders table
- Unmatched `/api/*` paths now return a JSON 404 instead of the SPA's `index.html`; directory paths under the embedded static assets no longer render a listing
- Restricted organization deletion — which cascade-deletes all of its clients, invoices, orders, and deliveries — to admins
- Invoice `total`/`taxTotal`/`subTotal` are now recomputed and validated server-side against the line items before every create/update and rejected on mismatch, instead of trusting client-supplied totals verbatim
- Docker images were missing `public/` (logos, favicons), which fell through to the SPA fallback; completed the English, French, and German translation catalogs, including strings added by OIDC SSO login that were never extracted

### Changed
- Docker builds now cross-compile the frontend/backend stages instead of QEMU-emulating them, cutting CI build time from ~26 minutes to under a minute

## [1.2.2] - 2026-07-05

### Fixed
- `docker-compose.yml` now bind-mounts a `./data` subfolder next to the compose file instead of a named Docker volume, so the SQLite database and backups are easy to find, back up, and copy between hosts; the container's non-root user is now a fixed uid:gid (1000:1000) so the host directory can be chowned to match ahead of time — see `deploy.md` for setup and migration steps
- The login rate limiter no longer collapses into one shared bucket for every client behind a reverse proxy (it previously keyed on the direct TCP peer, which is the proxy's own address for every request). A new `TRUSTED_PROXIES` env var lets it read the real client address from `X-Forwarded-For`, but only when the direct peer matches a configured trusted proxy, so an untrusted client can't spoof the header to dodge rate limiting

## [1.2.1] - 2026-07-04

### Added
- Sentry error tracking is now wired to a real project (DSN via the `VITE_SENTRY_DSN` build-arg, off by default) instead of a dummy placeholder; the published GHCR image ships without a DSN so third-party deployments don't report into this project's Sentry account. Source-map upload (`vite.config.ts`) now tags releases with the same version string the running app reports, so uploaded maps actually match reported events — previously they were always tagged `"development"` since `GITHUB_SHA` never reached the Docker build

## [1.2.0] - 2026-07-04

### Added
- Sidebar groups (Sales, Inventory, Master Data) are now collapsible/expandable, matching the existing Settings behavior — the active group auto-expands based on the current page
- Two new stock movement types for recording physical stock count / assessment discrepancies directly: "Stock count — surplus found" and "Stock count — shortage found", alongside the existing generic Adjustment type
- OIDC single sign-on: FaturaCloud can now authenticate against Authelia or any standards-compliant OIDC provider (Authorization Code + PKCE), with local email/password login always kept as a fallback. Off by default (`OIDC_ISSUER_URL` unset); see `docs/oidc-sso.md`
- `docker-compose.oidc.yml` simplified to route through Nginx Proxy Manager directly (no Traefik in the homelab-auth stack anymore); adds an `extra_hosts`/`NPM_LAN_IP` fix for a NAT-hairpin issue in the OIDC token-exchange call — see `docs/oidc-sso.md`'s Docker/deployment section
- Deliveries created from an order now pre-fill line items with the outstanding (not-yet-delivered) quantity per line, so a single order can be fulfilled across multiple full or partial deliveries
- Marking a delivery as shipped validates and reduces inventory for stock-tracked products, rejecting the transition with a descriptive error if stock is insufficient; cancelling an already-shipped delivery restores it via a reversing stock movement, both referenced by the delivery number
- Standalone deliveries (not linked to any order) can now pick a product per line item and get the same stock validation and movements as order-linked deliveries
- Order line items show a "Delivered X / Y" indicator reflecting quantity already fulfilled across all deliveries
- Deleting a shipped or delivered delivery is blocked — cancel it instead, which restores stock
- Products now require a unique product code (SKU); the New Product form proposes one from the product name and adjusts it automatically if it collides with an existing code. Existing products without a code were backfilled. The code is now shown wherever products are selected (orders, deliveries, stock movements, inventory) and on order confirmation / delivery note PDFs
- Invoice line items now have a product picker that fills in description, unit price, and default tax rate, matching orders and deliveries

### Fixed
- Creating an organization without a code no longer fails with a database constraint error
- The invoice PDF (both the download button and the in-place preview) always failed to render because it referenced font files that don't exist in the repo; it now uses the same built-in fonts as the order/delivery PDFs
- An invoice PDF with no due date set showed "Invalid Date" instead of a blank/dash

## [1.0.0] - 2026-06-23

Initial release of FaturaCloud — a web-based invoicing application that runs as a
single Docker image (Go HTTP server + embedded React frontend + SQLite).

### Features

#### Authentication & Users
- JWT authentication (HS256, 24-hour expiry) with Bearer token stored in `localStorage`
- Login page with per-IP rate limiting (10 attempts per minute)
- User management — admin-only page to create, edit, deactivate, and delete users
- Two roles: `admin` (full access) and `user` (standard access)
- First admin auto-created on startup from `ADMIN_EMAIL` / `ADMIN_PASSWORD` env vars

#### Organizations
- Full CRUD with a standalone list page and drawer form
- Fields: name, code (short uppercase identifier), email, phone, address, VAT, IBAN, BIC, logo
- Formatting preferences: currency, decimal places, date format, invoice number format, due days, overdue charge
- Multiple organizations supported; active org selected from header dropdown

#### Clients
- Full CRUD with search and sortable table
- Fields: name, code, email, phone, address, VAT, IBAN, BIC

#### Invoices
- Full invoice lifecycle: `draft` → `sent` → `paid` (cancel at any stage)
- Configurable invoice number format (e.g. `#{number}`, `{year}-{number}`, `{clientCode}-{number}`)
- Line items with description, quantity, unit price, tax rate, and drag-and-drop reordering
- Per-line tax rates with support for multiple rates on one invoice
- Overdue charge percentage field
- Client-side PDF generation via `@react-pdf/renderer` with logo, parties, line items, tax breakdown
- In-place PDF preview (view mode)
- Invoice duplication
- Cancel invoice action

#### Orders
- Full order lifecycle: `draft` → `confirmed` → `shipped` → `delivered` (cancel at any stage)
- Line items with product lookup (auto-fills description and unit price), quantity, unit price
- Order confirmation PDF export
- "New delivery" button links directly to the outbound delivery form pre-filled with the order

#### Outbound Deliveries
- Linked to orders (one order → many deliveries for partial fulfilment)
- Status: `draft` → `shipped` → `delivered` (cancel at any stage)
- Line items: description, quantity, unit — no prices shown on delivery documents
- Auto-generated delivery numbers (`DEL-0001`, `DEL-0002`, …)
- Delivery note PDF export (with signature areas, no prices)

#### Products & Inventory
- Products entity: physical products and services with name, price, stock tracking
- Stock movements with signed-delta storage (positive = in, negative = out/adjustment)
- `stockQuantity` always recomputed as `SUM(quantity)` across all movements
- Inventory page: record stock in, out, and adjustments with notes

#### Tax Rates
- Per-organization tax rates with name and percentage
- One rate can be marked as default and applied automatically to new line items

#### Backup & Restore
- Manual SQLite snapshot download
- File-based restore via multipart upload
- Automatic backup scheduler — configurable hour and retention count
- Backup history page — list stored backups with size, date, and one-click named restore

#### UI & UX
- Sidebar navigation grouped into: **Sales** (Invoices, Outbound Deliveries, Orders), **Inventory**, **Master Data** (Clients, Products, Organizations), **Settings**
- All create/edit forms use right-side Ant Design drawers
- Settings pages use Card-based layout
- Logged-in user shown in header with logout button; admin badge for admin users

#### Internationalisation
- 11 locales: English (en), English UK (en-GB), German (de), Estonian (et), Finnish (fi), French (fr), Greek (el), Dutch (nl), Portuguese (pt), Swedish (sv), Ukrainian (uk)
- LinguiJS with `.po` translation files; locale stored in `localStorage`

#### Infrastructure
- Single Docker image: three-stage build (node → golang → alpine)
- SQLite database; migrations applied automatically on startup
- `GET /api/version` returns the build version (injected via `--build-arg VERSION`)
- Sentry frontend error tracking and user feedback modal
