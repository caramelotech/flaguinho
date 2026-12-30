import { screen, within } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";
import { api, currentPath, loginAs } from "../test/panel";

beforeEach(() => {
  api.reset();
  vi.useRealTimers();
});

function buckets(reads: { at: string; on: number; off: number }[]) {
  return reads.map(({ at, on, off }) => ({ at, true: on, false: off, total: on + off }));
}

describe("métricas", () => {
  it("009-60 A aba Métricas mostra as leituras das últimas 24 horas", async () => {
    api.metrics.set(
      "checkout/checkout_v2",
      buckets([
        { at: "2026-12-28T10:00:00Z", on: 10, off: 20 },
        { at: "2026-12-28T11:00:00Z", on: 0, off: 0 },
        { at: "2026-12-28T12:00:00Z", on: 20, off: 50 },
      ]),
    );
    const { user } = await loginAs("admin@example.com", "/dashboard/flags/checkout/checkout_v2");
    await user.click(await screen.findByRole("link", { name: "Métricas" }));
    expect(currentPath()).toBe("/dashboard/flags/checkout/checkout_v2/metrics");
    const totals = await totalsList();
    expect(within(totals).getByText("30%")).toBeTruthy();
    expect(within(totals).getByText("100")).toBeTruthy();
    expect(within(totals).getByText("30")).toBeTruthy();
    expect(within(totals).getByText("70")).toBeTruthy();
    const rows = screen.getAllByRole("row").slice(1);
    expect(rows).toHaveLength(2);
    expect(rows[0].textContent).toContain("20");
    expect(rows[1].textContent).toContain("10");
  });

  it.each([
    ["Última hora", "5m", 12],
    ["Últimas 48 horas", "1h", 48],
  ])("009-61 Trocar o período consulta a janela certa: %s", async (period, step, intervals) => {
    api.metrics.set("checkout/checkout_v2", buckets([{ at: "2026-12-28T12:00:00Z", on: 1, off: 1 }]));
    const { user } = await loginAs("admin@example.com", "/dashboard/flags/checkout/checkout_v2/metrics");
    await screen.findByText("Leituras por intervalo");
    await user.click(screen.getByText(period));
    await screen.findByText("Leituras por intervalo");
    const call = api.callsTo("GET", "/featureflag/checkout/metrics/checkout_v2").at(-1)!;
    const query = new URLSearchParams(call.search);
    expect(query.get("step")).toBe(step);
    const from = new Date(query.get("from")!).getTime();
    const to = new Date(query.get("to")!).getTime();
    const size = step === "5m" ? 5 * 60_000 : 60 * 60_000;
    expect(Math.round((to - from) / size) + 1).toBeGreaterThanOrEqual(intervals);
    expect(to - from).toBeLessThanOrEqual(48 * 60 * 60_000);
  });

  it("009-62 Flag sem leitura mostra o período vazio", async () => {
    api.metrics.set("checkout/checkout_v2", buckets([{ at: "2026-12-28T12:00:00Z", on: 0, off: 0 }]));
    await loginAs("admin@example.com", "/dashboard/flags/checkout/checkout_v2/metrics");
    expect(await screen.findByText("Nenhuma leitura neste período.")).toBeTruthy();
  });

  it("009-63 Métricas desligadas no servidor mostram como ligar", async () => {
    api.fail("GET", "/featureflag/checkout/metrics/checkout_v2", 404, "metrics_disabled");
    await loginAs("admin@example.com", "/dashboard/flags/checkout/checkout_v2/metrics");
    expect(await screen.findByText(/METRICS_STORE=mongodb/)).toBeTruthy();
    expect(screen.getByRole("switch", { name: /checkout_v2/ })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Editar" })).toBeTruthy();
  });

  it("009-64 Banco de métricas fora do ar permite tentar de novo", async () => {
    api.fail("GET", "/featureflag/checkout/metrics/checkout_v2", 503, "metrics store unavailable");
    api.metrics.set("checkout/checkout_v2", buckets([{ at: "2026-12-28T12:00:00Z", on: 3, off: 7 }]));
    const { user } = await loginAs("admin@example.com", "/dashboard/flags/checkout/checkout_v2/metrics");
    expect(await screen.findByText("O banco de métricas não respondeu. Tente de novo.")).toBeTruthy();
    await user.click(screen.getByRole("button", { name: "Atualizar" }));
    const totals = await totalsList();
    expect(within(totals).getByText("10")).toBeTruthy();
  });
});

async function totalsList() {
  await screen.findByText("Leituras por intervalo");
  const totals = document.querySelector("dl.totals");
  if (!(totals instanceof HTMLElement)) throw new Error("os totais das métricas não apareceram");
  return totals;
}
