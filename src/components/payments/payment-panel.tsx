import { memo, useCallback, useEffect, useState } from "react";
import { useAtomValue } from "jotai";
import { myOrgRoleSyncAtom, PAYMENT_WRITE_ROLES } from "src/atoms/organization";
import {
  App,
  Button,
  Card,
  DatePicker,
  Descriptions,
  Form,
  Input,
  Modal,
  Popconfirm,
  Select,
  Table,
  Tag,
} from "antd";
import NumberInput from "src/components/number-input";
import { Trans } from "@lingui/react/macro";
import { t } from "@lingui/core/macro";
import { useLingui } from "@lingui/react";
import dayjs, { type Dayjs } from "dayjs";

import {
  GetAccounts,
  GetIncomingInvoicePayments,
  GetInvoicePayments,
  CreatePayment,
  VoidPayment,
} from "src/api";
import type { Account, DocumentPaymentApplication, Payment } from "src/types/models";
import {
  PAYMENT_METHODS,
  paymentMethodLabel,
  paymentRowMethodLabel,
  isOpeningPayment,
  paymentStatusColor,
  paymentStatusLabel,
  type PaymentMethod,
} from "src/types/payment";
import { useDatePickerFormat } from "src/utils/date";
import { dateSorter, moneySorter, textSorter } from "src/utils/sort";
import { unitsToCents, centsToUnits } from "src/utils/currency";
import { formatMoneyUnits, numberFormatLocale } from "src/utils/currencies";
import { showExchangeRateFields } from "src/components/currency/currency-fields";

const { Option } = Select;
const { TextArea } = Input;

interface PaymentRow {
  application: DocumentPaymentApplication;
  payment: Payment;
}

interface PaymentPanelProps {
  organizationId: string;
  documentType: "invoice" | "incoming_invoice";
  documentId: string;
  direction: "inbound" | "outbound";
  clientId?: string | null;
  vendorId?: string | null;
  currency: string;
  orgCurrency: string;
  total: number; // cents
  hasPostedEntry: boolean;
  // Cash Book reuse (src/routes/cash-book.tsx): hides the payment-history
  // table, keeping only the balance summary and the record-payment action —
  // that screen shows one open invoice at a time and has no use for its
  // full history. Defaults to false so every existing embedding (invoice/
  // incoming-invoice detail pages) is unaffected.
  hideHistory?: boolean;
  // Cash Book reuse: called after a payment is recorded that brings the
  // balance to exactly zero. The server now marks the document paid itself
  // (db/payment_state.go); the Cash Book still uses this to move on.
  onSettled?: () => void;
  // Called after a payment is recorded or voided: either can move the
  // document between sent/approved and paid on the server, so the detail
  // page re-reads its state.
  onChanged?: () => void;
  // Cash Book reuse: skips the surrounding Card/summary/table entirely and
  // renders just the payment-form Modal, opened automatically once the
  // initial payment history fetch settles. Without this, Cash Book's own
  // wrapping Modal plus this component's Card-with-a-button-that-opens-
  // another-Modal produced two nested "Record payment" dialogs for what
  // should be one click into a form — a UI review caught this as the
  // heaviest-friction part of the screen's most time-pressured action.
  embedded?: boolean;
  // Called when the payment modal is dismissed (Cancel/×) while embedded —
  // lets the caller (Cash Book) collapse its own "payment in progress" state,
  // since there's no longer an outer Modal of the caller's own to do that.
  onClose?: () => void;
  // Cash Book reuse: the form's default Method/Bank-cash-account, prefilled
  // instead of this component's own "bank_transfer"/blank defaults, which
  // suit an accountant reconciling a wire transfer far better than a
  // physical counter collecting an installment payment. Only Cash Book
  // passes these; every other embedding keeps its original defaults.
  defaultMethod?: PaymentMethod;
  defaultBankAccountId?: string;
  // Cash Book reuse: hides the Method and Bank/cash-account fields entirely,
  // silently using defaultMethod/defaultBankAccountId. At the counter a
  // payment is always cash into the till (the organization's register
  // account), so the two pickers were two required fields to get past for
  // no decision the cashier ever actually makes. The values still flow
  // through the same payload; only the on-screen choice is gone.
  hideMethodAndAccount?: boolean;
  // Organization's configured "Decimal places" (Settings → Invoice), the
  // same value every other money display in the app (getFormattedNumber,
  // invoice/PO/order totals, the accounting reports) formats with. Without
  // it, Intl.NumberFormat falls back to the currency's ISO 4217 minor unit —
  // 3 for TND — which is correct by the standard but disagrees with every
  // other TND amount on the page, which is 2dp by the org's own setting.
  minimumFractionDigits?: number;
  // organizations.country_code — drives grouping/decimal separator style
  // (numberFormatLocale) the same way minimumFractionDigits above drives
  // decimal place count: the organization's own convention, not whichever
  // UI language the current viewer happens to have selected.
  countryCode?: string | null;
}

