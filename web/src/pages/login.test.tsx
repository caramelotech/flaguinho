import { screen } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { api, currentPath, loginAs, open } from "../test/panel";

beforeEach(() => api.reset());

async function fillLogin(user: ReturnType<typeof open>["user"], email: string, password: string) {
  await user.type(await screen.findByLabelText("Email"), email);
  await user.type(screen.getByLabelText("Senha"), password);
  await user.click(screen.getByRole("button", { name: "Entrar" }));
}

describe("login e sessão", () => {
  it("009-08 Quem não tem sessão vê o login", async () => {
    open("/dashboard/");
    expect(await screen.findByLabelText("Email")).toBeTruthy();
    expect(screen.getByLabelText("Senha")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Entrar" })).toBeTruthy();
    expect(currentPath()).toBe("/dashboard/login");
  });

  it("o olho mostra e esconde a senha", async () => {
    const { user } = open("/dashboard/login");
    const password = await screen.findByLabelText("Senha");
    await user.type(password, "segredo");
    expect(password).toHaveProperty("type", "password");
    await user.click(screen.getByRole("button", { name: "Mostrar Senha" }));
    expect(screen.getByLabelText("Senha")).toHaveProperty("type", "text");
    expect(screen.getByLabelText("Senha")).toHaveProperty("value", "segredo");
    await user.click(screen.getByRole("button", { name: "Ocultar Senha" }));
    expect(screen.getByLabelText("Senha")).toHaveProperty("type", "password");
  });

  it("009-09 Login correto abre os projects", async () => {
    const { user } = open("/dashboard/login");
    await fillLogin(user, "admin@example.com", "Str0ng!pass");
    expect(await screen.findByText("admin@example.com")).toBeTruthy();
    expect(currentPath()).toBe("/dashboard/projects");
  });

  it("009-10 Senha incorreta mostra o erro e mantém o email", async () => {
    const { user } = open("/dashboard/login");
    await fillLogin(user, "admin@example.com", "errada");
    expect(await screen.findByRole("alert")).toHaveProperty("textContent", "Email ou senha incorretos.");
    expect(screen.getByLabelText("Email")).toHaveProperty("value", "admin@example.com");
  });

  it("009-11 Excesso de tentativas pede para aguardar", async () => {
    api.fail("POST", "/auth/login", 429, "too many login attempts");
    const { user } = open("/dashboard/login");
    await fillLogin(user, "admin@example.com", "Str0ng!pass");
    expect((await screen.findByRole("alert")).textContent).toBe("Muitas tentativas. Aguarde um minuto e tente de novo.");
  });

  it("009-12 Falha do servidor no login tem mensagem própria", async () => {
    api.fail("POST", "/auth/login", 500, "erro");
    const first = open("/dashboard/login");
    await fillLogin(first.user, "admin@example.com", "Str0ng!pass");
    expect((await screen.findByRole("alert")).textContent).toBe("Não foi possível entrar. Tente de novo.");
    expect(screen.queryByText("Email ou senha incorretos.")).toBeNull();
    first.unmount();

    api.reset();
    api.failNetwork("POST", "/auth/login");
    const second = open("/dashboard/login");
    await fillLogin(second.user, "admin@example.com", "Str0ng!pass");
    expect((await screen.findByRole("alert")).textContent).toBe("Não foi possível entrar. Tente de novo.");
    expect(screen.queryByText("Email ou senha incorretos.")).toBeNull();
  });

  it("009-13 O login devolve a pessoa à página pedida", async () => {
    const { user } = open("/dashboard/flags/checkout");
    await screen.findByRole("button", { name: "Entrar" });
    await fillLogin(user, "admin@example.com", "Str0ng!pass");
    expect(await screen.findByRole("heading", { name: "checkout" })).toBeTruthy();
    expect(currentPath()).toBe("/dashboard/flags/checkout");
  });

  it("009-14 Sessão terminada durante o uso volta ao login com aviso", async () => {
    const { user } = await loginAs("admin@example.com", "/dashboard/flags/checkout/checkout_v2");
    api.fail("PATCH", "/featureflag/checkout", 401, "unauthorized");
    await user.click(await screen.findByRole("switch", { name: "checkout_v2" }));
    expect(await screen.findByText("Sua sessão terminou. Entre de novo.")).toBeTruthy();
    expect(currentPath()).toBe("/dashboard/login");
  });

  it("009-15 Usuário removido volta ao login", async () => {
    api.session = "ghost@example.com";
    open("/dashboard/");
    expect(await screen.findByText("Sua conta não tem mais acesso.")).toBeTruthy();
    expect(api.callsTo("POST", "/auth/logout")).toHaveLength(1);
    expect(currentPath()).toBe("/dashboard/login");
  });

  it("009-16 Sair encerra a sessão", async () => {
    const { user, unmount } = await loginAs("admin@example.com");
    await user.click(screen.getByRole("button", { name: "Sair" }));
    expect(await screen.findByRole("button", { name: "Entrar" })).toBeTruthy();
    expect(api.callsTo("POST", "/auth/logout")).toHaveLength(1);
    expect(currentPath()).toBe("/dashboard/login");
    unmount();
    open("/dashboard/projects");
    expect(await screen.findByRole("button", { name: "Entrar" })).toBeTruthy();
  });

  it("009-24 Falha ao carregar o painel permite tentar de novo", async () => {
    api.signIn("admin@example.com");
    api.fail("GET", "/me", 500, "erro");
    const { user } = open("/dashboard/projects");
    expect(await screen.findByText("Não foi possível carregar o painel.")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByRole("heading", { name: "Projects" })).toBeTruthy();
  });
});
