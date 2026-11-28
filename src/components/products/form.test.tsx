import { beforeEach, describe, expect, it, vi } from "vitest";
import { act, fireEvent, render, screen, waitFor } from "@testing-library/react";
import type { ReactNode } from "react";
import { MemoryRouter } from "react-router";
import { App, ConfigProvider } from "antd";
import { I18nProvider } from "@lingui/react";
import { i18n } from "@lingui/core";
import { Provider as JotaiProvider, createStore } from "jotai";
import { productsAtom } from "src/atoms/product";
import { organizationIdAtom } from "src/atoms/organization";
import { currentUserAtom } from "src/atoms/auth";
import type { Product } from "src/types/models";
import ProductForm from "./form";

// form.tsx is the router-state-driven product drawer, unlike the first
// component smoke test (payment-panel, issue #175) it is Jotai- and
// router-heavy — so this test wraps it in its own MemoryRouter (inside the
// harness's Route element) to seed `location.state`, which is what actually
// opens the drawer and selects the product. The API layer is mocked, the same
// named-function stubbing payment-panel.test.tsx already uses.
vi.mock("src/api", () => ({
  GetProducts: vi.fn(),
  GetProduct: vi.fn(),
  CreateProduct: vi.fn(),
  UpdateProduct: vi.fn(),
  DeleteProduct: vi.fn(),
  GetProductUsageCount: vi.fn(),
  GetTaxRates: vi.fn(),
  GetTaxRate: vi.fn(),
  CreateTaxRate: vi.fn(),
  UpdateTaxRate: vi.fn(),
  DeleteTaxRate: vi.fn(),
  GetAccounts: vi.fn(),
  CreateAccount: vi.fn(),
  UpdateAccount: vi.fn(),
  DeleteAccount: vi.fn(),
  GetUnitsOfMeasure: vi.fn(),
  CreateUnitOfMeasure: vi.fn(),
  UpdateUnitOfMeasure: vi.fn(),
  DeleteUnitOfMeasure: vi.fn(),
  GetProductFamilies: vi.fn(),
  CreateProductFamily: vi.fn(),
  UpdateProductFamily: vi.fn(),
  DeleteProductFamily: vi.fn(),
  GetProductBOM: vi.fn(),
  ReplaceProductBOM: vi.fn(),
  GetOrganizations: vi.fn(),
  GetOrganization: vi.fn(),
  CreateOrganization: vi.fn(),
  UpdateOrganization: vi.fn(),
  GetOrganizationLogoDataUri: vi.fn(),
  GetMyOrganizationRole: vi.fn(),
}));

import {
  GetAccounts,
  GetProductBOM,
  GetProducts,
  GetProductUsageCount,
  GetMyOrganizationRole,
  GetTaxRates,
  GetProductFamilies,
  GetUnitsOfMeasure,
  ReplaceProductBOM,
  UpdateProduct,
} from "src/api";
import MessageBridge from "src/components/message-bridge";

const finishedProduct: Product = {
  id: "p1",
  organizationId: "org_1",
  name: "Widget",
  description: null,
  sku: "WIDGET",
  price: 1000,
  unitCost: null,
  unit: null,
  unitOfMeasureId: null,
  familyId: null,
  type: "product",
  category: "finished",
  taxRateId: null,
  stockEnabled: 0,
  stockQuantity: 0,
  serialized: 0,
  createdAt: null,
};

// Same provider stack as src/test-support/render-with-providers, minus its
// outer MemoryRouter — this component needs `location.state` to be open, and
// React Router forbids nesting one Router inside another, so the single
// MemoryRouter is constructed here with the drawer-opening state.
async function renderProductForm(
  state: Record<string, unknown> = { productModal: true, productId: "p1" },
  initialProducts: Product[] = [finishedProduct],
  role?: string,
) {
  const store = createStore();
  store.set(productsAtom, initialProducts);
  if (role) {
    // myOrgRoleAtom asks the server only for a signed-in user in an
    // organization; without these it stays "" (unrestricted).
    vi.mocked(GetMyOrganizationRole).mockResolvedValue({ role, isMember: true } as never);
    store.set(organizationIdAtom, "org_1");
    store.set(currentUserAtom, {
      id: "user_1",
      email: "user@example.test",
      displayName: "Test User",
      role: "user",
      isPlatformAdmin: 0,
      isActive: 1,
      authProvider: "local",
    });
  }

  const Wrapper = ({ children }: { children: ReactNode }) => (
    <JotaiProvider store={store}>
      <I18nProvider i18n={i18n}>
        <ConfigProvider>
          <App>
            <MessageBridge />
            <MemoryRouter initialEntries={[{ pathname: "/products", state }]}>
              {children}
            </MemoryRouter>
          </App>
        </ConfigProvider>
      </I18nProvider>
    </JotaiProvider>
  );

  let result!: ReturnType<typeof render>;
  await act(async () => {
    result = render(<ProductForm />, { wrapper: Wrapper });
    // One macrotask tick so the mocked fetches' effects settle (the same
    // flush render-with-providers performs for its async atoms).
    await new Promise((resolve) => setTimeout(resolve, 0));
  });
  return { store, ...result };
}

