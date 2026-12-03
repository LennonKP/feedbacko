import { test, expect, type Page } from "@playwright/test";

async function openBilling(page: Page, billing: object) {
  await page.route("**/api/billing", (route) =>
    route.fulfill({ json: billing }),
  );
  await page.goto("/entrar");
  await page
    .getByRole("textbox", { name: /e-mail/i })
    .fill("convidado@feedbacko.test");
  await page.getByLabel("Senha", { exact: true }).fill("FeedbackoDemo2026!");
  await page.getByRole("button", { name: /Entrar/i }).click();
  await expect(page).toHaveURL(/\/(times)?$/);
  await page.goto("/times");
  await expect(
    page.getByText("Feedbacko · R$ 50/mês", { exact: true }),
  ).toBeVisible();
}
const available = {
  enabled: true,
  amount: 50,
  currency: "BRL",
  subscription: null,
  paidThrough: null,
};

test.afterEach(async ({ page }, info) => {
  expect(
    await page.evaluate(
      () => document.documentElement.scrollWidth <= window.innerWidth,
    ),
  ).toBeTruthy();
  await page.screenshot({
    path: info.outputPath("billing.png"),
    fullPage: true,
  });
});

test("plano mensal abre checkout sem ativar acesso pelo retorno", async ({
  page,
}) => {
  await openBilling(page, available);
  let calls = 0;
  await page.route("**/api/billing/checkout", async (route) => {
    calls++;
    const body = route.request().postData();
    expect(body).toBeNull(); // Amount and ownership are always determined by the server.
    await route.fulfill({
      json: {
        checkoutUrl:
          "https://www.mercadopago.com.br/subscriptions/checkout?preapproval_id=fake",
      },
    });
  });
  await page.route("https://www.mercadopago.com.br/**", (route) =>
    route.fulfill({
      contentType: "text/html",
      body: "<h1>Checkout simulado</h1>",
    }),
  );
  await page.getByRole("button", { name: "Assinar por R$ 50/mês" }).click();
  await expect(page).toHaveURL(/mercadopago.com.br/);
  expect(calls).toBe(1);
  await page.goto("/times?checkout=return");
  await expect(
    page.getByRole("button", { name: "Criar time", exact: true }),
  ).toHaveCount(0);
  await expect(
    page.getByRole("button", { name: "Assinar por R$ 50/mês" }),
  ).toBeVisible();
});

test("autorização aguarda pagamento e permite atualizar status", async ({
  page,
}) => {
  await openBilling(page, {
    ...available,
    subscription: { status: "authorized", cancelRequested: false },
  });
  await expect(
    page.getByText(/Aguardando confirmação da cobrança/),
  ).toBeVisible();
  await expect(page.getByRole("button", { name: /Assinar por/ })).toHaveCount(
    0,
  );
  let calls = 0;
  await page.route("**/api/billing/sync", async (route) => {
    calls++;
    await route.fulfill({ status: 204 });
  });
  await page.getByRole("button", { name: "Atualizar pagamento" }).click();
  await expect(page.getByRole("status")).toContainText("Status atualizado");
  expect(calls).toBe(1);
});

test("cancelamento preserva período pago e não oferece nova cobrança", async ({
  page,
}) => {
  const billing = {
    ...available,
    paidThrough: new Date(Date.now() + 10 * 86400000).toISOString(),
    subscription: { status: "authorized", cancelRequested: false },
  };
  await openBilling(page, billing);
  let calls = 0;
  await page.route("**/api/billing/cancel", async (route) => {
    calls++;
    billing.subscription = { status: "cancelled", cancelRequested: true };
    await route.fulfill({ status: 204 });
  });
  page.on("dialog", (dialog) => dialog.accept());
  await page.getByRole("button", { name: "Cancelar renovação" }).click();
  await expect(
    page.getByText("Renovação cancelada", { exact: true }),
  ).toBeVisible();
  await expect(page.getByText(/Período pago até/)).toBeVisible();
  await expect(page.getByRole("button", { name: /Assinar por/ })).toHaveCount(
    0,
  );
  expect(calls).toBe(1);
});

test("assinatura cancelada e vencida permite nova contratação", async ({
  page,
}) => {
  await openBilling(page, {
    ...available,
    paidThrough: "2020-01-01T00:00:00Z",
    subscription: { status: "cancelled", cancelRequested: true },
  });
  await expect(
    page.getByRole("button", { name: "Assinar por R$ 50/mês" }),
  ).toBeVisible();
});

test("checkout sem credenciais fica indisponível com informação clara", async ({
  page,
}) => {
  await openBilling(page, { ...available, enabled: false });
  await expect(
    page.getByText("A contratação online estará disponível em breve."),
  ).toBeVisible();
  await expect(page.getByRole("button", { name: /Assinar por/ })).toHaveCount(
    0,
  );
});
