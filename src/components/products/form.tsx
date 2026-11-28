import { useEffect, useMemo, useState } from "react";
import { Link, useLocation, useNavigate } from "react-router";
import {
  Alert,
  App,
  Button,
  Card,
  Col,
  Drawer,
  Form,
  Input,
  Popconfirm,
  Row,
  Select,
  Space,
  Switch,
  theme,
  Tooltip,
} from "antd";
import NumberInput from "src/components/number-input";
import { useAtom, useAtomValue, useSetAtom } from "jotai";
import { Trans } from "@lingui/react/macro";
import { t } from "@lingui/core/macro";
import { DeleteOutlined, InboxOutlined, UndoOutlined } from "@ant-design/icons";
import get from "lodash/get";
import find from "lodash/find";

import {
  productIdAtom,
  productAtom,
  productsAtom,
  setProductsAtom,
  deleteProductAtom,
  archiveProductAtom,
} from "src/atoms/product";
import { taxRatesAtom, setTaxRatesAtom } from "src/atoms/tax-rate";
import { accountsAtom, setAccountsAtom } from "src/atoms/account";
import { unitsOfMeasureAtom, setUnitsOfMeasureAtom } from "src/atoms/unit-of-measure";
import { productFamiliesAtom, setProductFamiliesAtom } from "src/atoms/product-family";
import { myOrgRoleAtom } from "src/atoms/organization";
import { GetProductBOM, GetProductUsageCount, ReplaceProductBOM } from "src/api";
import { useFetch } from "src/hooks/useFetch";
import { useCanWriteConfig } from "src/hooks/useCanWriteConfig";
import { message } from "src/utils/message";
import { roleCanSeeMenuItem } from "src/layouts/role-menu";
import ScrollShadow from "src/components/scroll-shadow";
import BOMFields from "src/components/products/bom-fields";
import { productOption } from "src/components/products/product-option";
import { proposeProductCode } from "src/utils/product-code";
import type { Product } from "src/types/models";

// The drawer edits price and cost in currency units and the 0/1 flags as
// Checkbox booleans; handleSubmit converts both back.
type ProductFormValues = Omit<
  Partial<Product>,
  "price" | "unitCost" | "stockEnabled" | "serialized"
> & {
  price?: number | null;
  unitCost?: number | null;
  stockEnabled?: boolean;
  serialized?: boolean;
  bom?: Parameters<typeof ReplaceProductBOM>[1];
};

