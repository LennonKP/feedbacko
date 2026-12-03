import { test, expect, type Page } from "@playwright/test";
import path from "node:path";
const password = "FeedbackoDemo2026!";
async function login(page: Page, person: string) {
  await page.goto("/entrar");
  await page
    .getByRole("textbox", { name: /e-mail/i })
    .fill(`${person}@feedbacko.test`);
  await page.getByLabel("Senha", { exact: true }).fill(password);
  await page.getByRole("button", { name: /Entrar/i }).click();
  await expect(page).toHaveURL(/\/(times)?$/);
}
async function select(page: Page, team: string) {
  await page.goto("/times");
  await page
    .getByRole("button", { name: new RegExp(team) })
    .first()
    .click();
  await expect(
    page.getByRole("heading", { name: `Pessoas em ${team}`, exact: true }),
  ).toBeVisible();
}
async function layout(page: Page) {
  await expect
    .poll(() =>
      page.evaluate(
        () => document.documentElement.scrollWidth <= window.innerWidth,
      ),
    )
    .toBeTruthy();
  for (const img of await page.locator("img").all()) {
    await expect
      .poll(() =>
        img.evaluate(
          (el: HTMLImageElement) => el.complete && el.naturalWidth > 0,
        ),
      )
      .toBeTruthy();
  }
}
test.beforeEach(async ({ page }) => {
  const errors: string[] = [];
  page.on("pageerror", (e) => errors.push(e.message));
  page.on("response", (r) => {
    if (r.status() >= 500) errors.push(`${r.status()} ${r.url()}`);
  });
  (page as any).demoErrors = errors;
});
test.afterEach(async ({ page }, info) => {
  await layout(page);
  await page.screenshot({
    path: info.outputPath("screen.png"),
    fullPage: true,
  });
  expect((page as any).demoErrors).toEqual([]);
});
test("dona alterna times e consulta aprovações no painel", async ({ page }) => {
  await login(page, "marina");
  await select(page, "Café Horizonte");
  await expect(page.getByText(/sem limite de quantidade/)).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Criar time", exact: true }),
  ).toBeVisible();
  await expect(page.getByRole("button", { name: /Ateliê Aurora/ })).toHaveCount(
    0,
  );
  await page.getByRole("link", { name: /Gerenciar entregas/ }).click();
  await page.getByRole("tab", { name: "Aprovadas", exact: true }).click();
  await expect(
    page.getByText("Histórico · Da primeira ideia à aprovação", {
      exact: true,
    }),
  ).toBeVisible();
  await select(page, "Lume · Equipe de marketing");
  await expect(
    page.getByRole("button", {
      name: /Restrita · Direção de arte confidencial/,
    }),
  ).toBeVisible();
});
test("revisora não vê rascunhos nem conteúdo restrito a outra pessoa", async ({
  page,
}) => {
  await login(page, "ana");
  await select(page, "Café Horizonte");
  await expect(
    page.getByRole("button", { name: "Criar time", exact: true }),
  ).toHaveCount(0);
  await expect(
    page.getByRole("button", { name: /Rascunho · Card/ }),
  ).toHaveCount(0);
  await select(page, "Lume · Equipe de marketing");
  await expect(
    page.getByRole("button", {
      name: /Restrita · Direção de arte confidencial/,
    }),
  ).toHaveCount(0);
  const denied = await page.request.post("/api/clients", {
    data: { name: "Não permitido" },
  });
  expect(denied.status()).toBe(403);
  await page
    .getByRole("button", { name: /Campanha · Aprovação de Ana e Lucas/ })
    .click();
  await expect(
    page.getByText("Ana Martins: aprovou", { exact: true }),
  ).toBeVisible();
  await expect(
    page.getByText("Lucas Ferreira: pendente", { exact: true }),
  ).toBeVisible();
});
test("rodadas antigas preservam imagens e decisões anteriores", async ({
  page,
}) => {
  await login(page, "ana");
  await select(page, "Café Horizonte");
  await page
    .getByRole("button", { name: /Histórico · Da primeira ideia à aprovação/ })
    .click();
  await expect(page.getByText("Aprovada", { exact: true })).toBeVisible();
  await page
    .getByLabel("Rodada de revisão")
    .selectOption({ label: "Rodada 1 · encerrada" });
  await expect(
    page.getByText("Alterações solicitadas · rodada encerrada", {
      exact: true,
    }),
  ).toBeVisible();
  await expect(
    page.getByText("Vamos trocar a chamada para algo mais pessoal.", {
      exact: true,
    }),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Aprovar", exact: true }),
  ).toHaveCount(0);
});
test("criador faz upload e dois revisores alteram a aprovação", async ({
  page,
  browser,
}) => {
  await login(page, "pedro");
  await select(page, "Lume · Equipe de marketing");
  const clients = await (await page.request.get("/api/clients")).json();
  const categories = await (await page.request.get("/api/categories")).json();
  const created = await page.request.post("/api/posts", {
    data: {
      clientId: clients.clients[0].id,
      categoryId: categories.categories[0].id,
      title: `Teste automático ${Date.now()}`,
      description: "Exercício descartável do Playwright",
      deliveryAt: "2026-11-15",
      pieces: [],
    },
  });
  expect(created.status()).toBe(201);
  const post = await created.json();
  const contexts = [];
  try {
    await page.goto(`/posts/${post.id}`);
    await page
      .locator("input[type=file]")
      .setInputFiles(
        path.resolve(import.meta.dirname, "../../demo/assets/lume.png"),
      );
    await page
      .getByRole("button", { name: "Adicionar peça", exact: true })
      .click();
    await expect(
      page.getByRole("img", { name: "Peça 1", exact: true }),
    ).toBeVisible();
    await page.getByText("Enviar uma nova rodada", { exact: true }).click();
    await page.getByLabel("Quem precisa aprovar?").selectOption("specific");
    await page.getByLabel("Ana Martins", { exact: true }).check();
    await page.getByLabel("Lucas Ferreira", { exact: true }).check();
    await page
      .getByRole("button", { name: "Enviar rodada para revisão", exact: true })
      .click();
    await expect(
      page.getByText("Aguardando aprovações", { exact: true }),
    ).toBeVisible();
    for (const person of ["ana", "lucas"]) {
      const context = await browser.newContext({
        baseURL: "http://localhost:5173",
        viewport: page.viewportSize()!,
      });
      contexts.push(context);
      const reviewer = await context.newPage();
      await login(reviewer, person);
      await select(reviewer, "Lume · Equipe de marketing");
      await reviewer
        .getByRole("button", { name: new RegExp(post.title) })
        .click();
      await reviewer
        .getByRole("button", { name: "Aprovar", exact: true })
        .click();
      await expect(
        reviewer.getByText(
          person === "ana" ? "Aguardando aprovações" : "Aprovada",
          { exact: true },
        ),
      ).toBeVisible();
      if (person === "ana") {
        await reviewer.getByLabel("Sua avaliação").fill("Ajustar a chamada.");
        await reviewer
          .getByRole("button", { name: "Solicitar alterações", exact: true })
          .click();
        await expect(
          reviewer.getByText("Alterações solicitadas", { exact: true }),
        ).toBeVisible();
        await reviewer
          .getByRole("button", { name: "Aprovar", exact: true })
          .click();
        await expect(
          reviewer.getByText("Aguardando aprovações", { exact: true }),
        ).toBeVisible();
      }
      await layout(reviewer);
    }
    await page
      .getByRole("button", { name: "Atualizar revisão", exact: true })
      .click();
    await expect(page.getByText("Aprovada", { exact: true })).toBeVisible();
  } finally {
    for (const context of contexts) await context.close();
    await page.request.delete(`/api/posts/${post.id}`);
  }
});
test("contas sem time e com plano vencido têm estados claros", async ({
  page,
}) => {
  await login(page, "convidado");
  await expect(
    page.getByText(/Você ainda não participa de nenhum time/),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Criar time", exact: true }),
  ).toHaveCount(0);
  await page.getByRole("button", { name: "Sair", exact: true }).click();
  await expect(page).toHaveURL(/\/entrar$/);
  await expect(page.getByRole("textbox", { name: /e-mail/i })).toBeVisible();
  await login(page, "expirado");
  await page.goto("/times");
  await expect(
    page.getByRole("heading", {
      name: "Pessoas em Arquivo · Plano vencido",
      exact: true,
    }),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Criar time", exact: true }),
  ).toHaveCount(0);
  await expect(
    page.getByText(
      "Seu plano não está ativo. Seus times continuam disponíveis para consulta.",
      { exact: true },
    ),
  ).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Enviar convite", exact: true }),
  ).toHaveCount(0);
});

