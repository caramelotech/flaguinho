import { screen, within } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { flag } from "../test/fakeApi";
import { api, currentPath, loginAs, open } from "../test/panel";

function projectCard(name: string) {
  return screen.getByRole("heading", { name }).closest("li")!;
}

beforeEach(() => api.reset());

describe("projects e flags", () => {
  it("009-25 Escolher um project lista as flags dele", async () => {
    const { user } = await loginAs("admin@example.com");
    await screen.findByRole("heading", { name: "checkout" });
    await user.click(within(projectCard("checkout")).getByRole("link", { name: "checkout" }));
    expect(currentPath()).toBe("/dashboard/flags/checkout");
    const row = await screen.findByRole("row", { name: /checkout_v2/ });
    expect(row.textContent).toContain("Ligada");
    expect(row.textContent).toContain("10%");
    expect(screen.queryByText("invoice")).toBeNull();
  });

  it("009-26 O painel abre na tela de projects", async () => {
    api.flags.set("checkout", [
      flag("a", true, 0, []),
      flag("b", true, 0, []),
      flag("c", true, 0, []),
      flag("d", false, 0, []),
    ]);
    api.signIn("admin@example.com");
    open("/dashboard/");
    expect(await screen.findByText("3 de 4 flags ligadas")).toBeTruthy();
    expect(currentPath()).toBe("/dashboard/projects");
  });

  it("009-27 A busca filtra as flags pelo nome", async () => {
    api.flags.set("checkout", [flag("checkout_v2", true, 10, []), flag("banner_home", false, 0, [])]);
    const { user } = await loginAs("admin@example.com", "/dashboard/flags/checkout");
    await screen.findByRole("row", { name: /banner_home/ });
    const before = api.calls.length;
    await user.type(screen.getByLabelText("Buscar flag"), "CHECK");
    expect(screen.getByRole("row", { name: /checkout_v2/ })).toBeTruthy();
    expect(screen.queryByRole("row", { name: /banner_home/ })).toBeNull();
    expect(api.calls.length).toBe(before);
  });

  it("009-28 Project novo passa a existir na primeira flag", async () => {
    const { user } = await loginAs("admin@example.com", "/dashboard/projects/new");
    await user.type(await screen.findByLabelText("Nome do project"), "payments");
    await user.type(screen.getByLabelText("Nome da flag"), "pix");
    await user.click(screen.getByRole("switch", { name: "Ligada" }));
    await user.click(screen.getByRole("button", { name: "Criar project" }));
    expect(await screen.findByRole("row", { name: /pix/ })).toBeTruthy();
    const sent = api.callsTo("PATCH", "/featureflag/payments").at(-1)?.body as { id?: string; version?: number; active: boolean };
    expect(sent.id).toBeUndefined();
    expect(sent.version).toBeUndefined();
    expect(sent.active).toBe(true);
    expect(currentPath()).toBe("/dashboard/flags/payments");
    expect(screen.getByRole("navigation", { name: "Ir para o project" }).textContent).toContain("payments");
    expect(screen.getByRole("row", { name: /pix/ }).textContent).toContain("Ligada");
  });

  it("009-29 Nome de project inválido é recusado", async () => {
    const { user } = await loginAs("admin@example.com", "/dashboard/projects/new");
    await user.type(await screen.findByLabelText("Nome do project"), "Meu Project");
    await user.type(screen.getByLabelText("Nome da flag"), "pix");
    const before = api.calls.length;
    await user.click(screen.getByRole("button", { name: "Criar project" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Use letras minúsculas, números e hífen, até 64 caracteres.");
    expect(api.calls.length).toBe(before);
  });

  it("009-30 Member vê o project liberado que ainda não tem flag", async () => {
    api.flags.set("checkout", []);
    await loginAs("member@example.com");
    expect(await screen.findByText("Sem flags ainda")).toBeTruthy();
    expect(projectCard("checkout").textContent).toContain("Sem flags ainda");
  });

  it("009-31 Project sem acesso mostra o aviso", async () => {
    await loginAs("member@example.com", "/dashboard/flags/billing");
    expect(await screen.findByText("Você não tem acesso a este project.")).toBeTruthy();
    expect(api.callsTo("GET", "/featureflag/billing/all").at(-1)?.status).toBe(403);
  });

  it("009-32 Criar flag com percentual e sessões", async () => {
    const { user } = await loginAs("admin@example.com", "/dashboard/flags/checkout");
    await user.click(await screen.findByRole("button", { name: "Nova flag" }));
    await user.type(screen.getByLabelText("Nome"), "checkout_v3");
    await user.click(screen.getByRole("switch", { name: "Ligada" }));
    await user.type(screen.getByLabelText("Percentual do rollout"), "25");
    await user.type(screen.getByLabelText("Sessões, separadas por vírgula"), "ana, bia, , ana");
    await user.click(screen.getByRole("button", { name: "Criar flag" }));
    const row = await screen.findByRole("row", { name: /checkout_v3/ });
    expect(row.textContent).toContain("Ligada");
    expect(row.textContent).toContain("25% e 2 sessões");
    const sent = api.callsTo("PATCH", "/featureflag/checkout").at(-1)?.body as {
      active: boolean;
      strategy: { percent: number; session_id: string[] };
    };
    expect(sent.active).toBe(true);
    expect(sent.strategy.percent).toBe(25);
    expect(sent.strategy.session_id).toEqual(["ana", "bia"]);
  });

  it.each(["-1", "101"])("009-33 Percentual fora do intervalo não é enviado: %s", async (percent) => {
    const { user } = await loginAs("admin@example.com", "/dashboard/flags/checkout");
    await user.click(await screen.findByRole("button", { name: "Nova flag" }));
    await user.type(screen.getByLabelText("Nome"), "checkout_v3");
    await user.type(screen.getByLabelText("Percentual do rollout"), percent);
    const before = api.callsTo("PATCH", "/featureflag/checkout").length;
    await user.click(screen.getByRole("button", { name: "Criar flag" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Informe um percentual entre 0 e 100.");
    expect(api.callsTo("PATCH", "/featureflag/checkout")).toHaveLength(before);
  });

  it("009-39 Criar flag com nome repetido não altera a existente", async () => {
    const { user } = await loginAs("admin@example.com", "/dashboard/flags/checkout");
    await user.click(await screen.findByRole("button", { name: "Nova flag" }));
    await user.type(screen.getByLabelText("Nome"), "checkout_v2");
    await user.click(screen.getByRole("button", { name: "Criar flag" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Já existe uma flag com esse nome neste project.");
    expect(api.callsTo("PATCH", "/featureflag/checkout").at(-1)?.status).toBe(409);
    const saved = api.flags.get("checkout")!.find((item) => item.flag_name === "checkout_v2")!;
    expect(saved.active).toBe(true);
    expect(saved.version).toBe(1);
  });

  it("009-40 Nome de flag inválido não é enviado", async () => {
    const { user } = await loginAs("admin@example.com", "/dashboard/flags/checkout");
    await user.click(await screen.findByRole("button", { name: "Nova flag" }));
    await user.type(screen.getByLabelText("Nome"), "novo checkout");
    const before = api.callsTo("PATCH", "/featureflag/checkout").length;
    await user.click(screen.getByRole("button", { name: "Criar flag" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Use letras, números, hífen e sublinhado.");
    expect(api.callsTo("PATCH", "/featureflag/checkout")).toHaveLength(before);
  });

  it("009-57 Clicar na linha da lista abre a página da flag", async () => {
    const { user } = await loginAs("admin@example.com", "/dashboard/flags/checkout");
    const list = await screen.findByRole("table");
    expect(within(list).queryByRole("switch")).toBeNull();
    expect(within(list).queryByRole("button", { name: "Editar" })).toBeNull();
    await user.click(screen.getByRole("link", { name: "checkout_v2" }));
    expect(currentPath()).toBe("/dashboard/flags/checkout/checkout_v2");
    expect(await screen.findByRole("switch", { name: /checkout_v2/ })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Editar" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Apagar" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Visão geral" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Métricas" })).toBeTruthy();
  });

  it("009-66 Project que já existe não é criado de novo", async () => {
    const { user } = await loginAs("admin@example.com", "/dashboard/projects/new");
    await screen.findByLabelText("Nome do project");
    await screen.findByRole("link", { name: "checkout" });
    await user.type(screen.getByLabelText("Nome do project"), "checkout");
    await user.type(screen.getByLabelText("Nome da flag"), "pix");
    const before = api.calls.length;
    await user.click(screen.getByRole("button", { name: "Criar project" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Já existe um project com esse nome.");
    expect(api.calls.length).toBe(before);
  });

  it("009-67 Member não cria project", async () => {
    await loginAs("member@example.com", "/dashboard/projects/new");
    expect(await screen.findByText("Só administradores acessam esta página.")).toBeTruthy();
    expect(screen.queryByRole("link", { name: "Novo project" })).toBeNull();
  });

  it("009-68 Falha nas flags de um project não derruba os demais", async () => {
    api.fail("GET", "/featureflag/billing/all", 500, "erro");
    await loginAs("admin@example.com");
    expect(await screen.findByText("Não foi possível carregar as flags.")).toBeTruthy();
    expect(await screen.findByText("1 de 1 flag ligada")).toBeTruthy();
  });

  it("009-69 Painel sem projects orienta o primeiro passo", async () => {
    api.flags = new Map();
    await loginAs("admin@example.com");
    expect(await screen.findByText("Crie o primeiro project")).toBeTruthy();
    expect(screen.getByRole("link", { name: "Novo project" })).toBeTruthy();
  });

  it("009-70 O filtro separa as flags ligadas e desligadas", async () => {
    api.flags.set("checkout", [flag("checkout_v2", true, 10, []), flag("banner_home", false, 0, [])]);
    const { user } = await loginAs("admin@example.com", "/dashboard/flags/checkout");
    await screen.findByRole("row", { name: /checkout_v2/ });
    const before = api.calls.length;
    await user.click(screen.getByText("Desligadas"));
    expect(screen.getByRole("row", { name: /banner_home/ })).toBeTruthy();
    expect(screen.queryByRole("row", { name: /checkout_v2/ })).toBeNull();
    expect(api.calls.length).toBe(before);
  });

  it("009-55 Endereço desconhecido mostra página não encontrada", async () => {
    await loginAs("admin@example.com", "/dashboard/nada-aqui");
    expect(await screen.findByRole("heading", { name: "Página não encontrada" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Ir para os projects" }).getAttribute("href")).toBe("/dashboard/projects");
  });

  it("A lista e a página da flag reaproveitam o GET /all da home", async () => {
    const { user } = await loginAs("admin@example.com");
    await screen.findByText("1 de 1 flag ligada");
    const afterHome = api.callsTo("GET", "/featureflag/checkout/all").length;
    expect(afterHome).toBeGreaterThan(0);
    await user.click(within(projectCard("checkout")).getByRole("link", { name: "checkout" }));
    await screen.findByRole("row", { name: /checkout_v2/ });
    expect(api.callsTo("GET", "/featureflag/checkout/all")).toHaveLength(afterHome);
    await user.click(screen.getByRole("link", { name: "checkout_v2" }));
    await screen.findByRole("switch", { name: /checkout_v2, ligada/ });
    expect(api.callsTo("GET", "/featureflag/checkout/all")).toHaveLength(afterHome);
    await user.click(within(screen.getByRole("navigation", { name: "Principal" })).getByRole("link", { name: "Projects" }));
    await screen.findByText("1 de 1 flag ligada");
    expect(api.callsTo("GET", "/featureflag/checkout/all")).toHaveLength(afterHome);
  });
});
