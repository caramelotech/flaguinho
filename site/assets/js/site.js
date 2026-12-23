(() => {
  const nav = document.querySelector(".nav");
  const toggle = document.querySelector(".nav__toggle");
  const links = document.querySelector(".nav__links");

  const onScroll = () => {
    if (!nav) return;
    nav.classList.toggle("is-scrolled", window.scrollY > 8);
  };

  window.addEventListener("scroll", onScroll, { passive: true });
  onScroll();

  if (toggle && links) {
    const setMenu = (open) => {
      links.classList.toggle("is-open", open);
      toggle.setAttribute("aria-expanded", String(open));
    };

    links.id = "menu-principal";
    toggle.setAttribute("aria-controls", links.id);
    toggle.addEventListener("click", () => setMenu(!links.classList.contains("is-open")));
    links.querySelectorAll("a").forEach((a) => a.addEventListener("click", () => setMenu(false)));
    nav.addEventListener("keydown", (event) => {
      if (event.key !== "Escape" || !links.classList.contains("is-open")) return;
      setMenu(false);
      toggle.focus();
    });
  }

  const root = document.documentElement;
  const systemDark = window.matchMedia("(prefers-color-scheme: dark)");
  const icon = (theme, shape) =>
    `<svg class="${theme}" width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${shape}</svg>`;
  const themeButton = document.createElement("button");
  themeButton.type = "button";
  themeButton.className = "nav__tema";
  themeButton.title = "Trocar tema";
  themeButton.setAttribute("aria-label", "Trocar tema");
  themeButton.innerHTML =
    icon("so-claro", '<path d="M12 3a6 6 0 0 0 9 9 9 9 0 1 1-9-9Z" />') +
    icon(
      "so-escuro",
      '<circle cx="12" cy="12" r="4" /><path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M6.34 17.66l-1.41 1.41M19.07 4.93l-1.41 1.41" />',
    );
  themeButton.addEventListener("click", () => {
    const dark = root.dataset.tema ? root.dataset.tema === "escuro" : systemDark.matches;
    root.dataset.tema = dark ? "claro" : "escuro";
    try {
      localStorage.setItem("ct-tema", root.dataset.tema);
    } catch {}
  });
  document.querySelector(".nav__inner").append(themeButton);

  // Em telas estreitas o índice das docs rola na horizontal: mostra a aba atual
  const tab = document.querySelector('.docs-side a[aria-current="page"]');
  if (tab) {
    const list = tab.closest("ul");
    list.scrollLeft = tab.offsetLeft - list.offsetLeft;
  }

  const demo = document.querySelector(".demo");
  if (demo) {
    const flag = "checkout_v2";
    const toggle = demo.querySelector(".switch");
    const range = demo.querySelector(".demo__range");
    const grid = demo.querySelector(".demo__grid");

    // Mesmo cálculo de StickyPercent em sdk/stg/strategy.go: FNV-1a 32 bits de "flag:sessão", módulo 100
    const bucket = (session) => {
      let h = 0x811c9dc5;
      for (const ch of `${flag}:${session}`) h = Math.imul(h ^ ch.charCodeAt(0), 0x01000193);
      return (h >>> 0) % 100;
    };
    const cells = Array.from({ length: 100 }, (_, i) => {
      const el = grid.appendChild(document.createElement("i"));
      return { el, bucket: bucket(`cliente-${i + 1}`) };
    });

    const render = () => {
      const on = toggle.getAttribute("aria-checked") === "true";
      const percent = Number(range.value);
      let count = 0;
      cells.forEach(({ el, bucket }) => {
        const active = on && bucket < percent;
        el.classList.toggle("is-on", active);
        if (active) count += 1;
      });
      range.disabled = !on;
      demo.querySelector("output").textContent = `${percent}%`;
      demo.querySelector(".switch__state").textContent = on ? "Ligada" : "Desligada";
      demo.querySelector(".demo__status").textContent = on
        ? `${count} de 100 sessões veem a feature`
        : "Desligada para todo mundo. This is fine.";
      demo.querySelector(".demo__request").textContent =
        `PATCH /featureflag/checkout\n{ "flag_name": "${flag}",\n  "active": ${on},\n  "strategy": { "percent": ${percent} } }`;
    };

    toggle.addEventListener("click", () => {
      toggle.setAttribute("aria-checked", String(toggle.getAttribute("aria-checked") !== "true"));
      render();
    });
    range.addEventListener("input", render);
    render();
    demo.hidden = false;
  }

  document.querySelectorAll(".code").forEach((code) => {
    const pre = code.querySelector("pre");
    const bar = code.querySelector(".code__bar");
    if (pre.scrollWidth > pre.clientWidth) pre.tabIndex = 0;
    if (bar.textContent.trim().startsWith("Response")) return;

    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "code__copy";
    btn.textContent = "Copiar";
    btn.addEventListener("click", async () => {
      try {
        await navigator.clipboard.writeText(pre.textContent.trim());
        btn.textContent = "Copiado";
      } catch {
        btn.textContent = "Não foi possível copiar";
      }
      setTimeout(() => {
        btn.textContent = "Copiar";
      }, 2000);
    });
    bar.append(btn);
  });
})();
