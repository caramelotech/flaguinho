import { describe, expect, it, vi } from "vitest";

describe("endereço sob /v1", () => {
  it("009-53 A tela aberta sob /v1 vai para o endereço certo", async () => {
    const replace = vi.fn();
    vi.stubGlobal("location", { pathname: "/v1/dashboard/", replace });
    document.body.innerHTML = '<div id="root"></div>';
    vi.resetModules();
    await import("./main");
    expect(replace).toHaveBeenCalledWith("/dashboard/");
    vi.unstubAllGlobals();
  });
});
