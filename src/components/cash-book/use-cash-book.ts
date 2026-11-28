import {
  useEffect,
  useMemo,
  useRef,
  useState,
  type KeyboardEvent as ReactKeyboardEvent,
} from "react";
import { App, Form, type FormInstance } from "antd";
import { useAtomValue, useSetAtom } from "jotai";
import { t } from "@lingui/core/macro";
import { useLingui } from "@lingui/react";
import dayjs, { type Dayjs } from "dayjs";
import get from "lodash/get";
import find from "lodash/find";
import toNumber from "lodash/toNumber";
import orderBy from "lodash/orderBy";
import uniq from "lodash/uniq";
import { organizationAtom, organizationIdAtom } from "src/atoms/organization";
import { clientsAtom, setClientsAtom } from "src/atoms/client";
import { productsAtom, setProductsAtom } from "src/atoms/product";
import { taxRatesAtom, setTaxRatesAtom } from "src/atoms/tax-rate";
import {
  CreateCashMovement,
  CreateCashSalePayment,
  CreateCashSale,
  ExportDailyCashMovements,
  ExportLoanStatus,
  ExportPaymentHistory,
  GetAccounts,
  GetCashMovementDetails,
  GetDailyCashMovements,
  GetLoanStatus,
  GetPayments,
  GetProduct,
} from "src/api";
import type {
  CashMovementDetail,
  CreateCashSaleRequest,
  DailyCashMovementRow,
  LoanStatusRow,
} from "src/api";
import { normalizeInventoryValuation } from "src/types/inventory-valuation";
import {
  CASH_BOOK_PAYMENT_METHODS_CASH_AND_BANK,
  effectiveCashBookMethod,
  normalizeCashBookPaymentMethods,
} from "src/types/cash-book-payment-methods";
import type { Account, Client, Payment, Product } from "src/types/models";
import { calendarDayMs, useDatePickerFormat } from "src/utils/date";
import { searchClients } from "src/utils/client-search";
import { centsToUnits, grossFromNet, unitsToCents } from "src/utils/currency";
import { formatOrgCents } from "src/utils/currencies";
import type { NewClientDraft } from "src/components/cash-book/shared";
import type { LoanRegisterFilter } from "src/components/cash-book/loan-register-model";
import {
  assembleSale,
  defaultTaxRateIdOf,
  type SaleLineInput,
  type SaleTaxRate,
} from "src/components/cash-book/sale-assembly";

// search for a customer by name/mobile/IBAN/identity number, then either
// pay off one of their open (loan sale) invoices or record a new sale.
// Cash vs. loan is an explicit choice (saleMode, the "Sale type" toggle
// below), not inferred from the amount received — what actually gets
// recorded is still whatever CreateCashSale computes from it server-side
// (paid iff amountReceived == total), see the "Amount received"/"Deposit
// received" field below for how the two stay in sync without fighting
// each other.
interface UseCashBookOptions {
  // Whether serving a customer narrows the loan-status query to them. The
  // stacked layout does (its report then shows only their loans); the
  // two-tab layout keeps every customer's rows for its loan register and
  // narrows on the client side instead.
  scopeLoanStatusToClient?: boolean;
}

// Optional scope for the loan-status / payment-history exports, for a layout
// whose report shows a customer the hook isn't serving (the loan register's
// selected customer). Anything left out falls back to the hook's own state.
export interface CashBookExportScope {
  clientId?: string;
  openOnly?: boolean;
  // The new layout's loan register tab; the loan export then follows it.
  register?: LoanRegisterFilter;
}

// The Cash Book's form values. Amounts are as typed, in currency units, and
// go through toNumber and unitsToCents.
type WithdrawFormValues = {
  counterAccountType: "bank" | "expense";
  counterAccountId: string;
  amount?: number | string;
  note?: string;
};
type NewClientFormValues = Omit<NewClientDraft, "phone"> & { phone?: string };
type SaleFormValues = {
  date: Dayjs;
  lineItems?: SaleLineInput[];
  amountReceived?: number | string;
  paymentMethod?: string;
  reference?: string;
};
type PayLineFormValues = {
  amount?: number | string;
  paymentMethod?: string;
  reference?: string;
};

