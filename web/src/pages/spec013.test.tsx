import { screen } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import { api, loginAs } from "../test/panel";

beforeEach(() => api.reset());

function addUser(email: string, role: string, projects: string[]) {
  api.users.push({
    email,
    password: "Str0ng!pass",
    role: role as "admin" | "member",
    projects,
    must_change_password: false,
  });
}

describe("permissões da spec 013", () => {
  it("013-38 Painel de viewer não mostra escrita de flag", async () => {
    addUser("iris@example.com", "viewer", ["checkout"]);
    await loginAs("iris@example.com", "/dashboard/flags/checkout");
    expect(await screen.findByText("checkout_v2")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Nova flag" })).toBeNull();
    await loginAs("iris@example.com", "/dashboard/flags/checkout/checkout_v2");
    expect(await screen.findByText("checkout_v2")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Editar" })).toBeNull();
    expect(screen.queryByRole("switch", { name: "checkout_v2" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Apagar" })).toBeNull();
  });

  it("013-39 Painel de writer mostra criar e ativar, sem estratégia e sem apagar", async () => {
    addUser("bia@example.com", "writer", ["checkout"]);
    await loginAs("bia@example.com", "/dashboard/flags/checkout");
    expect(await screen.findByRole("button", { name: "Nova flag" })).toBeTruthy();
    await loginAs("bia@example.com", "/dashboard/flags/checkout/checkout_v2");
    expect(await screen.findByRole("switch", { name: "checkout_v2" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Editar" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Apagar" })).toBeNull();
  });

  it("013-40 Painel de admin do project mostra usuários daquele project", async () => {
    addUser("eva@example.com", "admin", ["checkout"]);
    addUser("bia@example.com", "writer", ["checkout"]);
    addUser("hugo@example.com", "writer", ["billing"]);
    await loginAs("eva@example.com", "/dashboard/users");
    expect(await screen.findByText("bia@example.com")).toBeTruthy();
    expect(screen.queryByText("hugo@example.com")).toBeNull();
  });
});