describe("ProductForm bill of materials safety (F111 / F117)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(GetProducts).mockResolvedValue({ data: [finishedProduct] } as never);
    vi.mocked(GetTaxRates).mockResolvedValue([]);
    vi.mocked(GetAccounts).mockResolvedValue([]);
    vi.mocked(GetUnitsOfMeasure).mockResolvedValue([]);
    vi.mocked(GetProductFamilies).mockResolvedValue([]);
    vi.mocked(UpdateProduct).mockResolvedValue(finishedProduct);
    vi.mocked(ReplaceProductBOM).mockResolvedValue(undefined as never);
    vi.mocked(GetProductUsageCount).mockResolvedValue(0);
  });

  it("skips the BOM write when the recipe failed to load, while still saving the product", async () => {
    vi.mocked(GetProductBOM).mockRejectedValue(new Error("network down"));

    await renderProductForm();

    // The failure is recorded and surfaced, not swallowed.
    expect(await screen.findByText("Couldn't load this bill of materials")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: "Save" }));

    await waitFor(() => expect(UpdateProduct).toHaveBeenCalledTimes(1));
    // The recipe is unknown, so it must be left alone — not replaced with [].
    expect(ReplaceProductBOM).not.toHaveBeenCalled();
    expect(await screen.findByText(/left unchanged/)).toBeInTheDocument();
  });

  it("still writes a legitimately cleared (empty) recipe after a successful load", async () => {
    vi.mocked(GetProductBOM).mockResolvedValue([]);

    await renderProductForm();
    await waitFor(() => expect(GetProductBOM).toHaveBeenCalledWith("p1"));

    fireEvent.click(screen.getByRole("button", { name: "Save" }));

    await waitFor(() => expect(ReplaceProductBOM).toHaveBeenCalledWith("p1", []));
  });

  it("writes the loaded recipe through on save", async () => {
    vi.mocked(GetProductBOM).mockResolvedValue([
      {
        id: "line_1",
        organizationId: "org_1",
        finishedProductId: "p1",
        componentProductId: "c1",
        quantityPerUnit: 2,
        createdAt: null,
        componentName: "Screw",
        componentSku: "SCR",
        componentUnit: null,
      },
    ]);

    await renderProductForm();
    await waitFor(() => expect(GetProductBOM).toHaveBeenCalledWith("p1"));

    fireEvent.click(screen.getByRole("button", { name: "Save" }));

    await waitFor(() =>
      expect(ReplaceProductBOM).toHaveBeenCalledWith("p1", [
        { componentProductId: "c1", quantityPerUnit: 2 },
      ]),
    );
  });

  it("asks before navigating away to the Bill of Materials screen when fields are dirty (F117)", async () => {
    vi.mocked(GetProductBOM).mockResolvedValue([]);

    await renderProductForm();
    await waitFor(() => expect(GetProductBOM).toHaveBeenCalledWith("p1"));

    // Mark the form dirty the way a user does — programmatic prefill via
    // setFieldsValue deliberately leaves isFieldsTouched() false.
    fireEvent.change(screen.getByLabelText("Name"), { target: { value: "Widget edited" } });
    fireEvent.click(screen.getByText("Open in Bill of Materials screen"));

    expect(
      await screen.findByText(
        "Opening the Bill of Materials screen closes this product and discards your unsaved changes.",
      ),
    ).toBeInTheDocument();
  });
});

describe("ProductForm product code proposal", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(GetTaxRates).mockResolvedValue([]);
    vi.mocked(GetAccounts).mockResolvedValue([]);
    vi.mocked(GetUnitsOfMeasure).mockResolvedValue([]);
    vi.mocked(GetProductFamilies).mockResolvedValue([]);
  });

  it("waits for the catalog before proposing, so the series continues", async () => {
    // Hold the catalog fetch "in flight" until the name has been typed.
    let deliver: (value: unknown) => void = () => {};
    vi.mocked(GetProducts).mockReturnValue(
      new Promise((resolve) => {
        deliver = resolve;
      }) as never,
    );
    const washer = (n: number): Product => ({
      ...finishedProduct,
      id: `w${n}`,
      name: `Machine à laver HGE ${n}kg`,
      sku: `MAL-00${n}`,
    });

    await renderProductForm({ productModal: true }, []);
    fireEvent.change(screen.getByLabelText("Name"), {
      target: { value: "Machine à laver Condor 8kg" },
    });
    const code = screen.getByLabelText("SKU / Product code") as HTMLInputElement;
    // Let the name's effects run: without the catalog there is no proposal.
    await act(async () => {
      await new Promise((resolve) => setTimeout(resolve, 0));
    });
    // Proposing against the empty list would have said "MAC-001".
    expect(code.value).toBe("");

    await act(async () => {
      deliver({ data: [washer(1), washer(2), washer(3)] });
      await new Promise((resolve) => setTimeout(resolve, 0));
    });
    await waitFor(() => expect(code.value).toBe("MAL-004"));
  });
});

