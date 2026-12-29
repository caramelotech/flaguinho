import { useCallback, useEffect, useState } from "react";
import { describeError } from "../api";
import { flagsPath } from "../flags";
import { useSession } from "../session";
import { Icon } from "./Icon";
import { LoadError } from "./LoadError";
import { Loading } from "./Loading";

const ACTIONS: Record<string, string> = {
  created: "Criada",
  updated: "Alterada",
  deleted: "Removida",
};

type Snapshot = Record<string, unknown> | null;

type HistoryEntry = {
  email: string;
  action: string;
  created_at: string;
  before: Snapshot;
  after: Snapshot;
};

type HistoryPage = {
  entries: HistoryEntry[];
  page: number;
  limit: number;
  total_pages: number;
};

export function FlagHistory({ project, name }: { project: string; name: string }) {
  const { call } = useSession();
  const [page, setPage] = useState(1);
  const [history, setHistory] = useState<HistoryPage | null>(null);
  const [error, setError] = useState<string | null>(null);

  const load = useCallback(async () => {
    setError(null);
    try {
      const path = `${flagsPath(project)}/history/${encodeURIComponent(name)}?page=${page}&limit=50`;
      setHistory(await call<HistoryPage>("GET", path));
    } catch (failure) {
      setHistory(null);
      setError(describeError(failure));
    }
  }, [call, project, name, page]);

  useEffect(() => {
    void load();
  }, [load]);

  return (
    <section aria-label="Histórico">
      {error && <LoadError text={error} onRetry={load} />}
      {!history && !error && <Loading text="Carregando o histórico." shape="panel" />}
      {history && history.entries.length === 0 && (
        <p className="empty">Esta flag ainda não tem alterações registradas.</p>
      )}
      {history && history.entries.length > 0 && (
        <ol className="history">
          {history.entries.map((entry, index) => (
            <li className="panel history__entry" key={`${entry.created_at}-${index}`}>
              <details>
                <summary className="history__summary">
                  <Icon name="next" className="history__chevron" />
                  <span>
                    <span>{entry.email}</span>
                    {" · "}
                    <time dateTime={entry.created_at}>{formatWhen(entry.created_at)}</time>
                    {" · "}
                    <span>{ACTIONS[entry.action] ?? entry.action}</span>
                  </span>
                </summary>
                {entry.before === null && entry.after === null ? (
                  <p>Esta entrada não tem o valor antes e o valor depois.</p>
                ) : (
                  <div className="history__snapshots">
                    <Snapshot label="Antes" value={entry.before} />
                    <Snapshot label="Depois" value={entry.after} />
                  </div>
                )}
              </details>
            </li>
          ))}
        </ol>
      )}
      {history && history.total_pages > 1 && (
        <div className="toolbar">
          <button className="btn btn--ghost" type="button" disabled={page <= 1} onClick={() => setPage(page - 1)}>
            Anterior
          </button>
          <p>
            Página {history.page} de {history.total_pages}
          </p>
          <button
            className="btn btn--ghost"
            type="button"
            disabled={page >= history.total_pages}
            onClick={() => setPage(page + 1)}
          >
            Próxima
          </button>
        </div>
      )}
    </section>
  );
}

function Snapshot({ label, value }: { label: string; value: Snapshot }) {
  return (
    <div>
      <h3>{label}</h3>
      {value === null ? <p>Sem valor</p> : <pre className="mono">{JSON.stringify(value, null, 2)}</pre>}
    </div>
  );
}

function formatWhen(text: string): string {
  const date = new Date(text);
  if (!(date.getFullYear() > 1)) return "Não informado";
  return date.toLocaleString("pt-BR", { dateStyle: "short", timeStyle: "short" });
}