test("convite chega por e-mail e permite cadastro gratuito", async ({
  page,
  browser,
}, info) => {
  await login(page, "marina");
  await select(page, "Lume · Equipe de marketing");
  const email = `teste-${Date.now()}@feedbacko.test`;
  await page.getByLabel("Convidar por e-mail").fill(email);
  await page
    .getByRole("button", { name: "Enviar convite", exact: true })
    .click();
  await expect(page.getByRole("status")).toContainText("Convite criado");
  let id = "";
  await expect
    .poll(async () => {
      const inbox = await (
        await page.request.get("http://localhost:18025/api/v1/messages")
      ).json();
      id =
        inbox.messages.find((m: any) =>
          m.To.some((recipient: any) => recipient.Address === email),
        )?.ID ?? "";
      return id;
    })
    .not.toBe("");
  const mail = await (
    await page.request.get(`http://localhost:18025/api/v1/message/${id}`)
  ).json();
  const link = mail.Text.match(/http[^\s]+\/convite#[A-Za-z0-9_-]+/)[0];
  const invited = await browser.newContext({
    baseURL: "http://localhost:5173",
    viewport: page.viewportSize()!,
  });
  let user = "";
  try {
    const guest = await invited.newPage();
    await guest.goto(link);
    await expect(
      guest.getByText(
        "Sua participação é gratuita. Não precisa contratar um plano.",
        { exact: true },
      ),
    ).toBeVisible();
    await guest.screenshot({
      path: info.outputPath("convite.png"),
      fullPage: true,
    });
    await guest
      .getByLabel("Como podemos chamar você?")
      .fill("Pessoa do teste automático");
    await guest.getByLabel("Crie uma senha").fill(password);
    await guest
      .getByRole("button", {
        name: "Criar conta gratuita e aceitar",
        exact: true,
      })
      .click();
    await expect(guest).toHaveURL(/\/times$/);
    await expect(
      guest.getByRole("heading", {
        name: "Pessoas em Lume · Equipe de marketing",
        exact: true,
      }),
    ).toBeVisible();
    await expect(
      guest.getByRole("button", { name: "Criar time", exact: true }),
    ).toHaveCount(0);
    const session = await (await guest.request.get("/api/auth/session")).json();
    user = session.user.id;
    expect(
      (await (await guest.request.get("/api/account/plan")).json()).plan,
    ).toBeNull();
    await layout(guest);
  } finally {
    await invited.close();
    if (user) {
      const teams = await (await page.request.get("/api/teams")).json();
      const team = teams.teams.find(
        (t: any) => t.name === "Lume · Equipe de marketing",
      );
      await page.request.delete(`/api/teams/${team.id}/members/${user}`);
    }
  }
});

test("cadastro edição e exclusão de cliente pela interface", async ({
  page,
}) => {
  await login(page, "marina");
  await select(page, "Café Horizonte");
  await page.goto("/clientes");
  await page.getByRole("button", { name: "Novo cliente", exact: true }).click();
  const name = `Cliente de teste ${Date.now()}`;
  let dialog = page.getByRole("dialog");
  await dialog.getByLabel("Nome do cliente").fill(name);
  await dialog.getByLabel("Contato principal").fill("Contato fictício");
  await dialog
    .getByRole("button", { name: "Cadastrar cliente", exact: true })
    .click();
  await expect(dialog).toBeHidden();
  await page.getByRole("link", { name: new RegExp(name) }).click();
  await page.getByRole("button", { name: "Editar", exact: true }).click();
  dialog = page.getByRole("dialog");
  await dialog.getByLabel("Contato principal").fill("Contato atualizado");
  await dialog
    .getByRole("button", { name: "Salvar alterações", exact: true })
    .click();
  await expect(dialog).toBeHidden();
  await page.getByRole("button", { name: "Excluir", exact: true }).click();
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "Excluir cliente", exact: true })
    .click();
  await expect(page).toHaveURL(/\/clientes$/);
  await expect(page.getByRole("link", { name: new RegExp(name) })).toHaveCount(
    0,
  );
});
