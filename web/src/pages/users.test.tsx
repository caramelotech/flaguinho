import { screen, waitFor } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { api, currentPath, loginAs } from "../test/panel";

beforeEach(() => api.reset());

function userPath(email: string) {
  return `/users/${encodeURIComponent(email)}`;
}

describe("usuários", () => {
  it("009-44 Admin lista os usuários", async () => {
    const { user } = await loginAs("admin@example.com");
    await user.click(screen.getByRole("link", { name: "Usuários" }));
    expect(currentPath()).toBe("/dashboard/users");
    const admin = await screen.findByRole("row", { name: /admin@example.com/ });
    expect(admin.textContent).toContain("admin");
    expect(admin.textContent).toContain("Todos");
    const member = screen.getByRole("row", { name: /member@example.com/ });
    expect(member.textContent).toContain("member");
    expect(member.textContent).toContain("checkout");
  });

  it("009-45 Admin cria um member com project liberado", async () => {
    const { user } = await loginAs("admin@example.com", "/dashboard/users");
    await user.click(await screen.findByRole("button", { name: "Novo usuário" }));
    await user.type(screen.getByLabelText("Email"), "bia@example.com");
    await user.type(screen.getByLabelText("Senha temporária"), "temporary");
    await user.click(screen.getByRole("checkbox", { name: "checkout" }));
    await user.click(screen.getByRole("button", { name: "Criar usuário" }));
    const sent = api.callsTo("POST", "/users").at(-1)?.body as { role: string; projects: string[] };
    expect(sent.role).toBe("member");
    expect(sent.projects).toEqual(["checkout"]);
    const row = await screen.findByRole("row", { name: /bia@example.com/ });
    expect(row.textContent).toContain("Troca de senha pendente");
  });

  it("009-46 Email repetido mostra o erro", async () => {
    const { user } = await loginAs("admin@example.com", "/dashboard/users");
    await user.click(await screen.findByRole("button", { name: "Novo usuário" }));
    await user.type(screen.getByLabelText("Email"), "member@example.com");
    await user.type(screen.getByLabelText("Senha temporária"), "temporary");
    await user.click(screen.getByRole("button", { name: "Criar usuário" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Já existe um usuário com este email.");
    expect(api.callsTo("POST", "/users").at(-1)?.status).toBe(409);
  });

  it("009-47 Editar o acesso preserva project sem flag", async () => {
    const member = api.users.find((item) => item.email === "member@example.com")!;
    member.projects = ["checkout", "payments"];
    const { user } = await loginAs("admin@example.com", "/dashboard/users");
    await user.click(await screen.findByRole("button", { name: "Editar member@example.com" }));
    await user.click(screen.getByRole("checkbox", { name: "billing" }));
    await user.click(screen.getByRole("button", { name: "Salvar" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    const sent = api.callsTo("PATCH", userPath("member@example.com")).at(-1)?.body as { projects: string[] };
    expect(sent.projects).toEqual(["billing", "checkout", "payments"]);
  });

  it("009-48 Admin exige a troca de senha de um usuário", async () => {
    const { user } = await loginAs("admin@example.com", "/dashboard/users");
    await user.click(await screen.findByRole("button", { name: "Exigir troca de senha de member@example.com" }));
    expect((await screen.findByRole("row", { name: /member@example.com/ })).textContent).toContain("Troca de senha pendente");
    expect(api.callsTo("POST", `${userPath("member@example.com")}/require-password-change`).at(-1)?.status).toBe(204);
  });

  it("009-49 Admin remove um usuário", async () => {
    const { user } = await loginAs("admin@example.com", "/dashboard/users");
    await user.click(await screen.findByRole("button", { name: "Remover member@example.com" }));
    await user.click(screen.getByRole("button", { name: "Remover" }));
    await waitFor(() => expect(screen.queryByRole("row", { name: /member@example.com/ })).toBeNull());
    expect(api.callsTo("DELETE", userPath("member@example.com")).at(-1)?.status).toBe(204);
  });

  it("A tabela de usuários leva o rótulo de cada coluna", async () => {
    await loginAs("admin@example.com", "/dashboard/users");
    const row = await screen.findByRole("row", { name: /member@example.com/ });
    expect(row.querySelector('[data-label="Papel"]')?.textContent).toBe("member");
    expect(row.querySelector('[data-label="Projects"]')?.textContent).toContain("checkout");
    expect(row.querySelector('[data-label="Ações"]')).toBeTruthy();
  });

  it("009-50 O último administrador não pode ser removido", async () => {
    api.users = api.users.filter((item) => item.role === "admin");
    const { user } = await loginAs("admin@example.com", "/dashboard/users");
    await user.click(await screen.findByRole("button", { name: "Remover admin@example.com" }));
    await user.click(screen.getByRole("button", { name: "Remover" }));
    expect(await screen.findByText("O último administrador não pode ser removido nem virar member.")).toBeTruthy();
    expect(api.callsTo("DELETE", userPath("admin@example.com")).at(-1)?.status).toBe(409);

    await user.click(screen.getByRole("button", { name: "Editar admin@example.com" }));
    await user.selectOptions(screen.getByLabelText("Papel"), "member");
    await user.click(screen.getByRole("button", { name: "Salvar" }));
    expect(await screen.findByRole("alert")).toHaveProperty(
      "textContent",
      "O último administrador não pode ser removido nem virar member.",
    );
    expect(api.callsTo("PATCH", userPath("admin@example.com")).at(-1)?.status).toBe(409);
  });

  it("009-51 Member não acessa os usuários", async () => {
    await loginAs("member@example.com", "/dashboard/users");
    expect(screen.queryByRole("link", { name: "Usuários" })).toBeNull();
    expect(await screen.findByText("Só administradores acessam esta página.")).toBeTruthy();
  });

  it("009-54 Alterar usuário já removido atualiza a lista", async () => {
    const { user } = await loginAs("admin@example.com", "/dashboard/users");
    await user.click(await screen.findByRole("button", { name: "Editar member@example.com" }));
    api.users = api.users.filter((item) => item.email !== "member@example.com");
    await user.click(screen.getByRole("button", { name: "Salvar" }));
    expect(await screen.findByText("Este usuário não existe mais. A lista foi atualizada.")).toBeTruthy();
    expect(screen.queryByRole("row", { name: /member@example.com/ })).toBeNull();
    expect(api.callsTo("PATCH", userPath("member@example.com")).at(-1)?.status).toBe(404);
  });
});

describe("aparência", () => {
  it("009-52 O tema escolhido continua depois de recarregar", async () => {
    document.documentElement.dataset.tema = "claro";
    const { user, unmount } = await loginAs("admin@example.com");
    await user.click(screen.getByRole("button", { name: "Trocar tema" }));
    expect(document.documentElement.dataset.tema).toBe("escuro");
    expect(localStorage.getItem("ct-tema")).toBe("escuro");
    unmount();
    const saved = localStorage.getItem("ct-tema");
    if (saved) document.documentElement.dataset.tema = saved;
    await loginAs("admin@example.com");
    expect(document.documentElement.dataset.tema).toBe("escuro");
  });
});