const ProductForm = () => {
  const location = useLocation();
  const navigate = useNavigate();
  const [form] = Form.useForm();
  // Themed modal/message from the app's AntApp context — a static
  // Modal.confirm would render light-styled even in dark mode.
  const { modal } = App.useApp();
  const { token } = theme.useToken();

  const [productId, setProductId] = useAtom(productIdAtom);
  const products = useAtomValue(productsAtom);
  const setProducts = useSetAtom(setProductsAtom);
  const setProduct = useSetAtom(productAtom);
  const [submitting, setSubmitting] = useState(false);
  const deleteProduct = useSetAtom(deleteProductAtom);
  const archiveProduct = useSetAtom(archiveProductAtom);
  const [codeTouched, setCodeTouched] = useState(false);
  const nameValue = Form.useWatch("name", form);

  const taxRates = useAtomValue(taxRatesAtom);
  const setTaxRates = useSetAtom(setTaxRatesAtom);

  const unitsOfMeasure = useAtomValue(unitsOfMeasureAtom);
  const setUnitsOfMeasure = useSetAtom(setUnitsOfMeasureAtom);

  const productFamilies = useAtomValue(productFamiliesAtom);
  const setProductFamilies = useSetAtom(setProductFamiliesAtom);

  const accounts = useAtomValue(accountsAtom);
  const setAccounts = useSetAtom(setAccountsAtom);
  const leafAccountOptions = useMemo(
    () =>
      accounts
        .filter((a) => !a.isGroup)
        .map((a) => ({ value: a.id, label: `${a.code} · ${a.name}` })),
    [accounts],
  );

  const isVisible = get(location.state, "productModal", false);

  // Bill of Materials is section-scoped server-side (api/sections.go): only
  // admin/power_user may read or write /api/products/{id}/bom. Roles without
  // it (general, sales, purchasing, accounting, cashbook) keep the Products
  // page but must not load, render, or save the recipe — an unguarded load
  // would 403 and, worse, leave `bomLoad` "failed", which disables Save for
  // the whole product. Mirrors ROLE_MENU's group-masterdata child list.
  const orgRole = useAtomValue(myOrgRoleAtom);
  const bomAllowed = roleCanSeeMenuItem(orgRole, "group-masterdata", "bill-of-materials");
  // Products are changed by the org-wide roles plus Sales and Purchasing;
  // Accounting and Cash Book see the drawer read-only (audit F170).
  const canWrite = useCanWriteConfig("products");

  const product = useMemo(() => {
    if (!productId) return null;
    return products.find((p) => p.id === productId) ?? null;
  }, [products, productId]);

  // How many records refer to the product being edited: one with any
  // history can't be deleted (the server refuses, audit F167). null while
  // creating a product, before the count arrives, or if it fails to load.
  const { data: usageCount } = useFetch<number | null>(
    isVisible && productId ? [productId] : null,
    () => GetProductUsageCount(productId!),
    null,
  );

  const componentOptions = useMemo(
    () => products.filter((p) => p.category === "component").map(productOption),
    [products],
  );

  // Bill of materials load state (F111). `form.bom` is empty whether the
  // recipe genuinely has no components, is still being fetched, or failed to
  // fetch — and handleSubmit replaces the whole resource, so treating
  // "unknown" as "known-empty" would overwrite a real recipe with nothing on
  // the next save of any field. This records which product the state belongs
  // to (so a stale status can't green-light a write to a different product)
  // and whether the empty-looking form is actually trustworthy:
  //   null                                   -> not an existing finished
  //                                             product: no recipe to fetch,
  //                                             so [] is the real value
  //   { productId, status: "loaded" }        -> successfully loaded (an
  //                                             empty list is a real,
  //                                             user-clearable recipe)
  //   { productId, status: "loading" }       -> unknown, must not write
  //   { productId, status: "failed" }        -> unknown, must not write
  const [bomLoad, setBomLoad] = useState<{
    productId: string;
    status: "loading" | "loaded" | "failed";
  } | null>(null);

  // The product whose recipe the form must hold, or null when there's none
  // to fetch. When it changes (including closing and reopening the drawer,
  // which passes through null) the state is reset during render — to
  // "loading" or to null — before the effect below starts the fetch.
  const bomProductId =
    bomAllowed && isVisible && productId && product?.category === "finished" ? productId : null;
  const [bomLoadFor, setBomLoadFor] = useState<string | null>(null);
  if (bomLoadFor !== bomProductId) {
    setBomLoadFor(bomProductId);
    setBomLoad(bomProductId ? { productId: bomProductId, status: "loading" } : null);
  }

  // Bill of materials is a separate resource server-side (PUT
  // /api/products/{id}/bom), not a field on the product itself — loaded
  // into the same antd Form via Form.List("bom") once we know which
  // existing "finished" product is open, same "load, then let the Form
  // own it" shape as every other field here.
  useEffect(() => {
    if (bomProductId) {
      const productId = bomProductId;
      // Switching product mid-flight must not let the previous product's
      // recipe (or its failure) land on the one now open (F111).
      let cancelled = false;
      GetProductBOM(productId)
        .then((lines) => {
          if (cancelled) return;
          form.setFieldValue(
            "bom",
            lines.map((l) => ({
              componentProductId: l.componentProductId,
              quantityPerUnit: l.quantityPerUnit,
            })),
          );
          setBomLoad({ productId, status: "loaded" });
        })
        .catch((error) => {
          if (cancelled) return;
          // Leave the form empty rather than showing a previous product's
          // lines, but mark the state unknown so handleSubmit skips the PUT.
          form.setFieldValue("bom", []);
          setBomLoad({ productId, status: "failed" });
          message.error(
            error instanceof Error ? error.message : t`Failed to load bill of materials`,
          );
        });
      return () => {
        cancelled = true;
      };
    }
    // New product, service, or component: there is no recipe to fetch, so
    // [] is the real value, not an unknown one (bomLoad is already null).
    form.setFieldValue("bom", []);
  }, [bomProductId, form]);

  // The full (unpaginated) product catalog is only needed while this drawer
  // is actually open — to look up the product being edited, populate the
  // BOM component picker, and derive a collision-free SKU proposal — so it's
  // fetched here rather than unconditionally on every Products list visit.
  // catalogLoaded gates the SKU proposal below: proposing against the
  // previous (or empty) list would suggest a code that's already taken, e.g.
  // "MAL-001" when the series really continues at "MAL-016".
  const [catalogLoaded, setCatalogLoaded] = useState(false);
  // Each opening starts unloaded (reset during render, not in the effect),
  // and so does the "did the user type their own code" flag for a brand-new
  // product, so auto-propose kicks back in.
  const [openedFor, setOpenedFor] = useState({ isVisible, productId });
  if (openedFor.isVisible !== isVisible || openedFor.productId !== productId) {
    setOpenedFor({ isVisible, productId });
    if (isVisible && !openedFor.isVisible) setCatalogLoaded(false);
    if (isVisible && !productId) setCodeTouched(false);
  }
  useEffect(() => {
    if (isVisible) {
      let active = true;
      setProducts().finally(() => {
        if (active) setCatalogLoaded(true);
      });
      setTaxRates();
      setAccounts();
      setUnitsOfMeasure();
      setProductFamilies();
      return () => {
        active = false;
      };
    }
  }, [isVisible, setProducts, setTaxRates, setAccounts, setUnitsOfMeasure, setProductFamilies]);

  useEffect(() => {
    const navProductId = get(location.state, "productId");
    if (isVisible && navProductId) {
      setProductId(navProductId);
    } else if (!isVisible) {
      setProductId(null);
      form.resetFields();
    }
  }, [isVisible, location.state, setProductId, form]);

  // Propose a PREFIX-NNN code for new products (src/utils/product-code.ts:
  // continue the series of the most similarly named product, else start one
  // from the name), unless the user has already typed one in themselves.
  // Waits for the catalog, so a name typed before it arrives gets its
  // proposal once it does.
  useEffect(() => {
    if (productId || codeTouched || !nameValue || !catalogLoaded) return;
    form.setFieldValue("sku", proposeProductCode(nameValue, products));
  }, [nameValue, productId, codeTouched, catalogLoaded, products, form]);

  // Prefill a new product's Base unit of measure from the org's default —
  // otherwise Settings' "Default for new products" checkbox has no effect
  // anywhere, since units of measure are fetched async and can't go in
  // initialValues.
  useEffect(() => {
    if (!isVisible || productId || !unitsOfMeasure.length) return;
    const defaultUnit = find(unitsOfMeasure, { isDefault: 1 });
    if (defaultUnit) form.setFieldValue("unitOfMeasureId", defaultUnit.id);
  }, [isVisible, productId, unitsOfMeasure, form]);

  useEffect(() => {
    if (product) {
      form.setFieldsValue({
        ...product,
        price: product.price / 100,
        unitCost: product.unitCost != null ? product.unitCost / 100 : null,
        stockEnabled: product.stockEnabled === 1,
        serialized: product.serialized === 1,
      });
    } else if (!productId) {
      form.resetFields();
    }
  }, [product, productId, form]);

  const handleClose = () => {
    setProductId(null);
    form.resetFields();
    navigate(location.pathname, { state: { productModal: false } });
  };

  const handleSubmit = async (values: ProductFormValues) => {
    setSubmitting(true);
    const stockEnabled = values.type === "product" && values.stockEnabled ? 1 : 0;
    // The hidden "unit" field exists to round-trip a *legacy* free-text unit
    // through this full-replace update untouched (see its comment below) —
    // it must not resurrect a value the user just cleared on a product that
    // did have a Base unit of measure selected.
    const clearedUnitOfMeasure = !!product?.unitOfMeasureId && !values.unitOfMeasureId;
    // familyId: antd's allowClear sets the value to undefined, which
    // JSON.stringify drops — but the server needs "" to clear the family.
    // An omitted familyId silently keeps the stored one.
    if (values.familyId === undefined) {
      values.familyId = product?.familyId ? "" : undefined;
    }
    try {
      await setProduct({
        ...values,
        unit: clearedUnitOfMeasure ? null : values.unit,
        price: Math.round((values.price ?? 0) * 100),
        unitCost: values.unitCost != null ? Math.round(values.unitCost * 100) : null,
        stockEnabled,
        serialized: stockEnabled && values.serialized ? 1 : 0,
      });
      // The bill of materials is its own resource (PUT /api/products/{id}/bom)
      // — only meaningful for an existing "finished" product, since the card
      // itself doesn't render (and values.bom is never edited) otherwise.
      // ReplaceProductBOM is a raw API call, not atom-wrapped, so it needs
      // its own toast on failure — setProduct's atom already has one built in.
      if (bomAllowed && productId && values.category === "finished") {
        // F111: only replace the recipe when this product's BOM is actually
        // known. `bomLoad === null` means "not an existing finished product"
        // ([] is the real value); a `loading`/`failed` status — or one left
        // over from a *different* product — means unknown, and sending []
        // would wipe a real recipe. The rest of the product still saves
        // either way; only this one write is skipped, with a clear toast.
        const bomUnknown =
          bomLoad !== null && (bomLoad.productId !== productId || bomLoad.status !== "loaded");
        if (bomUnknown) {
          message.warning(
            t`Bill of materials couldn't be loaded, so it was left unchanged. Reopen this product to edit its recipe.`,
          );
        } else {
          try {
            await ReplaceProductBOM(productId, values.bom ?? []);
          } catch (error) {
            message.error(
              error instanceof Error ? error.message : t`Failed to save bill of materials`,
            );
            throw error;
          }
        }
      }
      handleClose();
    } catch {
      // setProduct/ReplaceProductBOM already toasted the error — keep the
      // drawer open with the user's input intact rather than closing on a
      // failed save.
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async () => {
    if (productId) {
      setSubmitting(true);
      const success = await deleteProduct(productId);
      if (success) handleClose();
      setSubmitting(false);
    }
  };

  const handleArchive = async (archived: boolean) => {
    if (!productId) return;
    setSubmitting(true);
    const ok = await archiveProduct({ productId, archived });
    setSubmitting(false);
    if (ok) handleClose();
  };

  return (
    <Drawer
      title={productId ? <Trans>Edit product</Trans> : <Trans>New product</Trans>}
      open={isVisible}
      placement="right"
      size={640}
      onClose={handleClose}
      footer={
        <div style={{ display: "flex", justifyContent: "space-between" }}>
          <div>
            {/* A product with history can't be deleted, only archived
                (audit F167); Delete waits for the usage count. */}
            {canWrite && productId && usageCount === null && (
              <Button danger disabled icon={<DeleteOutlined />}>
                <Trans>Delete</Trans>
              </Button>
            )}
            {canWrite && productId && product && !product.isArchived && !!usageCount && (
              <Popconfirm
                title={<Trans>Archive this product?</Trans>}
                description={
                  <div style={{ maxWidth: 320 }}>
                    <Trans>
                      It has history ({usageCount} records — stock movements, document lines or
                      recipes), so it can't be deleted. Archived, it leaves the product pickers and
                      the product list but stays on its documents and in stock reports. You can
                      restore it later.
                    </Trans>
                  </div>
                }
                onConfirm={() => handleArchive(true)}
                okText={<Trans>Archive</Trans>}
                cancelText={<Trans>Cancel</Trans>}
                placement="topRight"
              >
                <Button icon={<InboxOutlined />} loading={submitting}>
                  <Trans>Archive</Trans>
                </Button>
              </Popconfirm>
            )}
            {canWrite && productId && product?.isArchived && (
              <Button
                icon={<UndoOutlined />}
                loading={submitting}
                onClick={() => handleArchive(false)}
                style={{ marginRight: 8 }}
              >
                <Trans>Restore</Trans>
              </Button>
            )}
            {canWrite && productId && usageCount === 0 && (
              <Popconfirm
                title={<Trans>Are you sure you want to delete this product?</Trans>}
                onConfirm={handleDelete}
                okText={<Trans>Yes</Trans>}
                cancelText={<Trans>No</Trans>}
                placement="topRight"
              >
                <Button danger icon={<DeleteOutlined />} loading={submitting}>
                  <Trans>Delete</Trans>
                </Button>
              </Popconfirm>
            )}
          </div>
          <Space>
            <Button onClick={handleClose}>
              {canWrite ? <Trans>Cancel</Trans> : <Trans>Close</Trans>}
            </Button>
            {canWrite && (
              <Button type="primary" loading={submitting} onClick={() => form.submit()}>
                <Trans>Save</Trans>
              </Button>
            )}
          </Space>
        </div>
      }
    >
      <ScrollShadow>
        {product?.isArchived && (
          <Alert
            type="info"
            showIcon
            style={{ marginBottom: 12 }}
            message={
              <Trans>
                This product is archived: it is hidden from the product pickers and the product
                list, and stays on its documents. Restore it to sell or buy it again.
              </Trans>
            }
          />
        )}
        <Form
          form={form}
          layout="vertical"
          onFinish={handleSubmit}
          initialValues={{ type: "service", stockEnabled: false, serialized: false, bom: [] }}
          disabled={!canWrite}
        >
          <Card size="small" title={<Trans>Details</Trans>} style={{ marginBottom: 12 }}>
            <Row gutter={[16, 0]}>
              <Col xs={24} md={16}>
                <Form.Item
                  name="name"
                  label={<Trans>Name</Trans>}
                  rules={[{ required: true, message: t`Name is required` }]}
                >
                  <Input placeholder={t`Product or service name`} />
                </Form.Item>
              </Col>
              <Col xs={24} md={8}>
                <Form.Item
                  name="sku"
                  label={<Trans>SKU / Product code</Trans>}
                  rules={[{ required: true, message: t`Product code is required` }]}
                >
                  <Input placeholder={t`e.g. SVC-001`} onChange={() => setCodeTouched(true)} />
                </Form.Item>
              </Col>

              <Col xs={24} md={8}>
                <Form.Item name="type" label={<Trans>Type</Trans>} rules={[{ required: true }]}>
                  <Select
                    onChange={(val) => {
                      if (val === "service") form.setFieldValue("stockEnabled", false);
                    }}
                  >
                    <Select.Option value="service">
                      <Trans>Service</Trans>
                    </Select.Option>
                    <Select.Option value="product">
                      <Trans>Product</Trans>
                    </Select.Option>
                  </Select>
                </Form.Item>
              </Col>
              <Col xs={24} md={8}>
                <Form.Item noStyle shouldUpdate={(prev, cur) => prev.type !== cur.type}>
                  {({ getFieldValue }) =>
                    getFieldValue("type") === "product" ? (
                      <Form.Item
                        name="category"
                        label={<Trans>Category</Trans>}
                        tooltip={
                          <Trans>
                            Optional — filters this product out of purchasing pickers (if "Finished
                            good") or sales pickers (if "Component / intermediate"). Leave unset if
                            it's neither.
                          </Trans>
                        }
                      >
                        <Select allowClear placeholder={t`Unclassified`}>
                          <Select.Option value="finished">
                            <Trans>Finished good</Trans>
                          </Select.Option>
                          <Select.Option value="component">
                            <Trans>Component / intermediate</Trans>
                          </Select.Option>
                        </Select>
                      </Form.Item>
                    ) : null
                  }
                </Form.Item>
              </Col>
              <Col xs={24} md={8}>
                <Form.Item noStyle shouldUpdate={(prev, cur) => prev.type !== cur.type}>
                  {({ getFieldValue }) =>
                    getFieldValue("type") === "product" ? (
                      <Form.Item
                        name="stockEnabled"
                        label={<Trans>Track inventory</Trans>}
                        valuePropName="checked"
                      >
                        <Switch
                          onChange={(checked) => {
                            if (!checked) form.setFieldValue("serialized", false);
                          }}
                        />
                      </Form.Item>
                    ) : null
                  }
                </Form.Item>
              </Col>
              {/* Only rendered while the switch shows: an always-present empty
                  Col used to push Category onto a row of its own. */}
              <Form.Item
                noStyle
                shouldUpdate={(prev, cur) =>
                  prev.type !== cur.type || prev.stockEnabled !== cur.stockEnabled
                }
              >
                {({ getFieldValue }) =>
                  getFieldValue("type") === "product" && getFieldValue("stockEnabled") ? (
                    <Col xs={24} md={8}>
                      {/* Tooltip must wrap the whole Form.Item, not sit inside it as
                          the Switch's parent — Form.Item injects `checked`/`onChange`
                          onto its direct child, and Tooltip doesn't forward those
                          through to Switch, which silently breaks the field (the
                          switch visually toggles via its own uncontrolled state, but
                          the value never reaches the form). */}
                      <Tooltip
                        title={
                          product && product.stockQuantity !== 0 ? (
                            <Trans>Adjust stock to zero first</Trans>
                          ) : undefined
                        }
                      >
                        <Form.Item
                          name="serialized"
                          label={<Trans>Track serial numbers</Trans>}
                          valuePropName="checked"
                          extra={
                            product && product.stockQuantity !== 0 ? (
                              <Trans>
                                Cannot change while stock is non-zero ({product.stockQuantity}) —
                                adjust stock to zero first.
                              </Trans>
                            ) : undefined
                          }
                        >
                          <Switch
                            disabled={!canWrite || (!!product && product.stockQuantity !== 0)}
                          />
                        </Form.Item>
                      </Tooltip>
                    </Col>
                  ) : null
                }
              </Form.Item>

              <Col xs={24}>
                <Form.Item
                  name="description"
                  label={<Trans>Description</Trans>}
                  style={{ marginBottom: 0 }}
                >
                  <Input.TextArea rows={2} placeholder={t`Optional description or notes`} />
                </Form.Item>
              </Col>
            </Row>
          </Card>

          <Card size="small" title={<Trans>Pricing</Trans>} style={{ marginBottom: 12 }}>
            <Row gutter={[16, 0]}>
              <Col xs={24} md={12}>
                <Form.Item
                  name="price"
                  label={<Trans>Price</Trans>}
                  rules={[{ required: true, message: t`Price is required` }]}
                >
                  <NumberInput
                    min={0}
                    precision={2}
                    step={0.01}
                    style={{ width: "100%" }}
                    placeholder="0.00"
                  />
                </Form.Item>
              </Col>
              {/* Once goods are received at a cost, the server treats this as
                  a weighted average replayed from the stock movement history
                  and ignores anything sent here (audit F211) — so it is
                  read-only for such a product. Until then it's the user's
                  own figure. */}
              <Col xs={24} md={12}>
                <Form.Item
                  name="unitCost"
                  label={<Trans>Cost price</Trans>}
                  tooltip={
                    product?.costFromMovements ? (
                      <Trans>
                        The weighted average of the goods received at a cost, so it can't be typed.
                      </Trans>
                    ) : (
                      <Trans>
                        Calculated as a weighted average once goods are received at a cost.
                      </Trans>
                    )
                  }
                >
                  <NumberInput
                    min={0}
                    precision={2}
                    step={0.01}
                    style={{ width: "100%" }}
                    placeholder="0.00"
                    disabled={!canWrite || !!product?.costFromMovements}
                  />
                </Form.Item>
              </Col>
              {/* Carries the legacy free-text unit value through unedited —
                  UpdateProduct is a full replace, not a partial update, so
                  without this a resave of an old product (unit set, no
                  unitOfMeasureId) would silently wipe it to null. The
                  server overwrites this with the selected unit of measure's
                  name whenever unitOfMeasureId is set (resolveProductUnit),
                  so this only matters for legacy data with no selection. */}
              <Form.Item name="unit" hidden>
                <Input />
              </Form.Item>
              <Col xs={24} md={12}>
                <Form.Item name="unitOfMeasureId" label={<Trans>Base unit of measure</Trans>}>
                  <Select
                    allowClear
                    showSearch
                    placeholder={t`Select a unit of measure`}
                    optionFilterProp="label"
                    options={unitsOfMeasure.map((u) => ({ value: u.id, label: u.name }))}
                    popupRender={(menu) => (
                      <>
                        {menu}
                        <div style={{ borderTop: `1px solid ${token.colorSplit}`, padding: 8 }}>
                          {/* Not a plain <Link>: this drawer's visibility is
                              router state, so navigating away unmounts it and
                              silently discards everything typed so far. Ask
                              first when there is something to lose (F88). */}
                          <a
                            href="/settings/units-of-measure"
                            onClick={(e) => {
                              e.stopPropagation();
                              e.preventDefault();
                              if (!form.isFieldsTouched()) {
                                navigate("/settings/units-of-measure");
                                return;
                              }
                              modal.confirm({
                                title: t`Leave without saving?`,
                                content: t`Managing units of measure closes this product and discards your unsaved changes.`,
                                okText: t`Discard and continue`,
                                cancelText: t`Stay here`,
                                onOk: () => navigate("/settings/units-of-measure"),
                              });
                            }}
                          >
                            <Trans>Manage units of measure</Trans>
                          </a>
                        </div>
                      </>
                    )}
                  />
                </Form.Item>
              </Col>
              <Col xs={24} md={12}>
                <Form.Item name="familyId" label={<Trans>Family</Trans>}>
                  <Select
                    allowClear
                    showSearch
                    placeholder={t`Select a family`}
                    optionFilterProp="label"
                    options={productFamilies.map((f) => ({ value: f.id, label: f.name }))}
                  />
                </Form.Item>
              </Col>
              <Col xs={24} md={12}>
                <Form.Item name="taxRateId" label={<Trans>Default tax rate</Trans>}>
                  <Select allowClear placeholder={t`Select tax rate`}>
                    {taxRates.map((tr) => (
                      <Select.Option key={tr.id} value={tr.id}>
                        {tr.name} ({tr.percentage}%)
                      </Select.Option>
                    ))}
                  </Select>
                </Form.Item>
              </Col>
            </Row>
          </Card>

          <Form.Item noStyle shouldUpdate={(prev, cur) => prev.category !== cur.category}>
            {({ getFieldValue }) =>
              productId && bomAllowed && getFieldValue("category") === "finished" ? (
                <Card
                  size="small"
                  title={<Trans>Bill of Materials</Trans>}
                  extra={
                    // Same F88 guard as the units-of-measure link above: this
                    // drawer's visibility is router state, so navigating away
                    // unmounts it and silently discards everything typed so
                    // far. Ask first when there is something to lose (F117).
                    <Link
                      to="/bill-of-materials"
                      state={{ bomModal: true, productId }}
                      onClick={(e) => {
                        e.stopPropagation();
                        e.preventDefault();
                        if (!form.isFieldsTouched()) {
                          navigate("/bill-of-materials", {
                            state: { bomModal: true, productId },
                          });
                          return;
                        }
                        modal.confirm({
                          title: t`Leave without saving?`,
                          content: t`Opening the Bill of Materials screen closes this product and discards your unsaved changes.`,
                          okText: t`Discard and continue`,
                          cancelText: t`Stay here`,
                          onOk: () =>
                            navigate("/bill-of-materials", {
                              state: { bomModal: true, productId },
                            }),
                        });
                      }}
                    >
                      <Trans>Open in Bill of Materials screen</Trans>
                    </Link>
                  }
                  style={{ marginBottom: 12 }}
                >
                  {bomLoad?.productId === productId && bomLoad.status === "failed" && (
                    <Alert
                      type="error"
                      showIcon
                      style={{ marginBottom: 12 }}
                      message={<Trans>Couldn't load this bill of materials</Trans>}
                      description={
                        <Trans>
                          The recipe is unknown, so saving this product won't change it. Reopen the
                          product to try again.
                        </Trans>
                      }
                    />
                  )}
                  <BOMFields fieldName="bom" componentOptions={componentOptions} />
                </Card>
              ) : null
            }
          </Form.Item>

          <Card size="small" title={<Trans>Accounting</Trans>}>
            <Row gutter={[16, 0]}>
              <Col xs={24} md={12}>
                <Form.Item
                  name="revenueAccountId"
                  label={<Trans>Revenue account</Trans>}
                  tooltip={
                    <Trans>
                      Overrides the organization's default revenue account on a sales invoice line.
                    </Trans>
                  }
                >
                  <Select
                    allowClear
                    showSearch
                    placeholder={t`Organization default`}
                    options={leafAccountOptions}
                    optionFilterProp="label"
                  />
                </Form.Item>
              </Col>
              <Col xs={24} md={12}>
                <Form.Item
                  name="expenseAccountId"
                  label={<Trans>Expense account</Trans>}
                  tooltip={
                    <Trans>
                      Overrides the organization's default expense account on a vendor bill line.
                    </Trans>
                  }
                  style={{ marginBottom: 0 }}
                >
                  <Select
                    allowClear
                    showSearch
                    placeholder={t`Organization default`}
                    options={leafAccountOptions}
                    optionFilterProp="label"
                  />
                </Form.Item>
              </Col>
            </Row>
          </Card>
        </Form>
      </ScrollShadow>
    </Drawer>
  );
};

export default ProductForm;
