import { screen, within } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { flag } from "../test/fakeApi";
import { api, currentPath, loginAs } from "../test/panel";

beforeEach(() => api.reset());

async function openFlag() {
  return loginAs("admin@example.com", "/dashboard/flags/checkout/checkout_v2");
}

describe("página da flag", () => {
  it("009-34 008-23 Editar flag envia o id e a version lidos", async () => {
    const { user } = await openFlag();
    await user.click(await screen.findByRole("button", { name: "Editar" }));
    expect(screen.getByLabelText("Percentual do rollout")).toHaveProperty("value", "10");
    expect(screen.getByLabelText("Sessões, separadas por vírgula")).toHaveProperty("value", "ana");
    await user.clear(screen.getByLabelText("Percentual do rollout"));
    await user.type(screen.getByLabelText("Percentual do rollout"), "50");
    await user.click(screen.getByRole("button", { name: "Salvar" }));
    const sent = api.callsTo("PATCH", "/featureflag/checkout").at(-1)?.body as {
      id: string;
      version: number;
      strategy: { percent: number; session_id: string[] };
    };
    expect(sent.id).toBe("id-checkout_v2");
    expect(sent.version).toBe(1);
    expect(sent.strategy.percent).toBe(50);
    expect(sent.strategy.session_id).toEqual(["ana"]);
    expect(await screen.findByText("50%")).toBeTruthy();
  });

  it("009-35 Desligar na página da flag mantém a estratégia", async () => {
    const { user } = await openFlag();
    await user.click(await screen.findByRole("switch", { name: /checkout_v2/ }));
    const sent = api.callsTo("PATCH", "/featureflag/checkout").at(-1)?.body as {
      id: string;
      version: number;
      active: boolean;
      strategy: { percent: number; session_id: string[] };
    };
    expect(sent).toMatchObject({ id: "id-checkout_v2", version: 1, active: false });
    expect(sent.strategy).toEqual({ percent: 10, session_id: ["ana"] });
    expect(await screen.findByText("Desligada")).toBeTruthy();
  });

  it("009-36 008-24 Conflito na edição mantém o que foi digitado e mostra o valor atual", async () => {
    const { user } = await openFlag();
    await user.click(await screen.findByRole("button", { name: "Editar" }));
    const saved = api.flags.get("checkout")![0];
    saved.active = false;
    saved.strategy.percent = 20;
    saved.version = 2;
    expect(screen.getByRole("switch", { name: "Ligada" })).toHaveProperty("checked", true);
    await user.clear(screen.getByLabelText("Sessões, separadas por vírgula"));
    await user.type(screen.getByLabelText("Sessões, separadas por vírgula"), "ana, bia, caio");
    await user.click(screen.getByRole("button", { name: "Salvar" }));
    expect(api.callsTo("PATCH", "/featureflag/checkout").at(-1)?.status).toBe(409);
    expect(await screen.findByText("Desligada")).toBeTruthy();
    expect(screen.getByRole("switch", { name: "Ligada" })).toHaveProperty("checked", true);
    expect(screen.getByLabelText("Sessões, separadas por vírgula")).toHaveProperty("value", "ana, bia, caio");
    expect(screen.getByRole("alert").textContent).toContain("desligada");
    expect(screen.getByRole("alert").textContent).toContain("20%");
    expect(screen.getByRole("alert").textContent).toContain("versão 2");
    await user.click(screen.getByRole("button", { name: "Salvar" }));
    expect((api.callsTo("PATCH", "/featureflag/checkout").at(-1)?.body as { version: number }).version).toBe(2);
  });

  it("009-37 Conflito ao desligar mostra o valor atual", async () => {
    const { user } = await openFlag();
    await screen.findByRole("switch", { name: /checkout_v2/ });
    const saved = api.flags.get("checkout")![0];
    saved.strategy.percent = 20;
    saved.version = 2;
    await user.click(screen.getByRole("switch", { name: /checkout_v2/ }));
    expect(api.callsTo("PATCH", "/featureflag/checkout").at(-1)?.status).toBe(409);
    expect(await screen.findByText("Outra pessoa alterou esta flag. A tela mostra o valor atual.")).toBeTruthy();
    expect(screen.getByRole("switch", { name: /checkout_v2/ }).getAttribute("aria-checked")).toBe("true");
    expect(screen.getByText("20%")).toBeTruthy();
  });

  it("009-38 008-38 Editar flag apagada por outra pessoa mostra o aviso", async () => {
    const { user } = await openFlag();
    await user.click(await screen.findByRole("button", { name: "Editar" }));
    await user.clear(screen.getByLabelText("Percentual do rollout"));
    await user.type(screen.getByLabelText("Percentual do rollout"), "40");
    api.flags.set("checkout", []);
    await user.click(screen.getByRole("button", { name: "Salvar" }));
    expect(api.callsTo("PATCH", "/featureflag/checkout").at(-1)?.status).toBe(404);
    expect(await screen.findByText("Outra pessoa apagou esta flag.")).toBeTruthy();
    expect(screen.getByText("Esta flag não existe neste project.")).toBeTruthy();
    expect(screen.getByLabelText("Percentual do rollout")).toHaveProperty("value", "40");
  });

  it("009-41 008-31 Apagar flag depois da confirmação", async () => {
    const { user } = await openFlag();
    await user.click(await screen.findByRole("button", { name: "Apagar" }));
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Apagar" }));
    const sent = api.callsTo("DELETE", "/featureflag/checkout/checkout_v2").at(-1)?.body as { id: string; version: number };
    expect(sent).toEqual({ id: "id-checkout_v2", version: 1 });
    expect(await screen.findByRole("heading", { name: "checkout" })).toBeTruthy();
    expect(currentPath()).toBe("/dashboard/flags/checkout");
    expect(screen.queryByText("checkout_v2")).toBeNull();
  });

  it("009-42 Cancelar a confirmação não apaga", async () => {
    const { user } = await openFlag();
    await user.click(await screen.findByRole("button", { name: "Apagar" }));
    await user.click(screen.getByRole("button", { name: "Cancelar" }));
    expect(api.callsTo("DELETE", "/featureflag/checkout/checkout_v2")).toHaveLength(0);
    expect(screen.getByRole("heading", { name: /checkout_v2/ })).toBeTruthy();
  });

  it("009-43 008-32 Conflito ao apagar mantém a flag", async () => {
    const { user } = await openFlag();
    await screen.findByRole("switch", { name: /checkout_v2/ });
    const saved = api.flags.get("checkout")![0];
    saved.active = false;
    saved.version = 2;
    await user.click(screen.getByRole("button", { name: "Apagar" }));
    await user.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Apagar" }));
    expect(api.callsTo("DELETE", "/featureflag/checkout/checkout_v2").at(-1)?.status).toBe(409);
    expect(await screen.findByText("Outra pessoa alterou esta flag. A tela mostra o valor atual.")).toBeTruthy();
    expect(screen.getByText("Desligada")).toBeTruthy();
  });

  it.each([
    [false, 10, [], "Ninguém. A flag está desligada."],
    [true, 0, [], "Todos."],
    [true, 10, [], "Cerca de 10% dos usuários, sempre os mesmos."],
    [true, 10, ["ana"], "Só as sessões da lista. O percentual não é usado."],
  ])("009-58 A visão geral diz quem recebe a feature: %s", async (active, percent, sessions, text) => {
    api.flags.set("checkout", [flag("checkout_v2", active, percent, sessions)]);
    await openFlag();
    expect(await screen.findByText(text)).toBeTruthy();
  });

  it("009-59 Endereço de flag que não existe mostra o aviso", async () => {
    await loginAs("admin@example.com", "/dashboard/flags/checkout/nada");
    expect(await screen.findByText("Esta flag não existe neste project.")).toBeTruthy();
    expect(screen.getByRole("link", { name: "Voltar para as flags" }).getAttribute("href")).toBe("/dashboard/flags/checkout");
  });

  it("009-56 Falha ao salvar mantém o formulário", async () => {
    const { user } = await openFlag();
    await user.click(await screen.findByRole("button", { name: "Editar" }));
    api.fail("PATCH", "/featureflag/checkout", 500, "erro");
    await user.clear(screen.getByLabelText("Percentual do rollout"));
    await user.type(screen.getByLabelText("Percentual do rollout"), "50");
    await user.click(screen.getByRole("button", { name: "Salvar" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Não foi possível concluir. Tente de novo.");
    expect(screen.getByLabelText("Percentual do rollout")).toHaveProperty("value", "50");
  });

  it("O interruptor diz o nome da flag e se ela está ligada", async () => {
    await openFlag();
    expect(await screen.findByRole("switch", { name: "checkout_v2, ligada" })).toBeTruthy();
  });
});
