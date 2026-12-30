import { useCallback, useEffect, useState } from "react";
import { Link, NavLink, Outlet, useNavigate, useOutletContext, useParams } from "react-router";
import { describeError, GENERIC_ERROR, hasStatus } from "../api";
import { ConfirmDialog } from "../components/Dialog";
import { FlagForm } from "../components/FlagForm";
import { FlagMetrics } from "../components/FlagMetrics";
import { LoadError } from "../components/LoadError";
import { Loading } from "../components/Loading";
import { PageHead } from "../components/PageHead";
import {
  describeAudience,
  describeConflict,
  FLAG_CHANGED,
  FLAG_DELETED,
  type Flag,
  type FlagInput,
  flagsPath,
  formatPercent,
  reachOf,
  sessionsOf,
  toWriteStrategy,
} from "../flags";
import { useFlagLists } from "../flagLists";
import { useSession } from "../session";

type FlagContext = { project: string; flag: Flag };

export function FlagPage() {
  const { project = "", flag = "" } = useParams();
  // A key descarta o estado ao trocar de flag pelo endereço.
  return <FlagDetails key={`${project}/${flag}`} project={project} name={flag} />;
}

function FlagDetails({ project, name }: { project: string; name: string }) {
  const { call } = useSession();
  const { peek, load, refresh: refreshFlags } = useFlagLists();
  const navigate = useNavigate();
  // undefined enquanto carrega, null quando a flag não existe.
  const [flag, setFlag] = useState<Flag | null | undefined>(() => peek(project)?.find((item) => item.flag_name === name));
  const [loadError, setLoadError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [editing, setEditing] = useState<Flag | null>(null);
  const [deleting, setDeleting] = useState<Flag | null>(null);
  const [busy, setBusy] = useState(false);
  const listPath = `/flags/${encodeURIComponent(project)}`;

  /**
   * Busca a flag na lista do project, porque GET /{key} devolve o resultado da avaliação, e não o
   * que está gravado. Devolve undefined em caso de falha, com o erro na página.
   */
  const read = useCallback(
    async (flags: Promise<Flag[]>) => {
      setLoadError(null);
      try {
        const current = (await flags).find((item) => item.flag_name === name) ?? null;
        setFlag(current);
        return current;
      } catch (failure) {
        setLoadError(describeError(failure));
        return undefined;
      }
    },
    [name],
  );

  const refresh = useCallback(() => read(refreshFlags(project)), [project, read, refreshFlags]);

  useEffect(() => {
    const cached = peek(project);
    if (cached) {
      setFlag(cached.find((item) => item.flag_name === name) ?? null);
      return;
    }
    void read(load(project));
  }, [load, name, peek, project, read]);

  async function edit(input: FlagInput, read: Flag): Promise<string | null> {
    try {
      await call("PATCH", flagsPath(project), { ...input, id: read.id, version: read.version });
    } catch (failure) {
      return hasStatus(failure, 409, 404) ? moveToCurrentVersion() : describeError(failure);
    }
    setEditing(null);
    await refresh();
    return null;
  }

  /** O formulário fica como está e passa a apontar para o id e a version atuais. */
  async function moveToCurrentVersion(): Promise<string> {
    const current = await refresh();
    if (current === undefined) return GENERIC_ERROR;
    if (current === null) return FLAG_DELETED;
    setEditing(current);
    return describeConflict(current);
  }

  async function toggle({ id, version, flag_name, active, strategy }: Flag) {
    await write(async () => {
      const input = { id, version, flag_name, active: !active, strategy: toWriteStrategy(strategy) };
      await call("PATCH", flagsPath(project), input);
      await refresh();
    });
  }

  async function remove({ id, version }: Flag) {
    let removed = false;
    await write(async () => {
      await call("DELETE", `${flagsPath(project)}/${encodeURIComponent(name)}`, { id, version });
      await refreshFlags(project);
      removed = true;
    });
    setDeleting(null);
    if (removed) navigate(listPath, { replace: true });
  }

  async function write(action: () => Promise<void>) {
    setNotice(null);
    setBusy(true);
    try {
      await action();
    } catch (failure) {
      setNotice(await explainFailure(failure));
    }
    setBusy(false);
  }

  async function explainFailure(failure: unknown): Promise<string> {
    if (!hasStatus(failure, 409, 404)) return describeError(failure);
    const current = await refresh();
    if (current === undefined) return GENERIC_ERROR;
    return current === null ? FLAG_DELETED : FLAG_CHANGED;
  }

  return (
    <>
      <PageHead
        title={name}
        mono
        crumbs={[
          { to: "/projects", label: "Projects" },
          { to: listPath, label: project, mono: true },
        ]}
      >
        {flag && (
          <>
            <button
              className="switch"
              type="button"
              role="switch"
              aria-checked={flag.active}
              aria-label={`${flag.flag_name}, ${flag.active ? "ligada" : "desligada"}`}
              disabled={busy}
              onClick={() => void toggle(flag)}
            >
              <span className="switch__track" aria-hidden="true" />
              {flag.active ? "Ligada" : "Desligada"}
            </button>
            <button
              className="btn btn--ghost"
              type="button"
              disabled={busy}
              onClick={() => {
                setNotice(null);
                setEditing(flag);
              }}
            >
              Editar
            </button>
            <button className="btn btn--quiet btn--danger" type="button" disabled={busy} onClick={() => setDeleting(flag)}>
              Apagar
            </button>
          </>
        )}
      </PageHead>
      {loadError && <LoadError text={loadError} onRetry={refresh} />}
      {notice && (
        <p className="alert alert--sticky" role="alert">
          {notice}
        </p>
      )}
      {flag === undefined && !loadError && <Loading text="Carregando a flag." shape="panel" />}
      {flag === null && (
        <div className="empty">
          <p>Esta flag não existe neste project.</p>
          <Link className="btn btn--ghost" to={listPath}>
            Voltar para as flags
          </Link>
        </div>
      )}
      {flag && (
        <>
          <nav aria-label="Seções da flag">
            <ul className="tabs">
              <li>
                <NavLink to="." end>
                  Visão geral
                </NavLink>
              </li>
              <li>
                <NavLink to="metrics">Métricas</NavLink>
              </li>
            </ul>
          </nav>
          <Outlet context={{ project, flag } satisfies FlagContext} />
        </>
      )}
      {editing && <FlagForm flag={editing} onSave={(input) => edit(input, editing)} onClose={() => setEditing(null)} />}
      {deleting && (
        <ConfirmDialog
          title={`Apagar ${deleting.flag_name}?`}
          text="As aplicações deixam de receber esta flag no próximo polling."
          action="Apagar"
          busy={busy}
          onConfirm={() => void remove(deleting)}
          onClose={() => setDeleting(null)}
        />
      )}
    </>
  );
}

export function FlagOverview() {
  const { flag } = useOutletContext<FlagContext>();
  const { percent } = flag.strategy;
  const sessions = sessionsOf(flag.strategy);
  return (
    <div className="overview">
      <section className="panel audience">
        <h2>Quem recebe</h2>
        <p className="audience__text">{describeAudience(flag)}</p>
        {!flag.active && <p className="help">Ao ligar: {describeAudience({ ...flag, active: true })}</p>}
        <Reach value={reachOf(flag)} />
        {sessions.length > 0 && (
          <>
            <h3>Sessões</h3>
            <ul className="chips mono">
              {sessions.map((session) => (
                <li key={session}>{session}</li>
              ))}
            </ul>
          </>
        )}
      </section>
      <dl className="panel details">
        <Detail label="Percentual do rollout" value={percent > 0 ? formatPercent(percent) : "Não definido"} />
        <Detail label="Sessões" value={sessions.length > 0 ? sessions.length : "Nenhuma"} />
        <Detail label="Criada em" value={formatDate(flag.created_at)} />
        <Detail label="Versão" value={flag.version} />
      </dl>
    </div>
  );
}

function Detail({ label, value }: { label: string; value: string | number }) {
  return (
    <div>
      <dt>{label}</dt>
      <dd>{value}</dd>
    </div>
  );
}

/** Só visual: a frase acima diz o mesmo em texto. */
function Reach({ value }: { value: number | null }) {
  if (value === null) return null;
  return (
    <div className="reach" aria-hidden="true">
      <div className="reach__track">
        <div className="reach__fill" style={{ width: `${value}%` }} />
      </div>
      <div className="reach__scale">
        <span>0%</span>
        <span>50%</span>
        <span>100%</span>
      </div>
    </div>
  );
}

export function FlagMetricsTab() {
  const { project, flag } = useOutletContext<FlagContext>();
  return <FlagMetrics project={project} name={flag.flag_name} />;
}

function formatDate(text: string): string {
  const date = new Date(text);
  // O Go grava o ano 1 quando a data não foi preenchida.
  if (!(date.getFullYear() > 1)) return "Não informado";
  return date.toLocaleString("pt-BR", { dateStyle: "short", timeStyle: "short" });
}