export const useCashBook = ({ scopeLoanStatusToClient = true }: UseCashBookOptions = {}) => {
  const { i18n } = useLingui();
  const { message, modal } = App.useApp();
  const dateFormat = useDatePickerFormat();

  const organizationId = useAtomValue(organizationIdAtom);
  const organization = useAtomValue(organizationAtom);
  const clients = useAtomValue(clientsAtom);
  const setClients = useSetAtom(setClientsAtom);
  const setClientList = useSetAtom(clientsAtom);
  const products = useAtomValue(productsAtom);
  const setProductList = useSetAtom(productsAtom);
  const setProducts = useSetAtom(setProductsAtom);
  // A component/intermediate isn't sellable — same filter invoices/orders use.
  // Nor, at the counter, is a serialized stock product: the server refuses it
  // (db/invoice_stock.go — no serial picker here yet; sell it through a
  // delivery), so offering it only surfaced the refusal at checkout (audit
  // F158).
  const sellableProducts = useMemo(
    () =>
      products.filter(
        (p) => p.category !== "component" && !(p.stockEnabled === 1 && p.serialized === 1),
      ),
    [products],
  );
  // In perpetual valuation a stock product without a unit cost has no cost
  // basis, and the sale's COGS entry is refused (resolveMovementCost) — warn
  // when it's picked rather than at checkout (audit F158).
  const valuedInventory =
    normalizeInventoryValuation(organization?.inventoryValuation) === "perpetual";
  const taxRates = useAtomValue(taxRatesAtom);
  const setTaxRates = useSetAtom(setTaxRatesAtom);

  const [accounts, setAccounts] = useState<Account[]>([]);
  const [search, setSearch] = useState("");
  const [selectedClient, setSelectedClient] = useState<Client | null>(null);
  const [newClientDraft, setNewClientDraft] = useState<NewClientDraft | null>(null);
  const [newClientModalOpen, setNewClientModalOpen] = useState(false);
  const [newClientForm] = Form.useForm();
  const [amountReceivedTouched, setAmountReceivedTouched] = useState(false);
  // Sale type is an explicit choice, not inferred from whatever happens to
  // be in the amount field — the old design defaulted that field to the
  // full total and only became a loan sale via an active downward edit, so
  // the *safe-looking* default (touch nothing, click submit) was actually
  // the unsafe one: a cashier who forgot to lower it recorded a real debt
  // as collected. Defaulting to "loan" here fails the other direction
  // instead — forgetting to switch to Cash leaves a fully-paid sale
  // looking unpaid in AR, which is visible and correctable rather than
  // silently wrong, and this is a retailer where installment sales on
  // big-ticket items are routine, not the exception.
  const [saleMode, setSaleMode] = useState<"cash" | "loan">("loan");
  const [submitting, setSubmitting] = useState(false);
  const [form] = Form.useForm();

  // Register daily-movement panel + withdrawal modal — see
  // db/gl_reports.go's GetDailyCashMovements and db/cash_movement.go's
  // CreateCashMovement doc comments. Opening/In/Out/Closing are a GL
  // derivation ("what the books say"), not a physically-counted till
  // figure — labeled accordingly below rather than as "cash in the
  // drawer", the same scoped-out-till-session boundary this screen has
  // always had.
  const registerAccountId = organization?.defaultCashRegisterAccountId;
  // The organization setting (migration 0111): only cash_and_bank shows the
  // payment-method picker; cash_only always sends "cash" and posts to the
  // register.
  const cashAndBank =
    normalizeCashBookPaymentMethods(organization?.cashBookPaymentMethods) ===
    CASH_BOOK_PAYMENT_METHODS_CASH_AND_BANK;
  const [selectedDate, setSelectedDate] = useState<Dayjs>(() => dayjs());
  const [dailyMovement, setDailyMovement] = useState<DailyCashMovementRow | null>(null);
  const [movementDetails, setMovementDetails] = useState<CashMovementDetail[]>([]);
  const [loadingDailyMovement, setLoadingDailyMovement] = useState(false);
  const [withdrawModalOpen, setWithdrawModalOpen] = useState(false);
  const [withdrawSubmitting, setWithdrawSubmitting] = useState(false);
  const [withdrawForm] = Form.useForm();
  const [downloadingDailyPdf, setDownloadingDailyPdf] = useState(false);
  const [downloadingDailyExcel, setDownloadingDailyExcel] = useState(false);

  // Loan status — a standing report of who owes what, not scoped to
  // selectedDate/isToday at all (unlike everything else on this screen):
  // it should stay visible and useful while glancing at a past day above.
  // Defaults to open loans only, and is prefiltered to the customer being
  // served while a sale is in progress (see selectClient/handleSubmitSale).
  const [loanStatusClientId, setLoanStatusClientId] = useState<string>("");
  const [loanStatusRows, setLoanStatusRows] = useState<LoanStatusRow[]>([]);
  const [loadingLoanStatus, setLoadingLoanStatus] = useState(false);
  // A failed fetch leaves loanStatusRows empty, which would otherwise render
  // every customer as debt-free on the search list — "no loan" and "we don't
  // know" must not be the same pixels on a counter screen.
  const [loanStatusFailed, setLoanStatusFailed] = useState(false);
  const [openLoansOnly, setOpenLoansOnly] = useState(true);
  // The loan line whose "Record payment" modal is open. Payments settle one
  // line at a time (POST /api/cash-sales/{invoiceId}/payments), capped at
  // that line's outstanding balance.
  const [payingLine, setPayingLine] = useState<LoanStatusRow | null>(null);
  const [payingSubmitting, setPayingSubmitting] = useState(false);
  const [payLineForm] = Form.useForm();
  const [downloadingLoanPdf, setDownloadingLoanPdf] = useState(false);
  const [downloadingLoanExcel, setDownloadingLoanExcel] = useState(false);

  // Payment history — every inbound payment for the organization (or the
  // customer being served), shown in its own card below the loan report.
  const [payments, setPayments] = useState<Payment[]>([]);
  const [loadingPayments, setLoadingPayments] = useState(false);
  const [downloadingPaymentsPdf, setDownloadingPaymentsPdf] = useState(false);
  const [downloadingPaymentsExcel, setDownloadingPaymentsExcel] = useState(false);

  // Guards against an in-flight earlier request overwriting a newer one —
  // rapid date picker changes (daily movement) or customer-filter changes
  // (loan status) could otherwise apply whichever response resolved last,
  // leaving stale rows under a newly-selected date/customer. Same shape as
  // products.tsx/inventory.tsx's debounced-search guards.
  const dailyMovementRequestIdRef = useRef(0);
  const loanStatusRequestIdRef = useRef(0);
  const paymentsRequestIdRef = useRef(0);

  // Local-calendar comparison — "today" is what the cashier at the counter
  // means by it, and it's what gates whether new sales/payments/withdrawals
  // can be entered at all. The server buckets the register by the
  // organization's own days (organizations.timezone), so a sale rung up
  // just after midnight, or backdated with the date picker, lands on the
  // day the cashier sees; an organization with no time zone set still gets
  // UTC days (see db/gl_reports.go's DailyCashMovementRow).
  const isToday = selectedDate.isSame(dayjs(), "day");

  useEffect(() => {
    setClients();
    setProducts();
    setTaxRates();
  }, [setClients, setProducts, setTaxRates]);

  useEffect(() => {
    if (!organizationId) return;
    GetAccounts(organizationId)
      .then((accts) => setAccounts(accts.filter((a) => !a.isGroup)))
      .catch((error) => console.error("Failed to fetch accounts:", error));
  }, [organizationId]);

  const refreshDailyMovement = async () => {
    if (!organizationId || !registerAccountId) return;
    const requestId = ++dailyMovementRequestIdRef.current;
    setLoadingDailyMovement(true);
    try {
      const dayMs = calendarDayMs(selectedDate);
      const [[row], details] = await Promise.all([
        GetDailyCashMovements(organizationId, registerAccountId, dayMs, dayMs),
        GetCashMovementDetails(organizationId, registerAccountId, dayMs, dayMs),
      ]);
      if (requestId !== dailyMovementRequestIdRef.current) return;
      setDailyMovement(row ?? null);
      setMovementDetails(details);
    } catch (error) {
      if (requestId !== dailyMovementRequestIdRef.current) return;
      console.error("Failed to fetch daily cash movements:", error);
      message.error(t`Failed to load cash register movements`);
      setDailyMovement(null);
      setMovementDetails([]);
    } finally {
      if (requestId === dailyMovementRequestIdRef.current) setLoadingDailyMovement(false);
    }
  };

  useEffect(() => {
    // Started from a promise callback: refreshDailyMovement sets the loading
    // flag before its first await, so calling it synchronously here is the
    // set-state-in-effect cascade the house rule forbids (src/CLAUDE.md,
    // "Data loading").
    void Promise.resolve().then(refreshDailyMovement);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [organizationId, registerAccountId, selectedDate.valueOf()]);

  const refreshLoanStatus = async () => {
    if (!organizationId) return;
    const requestId = ++loanStatusRequestIdRef.current;
    setLoadingLoanStatus(true);
    try {
      const rows = await GetLoanStatus(organizationId, loanStatusClientId || undefined);
      if (requestId !== loanStatusRequestIdRef.current) return;
      setLoanStatusRows(rows);
      setLoanStatusFailed(false);
    } catch (error) {
      if (requestId !== loanStatusRequestIdRef.current) return;
      console.error("Failed to fetch loan status:", error);
      message.error(t`Failed to load loan status`);
      setLoanStatusRows([]);
      setLoanStatusFailed(true);
    } finally {
      if (requestId === loanStatusRequestIdRef.current) setLoadingLoanStatus(false);
    }
  };

  useEffect(() => {
    // Promise callback, not a synchronous call: refreshLoanStatus sets its
    // loading flag before the first await (set-state-in-effect).
    void Promise.resolve().then(refreshLoanStatus);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [organizationId, loanStatusClientId]);

  // Only inbound payments are ever shown, and the stacked layout shows the
  // customer being served (or the loan-report filter), so that is all it
  // asks for (audit F172: the whole history was 5.3 MB on the retail demo).
  // The loan register layout groups every customer's payments to tell a
  // stalled balance, so it keeps the organization-wide inbound list.
  const paymentScopeId = scopeLoanStatusToClient
    ? selectedClient?.id || loanStatusClientId || ""
    : "";

  const refreshPayments = async () => {
    if (!organizationId) return;
    const requestId = ++paymentsRequestIdRef.current;
    setLoadingPayments(true);
    try {
      const rows = await GetPayments(organizationId, {
        direction: "inbound",
        clientId: paymentScopeId || undefined,
      });
      if (requestId !== paymentsRequestIdRef.current) return;
      setPayments(rows);
    } catch (error) {
      if (requestId !== paymentsRequestIdRef.current) return;
      console.error("Failed to fetch payments:", error);
      message.error(t`Failed to load payment history`);
      setPayments([]);
    } finally {
      if (requestId === paymentsRequestIdRef.current) setLoadingPayments(false);
    }
  };

  useEffect(() => {
    // Promise callback, not a synchronous call: refreshPayments sets its
    // loading flag before the first await (set-state-in-effect).
    void Promise.resolve().then(refreshPayments);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [organizationId, paymentScopeId]);

  const filteredLoanStatusRows = useMemo(
    () => (openLoansOnly ? loanStatusRows.filter((row) => row.outstanding !== 0) : loanStatusRows),
    [loanStatusRows, openLoansOnly],
  );

  // Per-customer open-loan total, derived from the loan-status rows already
  // fetched for the report below (the screen's standing "who owes what"
  // query, unfiltered by client on the search screen) — so the search result
  // can show what a returning customer still owes without a second request.
  const openLoanByClient = useMemo(() => {
    const totals = new Map<string, number>();
    for (const row of loanStatusRows) {
      if (row.outstanding) {
        totals.set(row.clientId, (totals.get(row.clientId) ?? 0) + row.outstanding);
      }
    }
    return totals;
  }, [loanStatusRows]);

  // Payment history: inbound payments, scoped to the customer being served
  // (or the loan-report filter) when one is selected, newest first (GetPayments
  // already orders by date DESC).
  const clientNameById = useMemo(() => {
    const names = new Map<string, string | null>();
    for (const c of clients) names.set(c.id, c.name);
    return names;
  }, [clients]);
  const paymentHistory = useMemo(() => {
    const scopeId = selectedClient?.id || loanStatusClientId || "";
    return payments.filter(
      (p) => p.direction === "inbound" && (!scopeId || p.clientId === scopeId),
    );
  }, [payments, selectedClient, loanStatusClientId]);

  const handleExportDailyMovements = (format: "xlsx" | "pdf") => async () => {
    if (!organizationId || !registerAccountId) return;
    const setDownloading = format === "xlsx" ? setDownloadingDailyExcel : setDownloadingDailyPdf;
    setDownloading(true);
    try {
      await ExportDailyCashMovements(
        organizationId,
        registerAccountId,
        calendarDayMs(selectedDate),
        format,
      );
    } catch (error) {
      message.error(error instanceof Error ? error.message : t`Export failed`);
    } finally {
      setDownloading(false);
    }
  };

  const handleExportLoanStatus =
    (format: "xlsx" | "pdf", scope?: CashBookExportScope) => async () => {
      if (!organizationId) return;
      const setDownloading = format === "xlsx" ? setDownloadingLoanExcel : setDownloadingLoanPdf;
      setDownloading(true);
      try {
        await ExportLoanStatus(
          organizationId,
          format,
          (scope ? scope.clientId : loanStatusClientId) || undefined,
          scope?.openOnly ?? openLoansOnly,
          scope?.register,
        );
      } catch (error) {
        message.error(error instanceof Error ? error.message : t`Export failed`);
      } finally {
        setDownloading(false);
      }
    };

  // Scoped the same way the card's own table is (paymentHistory's scopeId):
  // the customer being served while a sale is in progress, else the loan
  // report's customer filter, else every customer.
  const handleExportPaymentHistory =
    (format: "xlsx" | "pdf", scope?: CashBookExportScope) => async () => {
      if (!organizationId) return;
      const setDownloading =
        format === "xlsx" ? setDownloadingPaymentsExcel : setDownloadingPaymentsPdf;
      setDownloading(true);
      try {
        await ExportPaymentHistory(
          organizationId,
          format,
          (scope ? scope.clientId : selectedClient?.id || loanStatusClientId) || undefined,
        );
      } catch (error) {
        message.error(error instanceof Error ? error.message : t`Export failed`);
      } finally {
        setDownloading(false);
      }
    };

  const bankAccounts = useMemo(() => accounts.filter((a) => a.type === "asset"), [accounts]);
  const expenseAccounts = useMemo(() => accounts.filter((a) => a.type === "expense"), [accounts]);
  const withdrawDestination = Form.useWatch("counterAccountType", withdrawForm);

  const openWithdrawModal = () => {
    withdrawForm.resetFields();
    // Default the destination to a bank deposit and prefill its receiving
    // account from the organization's Default cash account (the Bank account,
    // code 1020 in the default chart) — the same org-level setting the
    // "Deposit to the bank" picker offers, so the cashier usually just
    // confirms it.
    withdrawForm.setFieldsValue({
      counterAccountType: "bank",
      counterAccountId: organization?.defaultCashAccountId ?? undefined,
    });
    setWithdrawModalOpen(true);
  };

  const handleWithdrawSubmit = async (values: WithdrawFormValues) => {
    if (!organizationId || !registerAccountId || !isToday) return;
    setWithdrawSubmitting(true);
    try {
      await CreateCashMovement({
        organizationId,
        accountId: registerAccountId,
        date: Date.now(),
        counterAccountType: values.counterAccountType,
        counterAccountId: values.counterAccountId,
        amount: unitsToCents(toNumber(values.amount) || 0),
        note: values.note || undefined,
      });
      message.success(t`Cash movement recorded`);
      setWithdrawModalOpen(false);
      await refreshDailyMovement();
    } catch (error) {
      console.error("Failed to record cash movement:", error);
      message.error(error instanceof Error ? error.message : t`Failed to record cash movement`);
    } finally {
      setWithdrawSubmitting(false);
    }
  };

  const inSale = !!selectedClient || !!newClientDraft;

  const resetSaleForm = () => {
    form.resetFields();
    form.setFieldsValue({
      date: dayjs(),
      paymentMethod: "cash",
      // taxRate is still assigned per line (needed for the net/tax split
      // below and the posted GL entry) even though the screen no longer
      // shows a Tax column — every counter sale silently uses the
      // organization's default tax rate unless a picked product overrides
      // it with its own. An organization with no default tax rate records
      // every Cash Book sale as tax-free; that's a master-data
      // precondition for this screen, not something recoverable here.
      lineItems: [{ quantity: 1, taxRate: get(find(taxRates, { isDefault: 1 }), "id") }],
      amountReceived: 0,
    });
    setAmountReceivedTouched(false);
    setSaleMode("loan");
  };

  const selectClient = (client: Client) => {
    setSelectedClient(client);
    setNewClientDraft(null);
    setSearch("");
    resetSaleForm();
    // Serving this customer: scope the loan-status report to them so the
    // cashier sees what they still owe without re-picking them.
    if (scopeLoanStatusToClient) setLoanStatusClientId(client.id);
  };

  const backToSearch = () => {
    setSelectedClient(null);
    setNewClientDraft(null);
    setLoanStatusClientId("");
    setSearch("");
  };

  const needle = search.trim().toLowerCase();
  const searchResults = useMemo(
    () => searchClients(clients, needle, openLoanByClient),
    [clients, needle, openLoanByClient],
  );

  // A one-character query on a large client book shouldn't render thousands of
  // rows; 25 fills any viewport and the footer says how many were held back.
  const MAX_SEARCH_RESULTS = 25;
  const visibleSearchResults = searchResults.slice(0, MAX_SEARCH_RESULTS);
  const hiddenResultCount = searchResults.length - visibleSearchResults.length;
  const debtorCount = searchResults.reduce(
    (n, c) => n + ((openLoanByClient.get(c.id) ?? 0) > 0 ? 1 : 0),
    0,
  );

  // Active row for the combobox: moved by the search field's ArrowUp/Down and
  // by mouse hover, and read by Enter in `onSearch`. Reset whenever the query
  // changes so the arrows start from the top of the new list.
  const [activeResultIndex, setActiveResultIndex] = useState(-1);
  // Reset during render when the query changes, not in an effect (react's
  // set-state-in-effect rule), so the arrows start from the top of the new
  // list.
  const [activeResultFor, setActiveResultFor] = useState(needle);
  if (activeResultFor !== needle) {
    setActiveResultFor(needle);
    setActiveResultIndex(-1);
  }

  const onSearchKeyDown = (e: ReactKeyboardEvent<HTMLInputElement>) => {
    if (!visibleSearchResults.length) return;
    if (e.key === "ArrowDown") {
      e.preventDefault();
      setActiveResultIndex((i) => Math.min(i + 1, visibleSearchResults.length - 1));
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      setActiveResultIndex((i) => Math.max(i - 1, 0));
    }
  };

  const activeResultId =
    activeResultIndex >= 0 && visibleSearchResults[activeResultIndex]
      ? `cash-book-result-${visibleSearchResults[activeResultIndex].id}`
      : undefined;

  // A row's accessible name: the same facts the row shows, rather than the
  // browser deriving it from the whole cell.
  const resultAriaLabel = (c: Client): string => {
    const outstanding = openLoanByClient.get(c.id) ?? 0;
    return [
      c.name,
      c.code ? `${t`Customer no.`} ${c.code}` : null,
      [c.phone, c.phone2, c.phone3].filter(Boolean).join(" / ") || null,
      c.identity_number ? `${t`CIN`} ${c.identity_number}` : null,
      outstanding > 0 ? `${t`Open loan`} ${money(outstanding)}` : null,
    ]
      .filter(Boolean)
      .join(". ");
  };

  const openNewClientModal = (prefillName?: string) => {
    newClientForm.resetFields();
    if (prefillName) newClientForm.setFieldValue("name", prefillName);
    setNewClientModalOpen(true);
  };

  const handleNewClientSubmit = (values: NewClientFormValues) => {
    const phone = values.phone?.trim();
    // Client-side duplicate-phone check — the primary UX path. The server
    // repeats this check inside CreateCashSale as a backstop (see its doc
    // comment); this is what avoids splitting a returning walk-in
    // customer's history across two client records.
    const existingByPhone = phone ? clients.find((c) => c.phone && c.phone === phone) : null;
    if (existingByPhone) {
      modal.confirm({
        title: t`A customer with this phone number already exists`,
        content: `${existingByPhone.name || ""} — ${phone}`,
        okText: t`Use this customer`,
        cancelText: t`Cancel`,
        onOk: () => {
          setNewClientModalOpen(false);
          selectClient(existingByPhone);
        },
      });
      return;
    }
    setNewClientModalOpen(false);
    setSelectedClient(null);
    setLoanStatusClientId("");
    setNewClientDraft({
      name: values.name,
      // Required by the modal's rule.
      phone: phone as string,
      phone2: values.phone2?.trim() || undefined,
      phone3: values.phone3?.trim() || undefined,
      address: values.address?.trim() || undefined,
      identity_number: values.identity_number || undefined,
      iban: values.iban || undefined,
      guarantor: values.guarantor?.trim() || undefined,
    });
    resetSaleForm();
  };

  // ---- New sale totals ----
  // Counter prices are entered GROSS (tax-inclusive); sale-assembly.ts turns
  // the lines into net prices and totals that agree with the server to the
  // cent (assembleSale, netCentsFor), and handleSubmitSale sends exactly
  // those lines.
  const lineItems = Form.useWatch("lineItems", form);
  const defaultTaxRateId = defaultTaxRateIdOf(taxRates as SaleTaxRate[]);
  const sale = useMemo(
    () => assembleSale(lineItems as SaleLineInput[] | undefined, taxRates as SaleTaxRate[]),
    [lineItems, taxRates],
  );
  const { subTotal, taxTotal, total } = sale;
  const amountReceivedWatched = toNumber(Form.useWatch("amountReceived", form));
  const paymentMethodWatched = Form.useWatch("paymentMethod", form) as string | undefined;

  // Defaults the amount field to what each mode naturally means — the full
  // total for a cash sale (kept in sync as line items change, so it's
  // still correct if the cashier never touches the field), zero for a
  // loan sale's deposit — but only ever while the cashier hasn't typed a
  // value themselves. Switching modes never overwrites a value they
  // already entered: a cashier who typed a 300 TND deposit, toggled to
  // Cash to glance at it, and toggled back to Loan must still see 300, not
  // a value silently reset out from under them.
  useEffect(() => {
    if (!amountReceivedTouched) {
      form.setFieldValue("amountReceived", saleMode === "cash" ? total : 0);
    }
  }, [total, saleMode, amountReceivedTouched, form]);

  const currency = organization?.currency || "EUR";
  const money = (cents: number) => formatOrgCents(cents, organization, i18n.locale);

  const handleSubmitSale = async (values: SaleFormValues) => {
    if (!organizationId || !isToday) return;
    if (!selectedClient && !newClientDraft) {
      message.error(t`Pick or create a customer first`);
      return;
    }
    // F101: a cash payment goes to the register/till account, never
    // defaultCashAccountId, which every chart-of-accounts template wires to
    // Bank. Card and transfer payments (cash_and_bank mode only) go to the
    // server's defaultCashAccountId instead, so the register stays the
    // physical drawer. A zero-deposit loan sale has no payment to post for
    // either and so doesn't need an account.
    const totalCents = unitsToCents(total);
    const amountReceivedCents = Math.min(
      unitsToCents(toNumber(values.amountReceived) || 0),
      totalCents,
    );
    const paymentMethod = effectiveCashBookMethod(cashAndBank, values.paymentMethod);
    const bankAccountId = organization?.defaultCashAccountId;
    if (amountReceivedCents > 0) {
      if (paymentMethod === "cash" && !registerAccountId) {
        message.error(
          t`No cash register account configured — set defaultCashRegisterAccountId in Organization settings → Accounting before recording a sale with an amount received`,
        );
        return;
      }
      if (paymentMethod !== "cash" && !bankAccountId) {
        message.error(
          t`Set a default bank account in the organization's Accounting settings to take card or transfer payments.`,
        );
        return;
      }
    }

    const soldProductIds = uniq(
      (values.lineItems || []).map((item) => item.productId).filter(Boolean),
    ) as string[];
    setSubmitting(true);
    let result: Awaited<ReturnType<typeof CreateCashSale>>;
    try {
      const req: CreateCashSaleRequest = {
        organizationId,
        date: values.date.valueOf(),
        currency,
        lineItems: assembleSale(values.lineItems, taxRates as SaleTaxRate[]).lines,
        subTotal: unitsToCents(subTotal),
        taxTotal: unitsToCents(taxTotal),
        total: totalCents,
        amountReceived: amountReceivedCents,
        paymentMethod,
        reference: values.reference || undefined,
        ...(selectedClient ? { clientId: selectedClient.id } : { newClient: newClientDraft! }),
      };

      result = await CreateCashSale(req);
    } catch (error) {
      console.error("Failed to record sale:", error);
      message.error(error instanceof Error ? error.message : t`Failed to record sale`);
      return;
    } finally {
      setSubmitting(false);
    }
    message.success(amountReceivedCents >= totalCents ? t`Sale recorded` : t`Loan sale recorded`);
    // The sale is recorded: the counter is free for the next one right away,
    // and the panels refresh in the background, in parallel (audit F172 —
    // they used to be awaited one by one, the whole loan register and payment
    // history included, before the button let go).
    const client = result.client;
    const loanScopeChanges = scopeLoanStatusToClient && loanStatusClientId !== client.id;
    const paymentScopeChanges = scopeLoanStatusToClient && paymentScopeId !== client.id;
    setSelectedClient(client);
    setNewClientDraft(null);
    if (scopeLoanStatusToClient) setLoanStatusClientId(client.id);
    resetSaleForm();
    // The server returned the client (created or not): merge it rather than
    // download every client again.
    setClientList((list) =>
      orderBy([...(list as Client[]).filter((c) => c.id !== client.id), client], "name", "asc"),
    );
    // A scope that changes refetches through its effect; otherwise refresh.
    void Promise.all([
      refreshSoldProducts(soldProductIds),
      refreshDailyMovement(),
      loanScopeChanges ? undefined : refreshLoanStatus(),
      paymentScopeChanges ? undefined : refreshPayments(),
    ]);
  };

  // The sale took its stock-tracked lines out of stock server-side
  // (db/invoice_stock.go): re-read just those products, so the next pick
  // sees current stock, instead of the whole catalog.
  const refreshSoldProducts = async (productIds: string[]) => {
    try {
      const fresh = await Promise.all(productIds.map((id) => GetProduct(id)));
      setProductList((list) => {
        const byId = new Map(fresh.map((p) => [p.id, p]));
        return (list as Product[]).map((p) => byId.get(p.id) ?? p);
      });
    } catch (error) {
      console.error("Failed to refresh sold products:", error);
      setProducts();
    }
  };

  const openPayment = (row: LoanStatusRow) => {
    // Reset first: the antd form keeps the previous customer's reference
    // otherwise, and a stale reference would be recorded with this payment.
    payLineForm.resetFields();
    payLineForm.setFieldsValue({ amount: centsToUnits(row.outstanding) });
    setPayingLine(row);
  };

  // Records the payment against the one loan line, server-side in a single
  // transaction that also moves the invoice to "paid" once its whole balance
  // clears (db/cash_sale_payment.go) — no follow-up state call from here.
  const handlePayLineSubmit = async (values: PayLineFormValues) => {
    if (!payingLine) return;
    const paymentMethod = effectiveCashBookMethod(cashAndBank, values.paymentMethod);
    if (paymentMethod === "cash" && !registerAccountId) {
      message.error(
        t`No cash register account configured — set defaultCashRegisterAccountId in Organization settings → Accounting before recording a sale with an amount received`,
      );
      return;
    }
    if (paymentMethod !== "cash" && !organization?.defaultCashAccountId) {
      message.error(
        t`Set a default bank account in the organization's Accounting settings to take card or transfer payments.`,
      );
      return;
    }
    setPayingSubmitting(true);
    try {
      const result = await CreateCashSalePayment(payingLine.invoiceId, {
        invoiceLineItemId: payingLine.lineId,
        amount: unitsToCents(toNumber(values.amount) || 0),
        date: Date.now(),
        paymentMethod,
        reference: values.reference || undefined,
      });
      message.success(
        result.invoice.state === "paid"
          ? t`Payment recorded — loan fully settled`
          : t`Payment recorded`,
      );
      setPayingLine(null);
    } catch (error) {
      console.error("Failed to record payment:", error);
      message.error(error instanceof Error ? error.message : t`Failed to record payment`);
      return;
    } finally {
      setPayingSubmitting(false);
    }
    // A payment posts to the cash register as well as against the loan, so
    // refresh the register's movements too — a payment recorded while a sale
    // is in progress (the register card is hidden then, see the !inSale gate)
    // would otherwise stay missing from the movements list afterwards. In
    // parallel and in the background, like after a sale (audit F172).
    void Promise.all([refreshLoanStatus(), refreshDailyMovement(), refreshPayments()]);
  };

  // A product picked on a sale line: warn about stock and cost basis, then
  // prefill the line's description, tax rate and gross (tax-inclusive)
  // price. Shared by every layout's line-items table.
  const onProductSelect = (productId: string, fieldName: number, formInstance: FormInstance) => {
    const product = find(products, { id: productId });
    if (product?.stockEnabled === 1 && (product.stockQuantity ?? 0) <= 0) {
      // Never blocks the sale (a decision: the counter keeps
      // selling when the records are off) — stock just
      // goes negative, the signal that a count is due.
      const onHand = product.stockQuantity ?? 0;
      message.warning(t`${product.name}: ${onHand} in stock — this sale will take it below zero.`);
    }
    if (valuedInventory && product?.stockEnabled === 1 && product.unitCost == null) {
      message.warning(
        t`${product.name} has no unit cost, so this sale will be refused — give the product a unit cost, or switch the organization's inventory valuation to Quantities only.`,
      );
    }
    if (product) {
      const items = formInstance.getFieldValue("lineItems");
      // A picked product's own tax rate wins when it has
      // one; otherwise the row keeps whatever default
      // it already carried (the table's defaultNewRow) —
      // either way, that rate is what grossFromNet needs
      // to prefill a tax-inclusive price the cashier
      // never has to compute themselves.
      const taxRateId = product.taxRateId || items[fieldName]?.taxRate;
      const rate = find(taxRates, { id: taxRateId });
      items[fieldName] = {
        ...items[fieldName],
        description: product.name,
        unitPrice: grossFromNet(centsToUnits(product.price ?? 0), rate?.percentage ?? 0),
        ...(product.taxRateId ? { taxRate: product.taxRateId } : {}),
      };
      formInstance.setFieldValue("lineItems", [...items]);
    }
  };

  const clientName = selectedClient?.name || newClientDraft?.name || "";

  return {
    onProductSelect,
    dateFormat,
    organization,
    clients,
    products,
    sellableProducts,
    taxRates,
    search,
    setSearch,
    selectedClient,
    newClientDraft,
    newClientModalOpen,
    setNewClientModalOpen,
    newClientForm,
    setAmountReceivedTouched,
    saleMode,
    setSaleMode,
    submitting,
    form,
    registerAccountId,
    cashAndBank,
    paymentMethodWatched,
    selectedDate,
    setSelectedDate,
    dailyMovement,
    movementDetails,
    loadingDailyMovement,
    withdrawModalOpen,
    setWithdrawModalOpen,
    withdrawSubmitting,
    withdrawForm,
    downloadingDailyPdf,
    downloadingDailyExcel,
    loanStatusClientId,
    setLoanStatusClientId,
    loanStatusRows,
    loadingLoanStatus,
    loanStatusFailed,
    openLoansOnly,
    setOpenLoansOnly,
    payingLine,
    setPayingLine,
    payingSubmitting,
    payLineForm,
    downloadingLoanPdf,
    downloadingLoanExcel,
    payments,
    loadingPayments,
    downloadingPaymentsPdf,
    downloadingPaymentsExcel,
    isToday,
    filteredLoanStatusRows,
    openLoanByClient,
    clientNameById,
    paymentHistory,
    handleExportDailyMovements,
    handleExportLoanStatus,
    handleExportPaymentHistory,
    bankAccounts,
    expenseAccounts,
    withdrawDestination,
    openWithdrawModal,
    handleWithdrawSubmit,
    inSale,
    selectClient,
    backToSearch,
    needle,
    searchResults,
    MAX_SEARCH_RESULTS,
    visibleSearchResults,
    hiddenResultCount,
    debtorCount,
    activeResultIndex,
    setActiveResultIndex,
    onSearchKeyDown,
    activeResultId,
    resultAriaLabel,
    openNewClientModal,
    handleNewClientSubmit,
    defaultTaxRateId,
    total,
    amountReceivedWatched,
    currency,
    money,
    handleSubmitSale,
    openPayment,
    handlePayLineSubmit,
    clientName,
  };
};

export type CashBookState = ReturnType<typeof useCashBook>;
