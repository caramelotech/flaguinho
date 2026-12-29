import { screen } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { api, currentPath, loginAs, open } from "../test/panel";

beforeEach(() => {
  api.reset();
  api.users.push({
    email: "novo@example.com",
    password: "temporary",
    role: "admin",
    projects: [],
    must_change_password: true,
  });
});

async function openPassword() {
  api.signIn("novo@example.com");
  return open("/dashboard/password");
}

describe("troca de senha", () => {
  it("009-17 Primeiro acesso exige a troca de senha", async () => {
    api.signIn("novo@example.com");
    open("/dashboard/projects");
    expect(await screen.findByRole("heading", { name: "Troque sua senha" })).toBeTruthy();
    expect(screen.getByText("8 caracteres ou mais")).toBeTruthy();
    expect(currentPath()).toBe("/dashboard/password");
  });

  it("009-18 Troca de senha aceita libera o painel", async () => {
    const { user } = await openPassword();
    await screen.findByRole("heading", { name: "Troque sua senha" });
    await user.type(screen.getByLabelText("Senha atual"), "temporary");
    await user.type(screen.getByLabelText("Senha nova"), "Str0ng!pass");
    await user.type(screen.getByLabelText("Confirme a senha nova"), "Str0ng!pass");
    await user.click(screen.getByRole("button", { name: "Trocar senha" }));
    expect(await screen.findByRole("heading", { name: "Projects" })).toBeTruthy();
    expect(api.callsTo("PATCH", "/me/password").at(-1)?.status).toBe(204);
    expect(currentPath()).toBe("/dashboard/projects");
  });

  it.each([
    ["Ab1!", "8 caracteres ou mais"],
    ["str0ng!pass", "uma letra maiúscula"],
    ["STR0NG!PASS", "uma letra minúscula"],
    ["Strong!pass", "um número"],
    ["Str0ngpass", "um caractere especial"],
  ])("009-19 Senha fora das regras não é enviada: %s", async (password, rule) => {
    const { user } = await openPassword();
    await screen.findByRole("heading", { name: "Troque sua senha" });
    await user.type(screen.getByLabelText("Senha atual"), "temporary");
    await user.type(screen.getByLabelText("Senha nova"), password);
    await user.type(screen.getByLabelText("Confirme a senha nova"), password);
    await user.click(screen.getByRole("button", { name: "Trocar senha" }));
    expect((await screen.findByRole("alert")).textContent).toContain(rule);
    expect(api.callsTo("PATCH", "/me/password")).toHaveLength(0);
  });

  it("009-20 Confirmação diferente não é enviada", async () => {
    const { user } = await openPassword();
    await screen.findByRole("heading", { name: "Troque sua senha" });
    await user.type(screen.getByLabelText("Senha atual"), "temporary");
    await user.type(screen.getByLabelText("Senha nova"), "Str0ng!pass");
    await user.type(screen.getByLabelText("Confirme a senha nova"), "Str0ng!pasz");
    await user.click(screen.getByRole("button", { name: "Trocar senha" }));
    expect((await screen.findByRole("alert")).textContent).toBe("A confirmação não confere com a senha nova.");
    expect(api.callsTo("PATCH", "/me/password")).toHaveLength(0);
  });

  it("009-21 Senha atual incorreta mostra o erro", async () => {
    const { user } = await openPassword();
    await screen.findByRole("heading", { name: "Troque sua senha" });
    await user.type(screen.getByLabelText("Senha atual"), "errada");
    await user.type(screen.getByLabelText("Senha nova"), "Str0ng!pass");
    await user.type(screen.getByLabelText("Confirme a senha nova"), "Str0ng!pass");
    await user.click(screen.getByRole("button", { name: "Trocar senha" }));
    expect((await screen.findByRole("alert")).textContent).toBe("A senha atual está incorreta.");
    expect(api.callsTo("PATCH", "/me/password").at(-1)?.status).toBe(400);
    expect(currentPath()).toBe("/dashboard/password");
  });

  it("009-22 Senha nova igual à atual mostra o erro", async () => {
    const admin = api.users.find((item) => item.email === "admin@example.com")!;
    admin.must_change_password = true;
    api.signIn("admin@example.com");
    const { user } = open("/dashboard/password");
    await screen.findByRole("heading", { name: "Troque sua senha" });
    await user.type(screen.getByLabelText("Senha atual"), "Str0ng!pass");
    await user.type(screen.getByLabelText("Senha nova"), "Str0ng!pass");
    await user.type(screen.getByLabelText("Confirme a senha nova"), "Str0ng!pass");
    await user.click(screen.getByRole("button", { name: "Trocar senha" }));
    expect((await screen.findByRole("alert")).textContent).toBe("A senha nova precisa ser diferente da atual.");
    expect(api.callsTo("PATCH", "/me/password").at(-1)?.status).toBe(400);
  });

  it("009-23 Troca exigida durante o uso leva à troca de senha", async () => {
    const { user } = await loginAs("member@example.com", "/dashboard/flags/checkout/checkout_v2");
    const member = api.users.find((item) => item.email === "member@example.com")!;
    member.must_change_password = true;
    await user.click(await screen.findByRole("switch", { name: "checkout_v2" }));
    expect(api.callsTo("PATCH", "/featureflag/checkout").at(-1)?.status).toBe(403);
    expect(await screen.findByRole("heading", { name: "Troque sua senha" })).toBeTruthy();
    expect(currentPath()).toBe("/dashboard/password");
  });
});
