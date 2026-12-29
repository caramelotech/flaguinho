import { screen } from "@testing-library/react";
import { beforeEach, describe, expect, it } from "vitest";
import type { HistoryEntry } from "../test/fakeApi";
import { api, currentPath, loginAs } from "../test/panel";

beforeEach(() => api.reset());

function entry(action: string, before: HistoryEntry["before"], after: HistoryEntry["after"]): HistoryEntry {
  return {
    email: "admin@example.com",
    action,
    created_at: "2026-12-29T19:00:00Z",
    before,
    after,
  };
}

describe("histórico da flag", () => {
  it("010-41 A página da flag mostra a aba Histórico", async () => {
    const { user } = await loginAs("admin@example.com", "/dashboard/flags/checkout/checkout_v2");
    expect(await screen.findByRole("link", { name: "Visão geral" })).toBeTruthy();
    expect(screen.getByRole("link", { name: "Métricas" })).toBeTruthy();
    await user.click(screen.getByRole("link", { name: "Histórico" }));
    expect(currentPath()).toBe("/dashboard/flags/checkout/checkout_v2/history");
  });

  it("010-42 A aba mostra quem, quando, a ação e o antes e o depois", async () => {
    api.history.set("checkout/checkout_v2", [
      entry(
        "updated",
        { flag_name: "checkout_v2", active: true, version: 1, strategy: { percent: 10 } },
        { flag_name: "checkout_v2", active: true, version: 2, strategy: { percent: 50 } },
      ),
    ]);
    const { user } = await loginAs("admin@example.com", "/dashboard/flags/checkout/checkout_v2/history");
    expect(await screen.findByText("Alterada")).toBeTruthy();
    expect(screen.getAllByText("admin@example.com").length).toBeGreaterThan(1);
    expect(screen.getByText(/29\/12\/2026/)).toBeTruthy();
    const details = screen.getByText("Alterada").closest("details");
    expect(details?.open).toBe(false);
    await user.click(screen.getByText("Alterada"));
    expect(details?.open).toBe(true);
    expect(screen.getByText(/"percent": 10/)).toBeTruthy();
    expect(screen.getByText(/"percent": 50/)).toBeTruthy();
  });

  it("010-43 A aba de flag sem evento mostra o histórico vazio", async () => {
    api.history.set("checkout/checkout_v2", []);
    await loginAs("admin@example.com", "/dashboard/flags/checkout/checkout_v2/history");
    expect(await screen.findByText("Esta flag ainda não tem alterações registradas.")).toBeTruthy();
  });

  it("010-44 A aba mostra entrada antiga sem o valor antes e depois", async () => {
    api.history.set("checkout/checkout_v2", [entry("updated", null, null)]);
    const { user } = await loginAs("admin@example.com", "/dashboard/flags/checkout/checkout_v2/history");
    expect(await screen.findByText("Alterada")).toBeTruthy();
    expect(screen.getAllByText("admin@example.com").length).toBeGreaterThan(1);
    const details = screen.getByText("Alterada").closest("details");
    expect(details?.open).toBe(false);
    await user.click(screen.getByText("Alterada"));
    expect(details?.open).toBe(true);
    expect(screen.getByText("Esta entrada não tem o valor antes e o valor depois.")).toBeTruthy();
  });

  it("010-45 A aba avança e volta a página do histórico", async () => {
    const entries = Array.from({ length: 51 }, (_, index) =>
      entry("updated", { version: index + 1 }, { version: index + 2 }),
    );
    api.history.set("checkout/checkout_v2", entries);
    const { user } = await loginAs("admin@example.com", "/dashboard/flags/checkout/checkout_v2/history");
    expect(await screen.findByText("Página 1 de 2")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Próxima" }));
    expect(await screen.findByText("Página 2 de 2")).toBeTruthy();
    const next = api.callsTo("GET", "/featureflag/checkout/history/checkout_v2").at(-1);
    expect(next?.search).toContain("page=2");
    expect(next?.search).toContain("limit=50");
    await user.click(screen.getByRole("button", { name: "Anterior" }));
    expect(await screen.findByText("Página 1 de 2")).toBeTruthy();
  });

  it("010-46 Flag apagada não abre a aba Histórico", async () => {
    api.flags.set("checkout", []);
    api.history.set("checkout/checkout_v2", [entry("deleted", { flag_name: "checkout_v2" }, null)]);
    await loginAs("admin@example.com", "/dashboard/flags/checkout/checkout_v2");
    expect(await screen.findByText("Esta flag não existe neste project.")).toBeTruthy();
    expect(screen.queryByRole("link", { name: "Histórico" })).toBeNull();
  });
});
