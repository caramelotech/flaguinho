import { type MouseEvent, type ReactNode, useEffect, useRef, useState } from "react";
import { Link, NavLink, useLocation } from "react-router";
import logo from "../../../site/assets/img/logo-dark.svg";
import { useProjects } from "../projects";
import { useMe } from "../session";
import { Icon } from "./Icon";
import { LogoutButton } from "./LogoutButton";
import { Signature } from "./Signature";
import { ThemeButton } from "./ThemeButton";

/** Moldura do painel. Em tela estreita, a barra lateral vira um menu aberto pelo topo. */
export function Layout({ children }: { children: ReactNode }) {
  const [menuOpen, setMenuOpen] = useState(false);
  const { key } = useLocation();

  useEffect(() => setMenuOpen(false), [key]);

  return (
    <div className="shell">
      <a className="skip-link" href="#conteudo">
        Pular para o conteúdo
      </a>
      <aside className="rail">
        <Navigation />
      </aside>
      <header className="topbar">
        <div className="on-brand">
          <Logo />
          <button className="icon-btn" type="button" aria-label="Abrir menu" onClick={() => setMenuOpen(true)}>
            <Icon name="menu" />
          </button>
        </div>
      </header>
      {menuOpen && <Menu onClose={() => setMenuOpen(false)} />}
      <main id="conteudo" tabIndex={-1}>
        {children}
      </main>
    </div>
  );
}

function Menu({ onClose }: { onClose(): void }) {
  const ref = useRef<HTMLDialogElement>(null);

  useEffect(() => {
    const dialog = ref.current;
    dialog?.showModal();
    return () => dialog?.close();
  }, []);

  function handleClick(event: MouseEvent) {
    // O conteúdo cobre o diálogo todo, então o clique no próprio diálogo é no fundo.
    if (event.target === ref.current) onClose();
  }

  return (
    <dialog className="menu" ref={ref} aria-label="Menu" onClick={handleClick} onClose={onClose}>
      <Navigation onClose={onClose} />
    </dialog>
  );
}

function Navigation({ onClose }: { onClose?(): void }) {
  const me = useMe();
  return (
    <div className="on-brand navigation">
      <div className="navigation__head">
        <Logo />
        {onClose && (
          <button className="icon-btn" type="button" aria-label="Fechar menu" onClick={onClose}>
            <Icon name="close" />
          </button>
        )}
      </div>
      <nav aria-label="Principal">
        <NavLink className="nav-item" to="/projects" end>
          <Icon name="projects" />
          Projects
        </NavLink>
        <NavLink className="nav-item" to="/contents">
          <Icon name="contents" />
          Conteúdos
        </NavLink>
        {me.role === "admin" && (
          <NavLink className="nav-item" to="/users">
            <Icon name="users" />
            Usuários
          </NavLink>
        )}
      </nav>
      <ProjectLinks />
      <div className="navigation__foot">
        <div className="account">
          <div className="account__who">
            <span className="account__email" title={me.email}>
              {me.email}
            </span>
            <span className="account__role">{me.role}</span>
          </div>
          <ThemeButton />
        </div>
        <LogoutButton />
        <Signature />
      </div>
    </div>
  );
}

function ProjectLinks() {
  const { projects } = useProjects();
  if (!projects || projects.length === 0) return null;
  return (
    <nav className="project-links" aria-label="Ir para o project">
      <h2>Ir para</h2>
      <ul>
        {projects.map((project) => (
          <li key={project}>
            <NavLink className="nav-item mono" to={`/flags/${project}`}>
              {project}
            </NavLink>
          </li>
        ))}
      </ul>
    </nav>
  );
}

function Logo() {
  return (
    <Link className="brand" to="/projects">
      <img src={logo} alt="flaguinho" width="127" height="28" />
    </Link>
  );
}
