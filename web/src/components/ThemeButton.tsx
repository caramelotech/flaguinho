import { Icon } from "./Icon";

export function ThemeButton() {
  return (
    <button className="icon-btn" type="button" title="Trocar tema" aria-label="Trocar tema" onClick={toggleTheme}>
      <Icon name="moon" className="so-claro" />
      <Icon name="sun" className="so-escuro" />
    </button>
  );
}

/** Mesma chave e mesmos valores do site. public/theme.js aplica na próxima carga. */
function toggleTheme() {
  const { dataset } = document.documentElement;
  const isDark = dataset.tema ? dataset.tema === "escuro" : matchMedia("(prefers-color-scheme: dark)").matches;
  dataset.tema = isDark ? "claro" : "escuro";
  try {
    localStorage.setItem("ct-tema", dataset.tema);
  } catch {
    // Sem armazenamento, o tema vale só para esta página.
  }
}