// The record-payment modal: the amount in currency units and the dates as
// dayjs. Method and account are absent when hidden (Cash Book).
type PaymentFormValues = {
  method?: PaymentMethod;
  bankAccountId?: string;
  amount: number;
  exchangeRate?: number | null;
  exchangeRateDate?: Dayjs | null;
  date: Dayjs;
  reference?: string;
  notes?: string;
};

const PaymentPanel: React.FC<PaymentPanelProps> = ({
  organizationId,
  documentType,
  documentId,
  direction,
  clientId,
  vendorId,
  currency,
  orgCurrency,
  total,
  hasPostedEntry,
  hideHistory = false,
  onSettled,
  onChanged,
  embedded = false,
  onClose,
  defaultMethod,
  defaultBankAccountId,
  hideMethodAndAccount = false,
  minimumFractionDigits,
  countryCode,
}) => {
  const { i18n } = useLingui();
  const orgRole = useAtomValue(myOrgRoleSyncAtom);
  const { message } = App.useApp();
  const dateFormat = useDatePickerFormat();
  const [rows, setRows] = useState<PaymentRow[]>([]);
  const [accounts, setAccounts] = useState<Account[]>([]);
  // Starts true: the mount effect's load runs without a synchronous
  // setLoading (react's set-state-in-effect rule) — see loadPayments.
  const [loading, setLoading] = useState(true);
  const [hasLoadedOnce, setHasLoadedOnce] = useState(false);
  const [modalOpen, setModalOpen] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [form] = Form.useForm();

  // loadPayments only settles state inside promise callbacks, so the mount
  // effect can call it directly. refresh is for the handlers below, which
  // show the history table's spinner straight away.
  const loadPayments = useCallback(
    () =>
      // One request: the endpoint returns each application with its payment
      // already joined in (db.DocumentPaymentApplication), so there is no
      // GetPayment per row.
      (documentType === "invoice"
        ? GetInvoicePayments(documentId)
        : GetIncomingInvoicePayments(documentId)
      )
        .then((applications) => {
          setRows(
            applications
              .map((application) => ({ application, payment: application.payment }))
              .sort((a, b) => b.payment.date - a.payment.date),
          );
        })
        .catch((error) => {
          console.error("Failed to fetch payments:", error);
          message.error(t`Failed to fetch payments`);
        })
        .finally(() => {
          setLoading(false);
          setHasLoadedOnce(true);
        }),
    [documentType, documentId, message],
  );

  const refresh = useCallback(() => {
    setLoading(true);
    return loadPayments();
  }, [loadPayments]);

  // A different document is a different panel: put the spinner back during
  // render, where the original effect's synchronous setLoading(true) ran, so
  // the load below doesn't need to set state sync.
  const documentKey = `${documentType}:${documentId}`;
  const [shownFor, setShownFor] = useState(documentKey);
  if (shownFor !== documentKey) {
    setShownFor(documentKey);
    setLoading(true);
  }

  useEffect(() => {
    loadPayments();
  }, [loadPayments]);

  // Same blank/invalid-currency guard as formatCents (src/utils/currency.ts),
  // plus the organization's own decimal-places setting — see the prop's
  // comment for why the two disagree for a 3-decimal currency like TND.
  const money = useCallback(
    (cents: number) => {
      const units = centsToUnits(cents);
      const locale = numberFormatLocale(countryCode) ?? i18n.locale;
      return formatMoneyUnits(units, currency, locale, minimumFractionDigits);
    },
    [currency, i18n.locale, minimumFractionDigits, countryCode],
  );

  useEffect(() => {
    // The account picker is the only consumer; Cash Book hides it.
    if (hideMethodAndAccount) return;
    GetAccounts(organizationId)
      .then((accts) => setAccounts(accts.filter((a) => !a.isGroup)))
      .catch((error) => console.error("Failed to fetch accounts:", error));
  }, [organizationId, hideMethodAndAccount]);

  const paidCents = rows
    .filter((r) => r.payment.status !== "voided")
    .reduce((sum, r) => sum + r.application.amount, 0);
  const balanceDue = total - paidCents;

  const openModal = () => {
    form.resetFields();
    form.setFieldsValue({
      date: dayjs(),
      method: defaultMethod ?? "bank_transfer",
      bankAccountId: defaultBankAccountId,
      amount: centsToUnits(balanceDue),
    });
    setModalOpen(true);
  };

  // Embedded mode (Cash Book): jump straight to the form once the initial
  // history fetch resolves, instead of the caller having to click a
  // "Record payment" button first — see the embedded prop's doc comment.
  // Deliberately keyed on hasLoadedOnce settling (not balanceDue), so this
  // fires exactly once and doesn't silently reopen the form later.
  // openModal resets the form and opens the modal, so it runs from a promise
  // callback rather than synchronously in the effect (set-state-in-effect).
  useEffect(() => {
    if (embedded && hasLoadedOnce && hasPostedEntry && balanceDue > 0) {
      void Promise.resolve().then(openModal);
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [embedded, hasLoadedOnce]);

  const handleModalCancel = () => {
    setModalOpen(false);
    onClose?.();
  };

  const handleVoid = async (paymentId: string) => {
    try {
      await VoidPayment(paymentId);
      message.success(t`Payment voided`);
      await refresh();
      onChanged?.();
    } catch (error) {
      console.error("Failed to void payment:", error);
      message.error(error instanceof Error ? error.message : t`Failed to void payment`);
    }
  };

  const handleSubmit = async (values: PaymentFormValues) => {
    setSubmitting(true);
    try {
      // With the Method/account fields hidden (Cash Book), the form values
      // fall back to the same defaults openModal prefilled — see the
      // hideMethodAndAccount prop's doc comment.
      const method = values.method ?? defaultMethod ?? "cash";
      // Required while shown; prefilled from defaultBankAccountId when hidden.
      const bankAccountId = (values.bankAccountId ?? defaultBankAccountId) as string;
      await CreatePayment({
        organizationId,
        direction,
        clientId: direction === "inbound" ? clientId : undefined,
        vendorId: direction === "outbound" ? vendorId : undefined,
        bankAccountId,
        amount: unitsToCents(values.amount),
        currency,
        exchangeRate: values.exchangeRate,
        exchangeRateDate: values.exchangeRateDate ? values.exchangeRateDate.valueOf() : null,
        date: values.date.valueOf(),
        method,
        reference: values.reference || null,
        notes: values.notes || null,
        applications: [{ documentType, documentId, amount: unitsToCents(values.amount) }],
      });
      message.success(t`Payment recorded`);
      setModalOpen(false);
      await refresh();
      onChanged?.();
      if (balanceDue - unitsToCents(values.amount) <= 0) {
        onSettled?.();
      } else {
        // A partial payment has nothing further for onSettled's state
        // transition to do, but embedded mode has no summary screen left to
        // fall back to (see the embedded prop's doc comment) — close and let
        // the caller refresh its own view of the now-smaller balance.
        onClose?.();
      }
    } catch (error) {
      console.error("Failed to record payment:", error);
      message.error(error instanceof Error ? error.message : t`Failed to record payment`);
    } finally {
      setSubmitting(false);
    }
  };

  if (!hasPostedEntry && rows.length === 0) return null;

  const paymentModal = (
    <Modal
      title={<Trans>Record payment</Trans>}
      open={modalOpen}
      onCancel={handleModalCancel}
      onOk={() => form.submit()}
      confirmLoading={submitting}
      okText={t`Record`}
      cancelText={t`Cancel`}
      destroyOnHidden
    >
      <Form form={form} layout="vertical" onFinish={handleSubmit}>
        <Form.Item
          label={t`Date`}
          name="date"
          rules={[{ required: true, message: t`This field is required!` }]}
        >
          <DatePicker style={{ width: "100%" }} format={dateFormat} />
        </Form.Item>
        {!hideMethodAndAccount && (
          <Form.Item
            label={t`Method`}
            name="method"
            rules={[{ required: true, message: t`This field is required!` }]}
          >
            <Select>
              {PAYMENT_METHODS.map((method) => (
                <Option key={method} value={method}>
                  {paymentMethodLabel(method)}
                </Option>
              ))}
            </Select>
          </Form.Item>
        )}
        {!hideMethodAndAccount && (
          <Form.Item
            label={t`Bank / cash account`}
            name="bankAccountId"
            rules={[{ required: true, message: t`This field is required!` }]}
          >
            <Select showSearch optionFilterProp="children">
              {accounts.map((a) => (
                <Option key={a.id} value={a.id}>
                  {a.code} — {a.name}
                </Option>
              ))}
            </Select>
          </Form.Item>
        )}
        <Form.Item
          label={t`Amount (${currency})`}
          name="amount"
          rules={[{ required: true, message: t`This field is required!` }]}
        >
          <NumberInput
            style={{ width: "100%" }}
            min={0.01}
            max={centsToUnits(balanceDue)}
            precision={2}
          />
        </Form.Item>
        {showExchangeRateFields(currency, orgCurrency) && (
          <ExchangeRateFieldsStack currency={currency} orgCurrency={orgCurrency} />
        )}
        <Form.Item label={t`Reference`} name="reference">
          <Input />
        </Form.Item>
        <Form.Item label={t`Notes`} name="notes">
          <TextArea rows={2} />
        </Form.Item>
      </Form>
    </Modal>
  );

  if (embedded) return paymentModal;

  // Recording and voiding are accounting-tier on the server (F104); a sales
  // or purchasing member keeps the read-only history rather than buttons that
  // only ever 403 (audit F148).
  const canWritePayments = PAYMENT_WRITE_ROLES.includes(orgRole);

  return (
    <Card size="small" title={<Trans>Payments</Trans>} style={{ marginTop: 24 }}>
      <Descriptions column={3} size="small" style={{ marginBottom: 8 }}>
        <Descriptions.Item label={<Trans>Total</Trans>}>{money(total)}</Descriptions.Item>
        <Descriptions.Item label={<Trans>Paid</Trans>}>{money(paidCents)}</Descriptions.Item>
        <Descriptions.Item label={<Trans>Balance due</Trans>}>
          <strong>{money(balanceDue)}</strong>
        </Descriptions.Item>
      </Descriptions>

      {!hideHistory && (
        <Table
          dataSource={rows}
          rowKey={(r) => r.application.id}
          pagination={false}
          size="small"
          loading={loading}
          style={{ marginBottom: 8 }}
          locale={{ emptyText: <Trans>No payments recorded yet</Trans> }}
        >
          <Table.Column
            title={<Trans>Date</Trans>}
            key="date"
            sorter={dateSorter((row: PaymentRow) => row.payment.date)}
            render={(row: PaymentRow) => dayjs(row.payment.date).format(dateFormat)}
          />
          <Table.Column
            title={<Trans>Method</Trans>}
            key="method"
            sorter={textSorter((row: PaymentRow) => paymentRowMethodLabel(row.payment))}
            render={(row: PaymentRow) => paymentRowMethodLabel(row.payment)}
          />
          <Table.Column
            title={<Trans>Amount</Trans>}
            key="amount"
            align="right"
            sorter={moneySorter((row: PaymentRow) => row.application.amount)}
            render={(row: PaymentRow) => money(row.application.amount)}
          />
          <Table.Column
            title={<Trans>Reference</Trans>}
            key="reference"
            sorter={textSorter((row: PaymentRow) => row.payment.reference ?? "")}
            render={(row: PaymentRow) => row.payment.reference || "—"}
          />
          <Table.Column
            title={<Trans>Status</Trans>}
            key="status"
            sorter={textSorter((row: PaymentRow) => paymentStatusLabel(row.payment.status))}
            render={(row: PaymentRow) => (
              <Tag color={paymentStatusColor[row.payment.status]}>
                {paymentStatusLabel(row.payment.status)}
              </Tag>
            )}
          />
          <Table.Column
            key="actions"
            render={(row: PaymentRow) =>
              // A migrated loan's paid-to-date isn't a real receipt: the
              // server refuses to void it, so no button is offered.
              canWritePayments &&
              row.payment.status === "posted" &&
              !isOpeningPayment(row.payment) ? (
                <Popconfirm
                  title={t`Void this payment?`}
                  description={t`This reverses its journal entry and restores the balance due.`}
                  onConfirm={() => handleVoid(row.payment.id)}
                  okText={t`Yes`}
                  cancelText={t`No`}
                >
                  <Button type="link" danger size="small">
                    <Trans>Void</Trans>
                  </Button>
                </Popconfirm>
              ) : null
            }
          />
        </Table>
      )}

      {canWritePayments && hasPostedEntry && balanceDue > 0 && (
        <Button onClick={openModal} style={{ marginBottom: 16 }}>
          <Trans>Record payment</Trans>
        </Button>
      )}

      {paymentModal}
    </Card>
  );
};

// ExchangeRateFields renders a pair of <Col> — valid only inside a <Row>.
// Modal forms here have no Row, so stack them as plain Form.Items instead.
const ExchangeRateFieldsStack = ({
  currency,
  orgCurrency,
}: {
  currency: string;
  orgCurrency: string;
}) => (
  <div style={{ display: "flex", gap: 16 }}>
    <div style={{ flex: 1 }}>
      <Form.Item
        label={<Trans>Exchange rate</Trans>}
        name="exchangeRate"
        tooltip={t`1 ${currency} = this many ${orgCurrency}`}
        rules={[{ required: true, message: t`This field is required!` }]}
      >
        <NumberInput min={0} step={0.0001} precision={6} style={{ width: "100%" }} />
      </Form.Item>
    </div>
    <div style={{ flex: 1 }}>
      <Form.Item
        label={<Trans>Rate date</Trans>}
        name="exchangeRateDate"
        rules={[{ required: true, message: t`This field is required!` }]}
      >
        <DatePicker style={{ width: "100%" }} />
      </Form.Item>
    </div>
  </div>
);

// All props are primitives (no callback/object props), so a shallow-equal
// memo is a real win here: this panel does its own fetching/state and
// re-renders on every unrelated keystroke in the surrounding invoice form.
export default memo(PaymentPanel);
