import { screen, within } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { content } from "../test/fakeApi";
import { api, currentPath, loginAs } from "../test/panel";

beforeEach(() => api.reset());

describe("content hub", () => {
  it("011-01 A lista mostra os conteúdos e filtra pela busca", async () => {
    api.contents.set("footer_note", content("footer_note", false));
    const { user } = await loginAs("admin@example.com", "/dashboard/contents");
    expect(await screen.findByRole("row", { name: /homepage_banner/ })).toBeTruthy();
    expect(screen.getByRole("row", { name: /footer_note/ }).textContent).toContain("Desligado");
    await user.type(screen.getByLabelText("Buscar conteúdo"), "HOME");
    expect(screen.getByRole("row", { name: /homepage_banner/ })).toBeTruthy();
    expect(screen.queryByRole("row", { name: /footer_note/ })).toBeNull();
  });

  it("011-02 Admin cria um conteúdo com pesos que somam 100", async () => {
    const { user } = await loginAs("admin@example.com", "/dashboard/contents/new");
    await user.type(await screen.findByLabelText("Chave"), "promo_card");
    await user.type(screen.getByLabelText("Descrição"), "Card da promoção");
    await user.click(screen.getByRole("button", { name: "Criar conteúdo" }));
    expect(await screen.findByRole("heading", { name: "promo_card" })).toBeTruthy();
    expect(currentPath()).toBe("/dashboard/contents/promo_card");
    const sent = api.callsTo("PATCH", "/contenthub").at(-1)?.body as {
      key: string;
      balancer_strategy: { weight: number }[];
    };
    expect(sent.key).toBe("promo_card");
    expect(sent.balancer_strategy).toEqual([{ weight: 100, response: {} }]);
  });

  it("011-03 Peso que não soma 100 não é enviado", async () => {
    const { user } = await loginAs("admin@example.com", "/dashboard/contents/homepage_banner");
    await user.click(await screen.findByRole("button", { name: "Editar" }));
    const weight = screen.getAllByLabelText("Peso")[0];
    await user.clear(weight);
    await user.type(weight, "10");
    const before = api.callsTo("PATCH", "/contenthub").length;
    await user.click(screen.getByRole("button", { name: "Salvar" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Os pesos precisam somar 100.");
    expect(api.callsTo("PATCH", "/contenthub")).toHaveLength(before);
    expect(screen.getAllByLabelText("Peso")[0]).toHaveProperty("value", "10");
  });

  it("Admin desliga e apaga um conteúdo", async () => {
    const { user } = await loginAs("admin@example.com", "/dashboard/contents/homepage_banner");
    await user.click(await screen.findByRole("switch", { name: /homepage_banner, ligado/ }));
    expect(api.callsTo("PATCH", "/contenthub").at(-1)?.body).toMatchObject({ key: "homepage_banner", active: false });
    expect(await screen.findByRole("switch", { name: /homepage_banner, desligado/ })).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Apagar" }));
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Apagar" }));
    expect(await screen.findByRole("heading", { name: "Conteúdos" })).toBeTruthy();
    expect(currentPath()).toBe("/dashboard/contents");
    expect(screen.queryByText("homepage_banner")).toBeNull();
  });

  it("011-04 Member lê o conteúdo e não vê as ações de escrita", async () => {
    await loginAs("member@example.com", "/dashboard/contents/homepage_banner");
    expect(await screen.findByRole("heading", { name: "homepage_banner" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Editar" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Apagar" })).toBeNull();
    expect(screen.queryByRole("switch")).toBeNull();
  });

  it("011-05 JSON inválido não é enviado e o formulário permanece", async () => {
    const { user } = await loginAs("admin@example.com", "/dashboard/contents/homepage_banner");
    await user.click(await screen.findByRole("button", { name: "Editar" }));
    const value = screen.getByLabelText("Valor");
    await user.clear(value);
    await user.type(value, "{{");
    const before = api.callsTo("PATCH", "/contenthub").length;
    await user.click(screen.getByRole("button", { name: "Salvar" }));
    expect((await screen.findByRole("alert")).textContent).toBe("O JSON não é válido.");
    expect(api.callsTo("PATCH", "/contenthub")).toHaveLength(before);
    expect(screen.getByLabelText("Valor")).toHaveProperty("value", "{");
  });
});