describe("ProductForm delete (F167)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(GetProducts).mockResolvedValue({ data: [finishedProduct] } as never);
    vi.mocked(GetTaxRates).mockResolvedValue([]);
    vi.mocked(GetAccounts).mockResolvedValue([]);
    vi.mocked(GetUnitsOfMeasure).mockResolvedValue([]);
    vi.mocked(GetProductFamilies).mockResolvedValue([]);
    vi.mocked(GetProductBOM).mockResolvedValue([]);
  });

  it("offers Delete for a product nothing refers to", async () => {
    vi.mocked(GetProductUsageCount).mockResolvedValue(0);
    await renderProductForm();
    await waitFor(() => expect(GetProductUsageCount).toHaveBeenCalledWith("p1"));
    await waitFor(() => expect(screen.getByRole("button", { name: /Delete/ })).toBeEnabled());
  });

  it("offers Archive instead of Delete for a product with history", async () => {
    vi.mocked(GetProductUsageCount).mockResolvedValue(44);
    await renderProductForm();
    await waitFor(() => expect(GetProductUsageCount).toHaveBeenCalledWith("p1"));
    await waitFor(() => expect(screen.getByRole("button", { name: /Archive/ })).toBeEnabled());
    expect(screen.queryByRole("button", { name: /Delete/ })).not.toBeInTheDocument();
  });

  it("offers Restore for an archived product and says it is archived", async () => {
    vi.mocked(GetProductUsageCount).mockResolvedValue(44);
    const archived = { ...finishedProduct, isArchived: true };
    vi.mocked(GetProducts).mockResolvedValue({ data: [archived] } as never);
    await renderProductForm(undefined, [archived]);
    await waitFor(() => expect(screen.getByRole("button", { name: /Restore/ })).toBeEnabled());
    expect(screen.getByText(/This product is archived/)).toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Archive/ })).not.toBeInTheDocument();
  });
});

describe("ProductForm cost price (F211)", () => {
  const costed = { ...finishedProduct, unitCost: 58957, costFromMovements: true };

  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(GetTaxRates).mockResolvedValue([]);
    vi.mocked(GetAccounts).mockResolvedValue([]);
    vi.mocked(GetUnitsOfMeasure).mockResolvedValue([]);
    vi.mocked(GetProductFamilies).mockResolvedValue([]);
    vi.mocked(GetProductBOM).mockResolvedValue([]);
    vi.mocked(GetProductUsageCount).mockResolvedValue(0);
  });

  it("shows Cost price read-only once goods were received at a cost", async () => {
    vi.mocked(GetProducts).mockResolvedValue({ data: [costed] } as never);
    await renderProductForm(undefined, [costed]);

    await waitFor(() => expect(screen.getByLabelText("Cost price")).toHaveValue("589.57"));
    expect(screen.getByLabelText("Cost price")).toBeDisabled();
  });

  it("still lets the user type a cost before any costed receipt", async () => {
    vi.mocked(GetProducts).mockResolvedValue({ data: [finishedProduct] } as never);
    await renderProductForm(undefined, [finishedProduct]);

    await waitFor(() => expect(screen.getByLabelText("Cost price")).toBeEnabled());
  });
});

describe("ProductForm by role (F170)", () => {
  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(GetProducts).mockResolvedValue({ data: [finishedProduct] } as never);
    vi.mocked(GetTaxRates).mockResolvedValue([]);
    vi.mocked(GetAccounts).mockResolvedValue([]);
    vi.mocked(GetUnitsOfMeasure).mockResolvedValue([]);
    vi.mocked(GetProductFamilies).mockResolvedValue([]);
    vi.mocked(GetProductBOM).mockResolvedValue([]);
    vi.mocked(GetProductUsageCount).mockResolvedValue(0);
  });

  it("is read-only for a role that can't change products", async () => {
    await renderProductForm(undefined, undefined, "accounting");
    // The drawer's own X is also named Close; the footer button is the
    // second one, standing where Cancel was.
    await waitFor(() => expect(screen.getAllByRole("button", { name: /Close/ })).toHaveLength(2));
    expect(screen.queryByRole("button", { name: /Save/ })).not.toBeInTheDocument();
    expect(screen.queryByRole("button", { name: /Delete/ })).not.toBeInTheDocument();
    expect(screen.getByDisplayValue("Widget")).toBeDisabled();
  });

  it("stays editable for Sales", async () => {
    await renderProductForm(undefined, undefined, "sales");
    await waitFor(() => expect(screen.getByRole("button", { name: /Save/ })).toBeInTheDocument());
    expect(screen.getByDisplayValue("Widget")).toBeEnabled();
  });
});
