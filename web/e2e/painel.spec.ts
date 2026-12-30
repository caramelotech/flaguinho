import { expect, test, type Page } from "@playwright/test";

const email = "admin@example.com";
const temporaryPassword = "admin";
const password = "Str0ng!pass";

test.describe("painel", () => {
  test("012-01 login, edição e desligamento de uma flag", async ({ page }) => {
    await login(page);
    await createFlag(page, "e2e", "banner_e2e");
    await editPercent(page, "40");
    await turnOff(page);
  });
});

async function login(page: Page) {
  await page.goto("/dashboard/login");
  await page.getByLabel("Email").fill(email);
  await page.getByLabel("Senha").fill(temporaryPassword);
  await page.getByRole("button", { name: "Entrar" }).click();
  await expect(page.getByRole("heading", { name: "Troque sua senha" })).toBeVisible();
  await page.getByLabel("Senha atual").fill(temporaryPassword);
  await page.getByLabel("Senha nova", { exact: true }).fill(password);
  await page.getByLabel("Confirme a senha nova").fill(password);
  await page.getByRole("button", { name: "Trocar senha" }).click();
  await expect(page.getByRole("heading", { name: "Projects" })).toBeVisible();
}

async function createFlag(page: Page, project: string, flag: string) {
  await page.getByRole("link", { name: "Novo project" }).click();
  await page.getByLabel("Nome do project").fill(project);
  await page.getByLabel("Nome da flag").fill(flag);
  await page.getByRole("switch", { name: "Ligada" }).click();
  await page.getByRole("button", { name: "Criar project" }).click();
  await expect(page.getByRole("row", { name: new RegExp(flag) })).toBeVisible();
  await page.getByRole("link", { name: flag }).click();
  await expect(page.getByRole("heading", { name: flag })).toBeVisible();
}

async function editPercent(page: Page, percent: string) {
  await page.getByRole("button", { name: "Editar" }).click();
  await page.getByLabel("Percentual do rollout").fill(percent);
  await page.getByRole("button", { name: "Salvar" }).click();
  await expect(page.getByText(`${percent}%`, { exact: true })).toBeVisible();
}

async function turnOff(page: Page) {
  const toggle = page.getByRole("switch", { name: /banner_e2e/ });
  await expect(toggle).toHaveAttribute("aria-checked", "true");
  await toggle.click();
  await expect(page.getByRole("switch", { name: /banner_e2e, desligada/ })).toBeVisible();
}
