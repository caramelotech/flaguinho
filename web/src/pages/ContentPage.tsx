import { useCallback, useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router";
import { describeError, hasStatus } from "../api";
import { ContentForm } from "../components/ContentForm";
import { ConfirmDialog } from "../components/Dialog";
import { LoadError } from "../components/LoadError";
import { Loading } from "../components/Loading";
import { PageHead } from "../components/PageHead";
import {
  CONTENT_GONE,
  type Content,
  type ContentInput,
  contentPath,
  prettyJSON,
  sessionsOf,
  toContentInput,
  weightsOf,
} from "../contents";
import { useMe, useSession } from "../session";

const CRUMBS = [{ to: "/contents", label: "Conteúdos" }];

export function NewContentPage() {
  const { role } = useMe();
  const { call } = useSession();
  const navigate = useNavigate();
  if (role !== "admin") {
    return (
      <>
        <PageHead title="Novo conteúdo" crumbs={CRUMBS} />
        <p className="alert" role="alert">
          Só administradores alteram o Content Hub.
        </p>
      </>
    );
  }

  async function create(input: ContentInput): Promise<string | null> {
    try {
      await call("PATCH", "/contenthub", input);
    } catch (failure) {
      return describeError(failure);
    }
    navigate(`/contents/${encodeURIComponent(input.key)}`, { replace: true });
    return null;
  }

  return (
    <>
      <PageHead title="Novo conteúdo" crumbs={CRUMBS} text="A chave não muda depois. Os pesos precisam somar 100." />
      <ContentForm onSave={create} onClose={() => navigate("/contents")} />
    </>
  );
}

export function ContentPage() {
  const { key = "" } = useParams();
  return <ContentDetails key={key} name={key} />;
}

function ContentDetails({ name }: { name: string }) {
  const { call } = useSession();
  const { role } = useMe();
  const isAdmin = role === "admin";
  const navigate = useNavigate();
  const [content, setContent] = useState<Content | null>();
  const [loadError, setLoadError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [editing, setEditing] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [busy, setBusy] = useState(false);

  const refresh = useCallback(async () => {
    setLoadError(null);
    try {
      setContent(await call<Content>("GET", contentPath(name)));
    } catch (failure) {
      if (hasStatus(failure, 404)) {
        setContent(null);
        return null;
      }
      setLoadError(describeError(failure));
      return undefined;
    }
  }, [call, name]);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  async function save(input: ContentInput): Promise<string | null> {
    try {
      await call("PATCH", "/contenthub", input);
    } catch (failure) {
      return describeError(failure);
    }
    setEditing(false);
    await refresh();
    return null;
  }

  async function toggle(current: Content) {
    await write(async () => {
      await call("PATCH", "/contenthub", toContentInput(current, { active: !current.active }));
      await refresh();
    });
  }

  async function remove() {
    let removed = false;
    await write(async () => {
      await call("DELETE", contentPath(name));
      removed = true;
    });
    setDeleting(false);
    if (removed) navigate("/contents", { replace: true });
  }

  async function write(action: () => Promise<void>) {
    setNotice(null);
    setBusy(true);
    try {
      await action();
    } catch (failure) {
      if (hasStatus(failure, 404)) {
        setContent(null);
        setNotice(CONTENT_GONE);
      } else {
        setNotice(describeError(failure));
      }
    }
    setBusy(false);
  }

  return (
    <>
      <PageHead title={name} mono crumbs={CRUMBS}>
        {content && isAdmin && (
          <>
            <button
              className="switch"
              type="button"
              role="switch"
              aria-checked={content.active}
              aria-label={`${content.key}, ${content.active ? "ligado" : "desligado"}`}
              disabled={busy}
              onClick={() => void toggle(content)}
            >
              <span className="switch__track" aria-hidden="true" />
              {content.active ? "Ligado" : "Desligado"}
            </button>
            <button className="btn btn--ghost" type="button" disabled={busy} onClick={() => setEditing(true)}>
              Editar
            </button>
            <button className="btn btn--quiet btn--danger" type="button" disabled={busy} onClick={() => setDeleting(true)}>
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
      {content === undefined && !loadError && <Loading text="Carregando o conteúdo." shape="panel" />}
      {content === null && (
        <div className="empty">
          <p>Este conteúdo não existe.</p>
          <Link className="btn btn--ghost" to="/contents">
            Voltar para os conteúdos
          </Link>
        </div>
      )}
      {content && !editing && <ContentOverview content={content} />}
      {content && editing && <ContentForm content={content} onSave={save} onClose={() => setEditing(false)} />}
      {deleting && content && (
        <ConfirmDialog
          title={`Apagar ${content.key}?`}
          text="As aplicações deixam de receber este conteúdo no próximo polling."
          action="Apagar"
          busy={busy}
          onConfirm={() => void remove()}
          onClose={() => setDeleting(false)}
        />
      )}
    </>
  );
}

function ContentOverview({ content }: { content: Content }) {
  const sessions = sessionsOf(content);
  const weights = weightsOf(content);
  return (
    <div className="overview">
      <section className="panel">
        <h2>Valor</h2>
        {content.description && <p className="help">{content.description}</p>}
        <pre className="mono json">{prettyJSON(content.value)}</pre>
      </section>
      <section className="panel">
        <h2>Sessões</h2>
        {sessions.length === 0 && <p>Nenhuma sessão. Vale o valor e os pesos.</p>}
        {sessions.map((session) => (
          <div key={session.session_id}>
            <h3 className="mono">{session.session_id}</h3>
            <pre className="mono json">{prettyJSON(session.response)}</pre>
          </div>
        ))}
      </section>
      <section className="panel">
        <h2>Pesos</h2>
        {weights.length === 0 && <p>Nenhum peso gravado.</p>}
        {weights.map((item, index) => (
          <div key={`${item.weight}-${index}`}>
            <h3>{item.weight}%</h3>
            <pre className="mono json">{prettyJSON(item.response)}</pre>
          </div>
        ))}
      </section>
    </div>
  );
}
