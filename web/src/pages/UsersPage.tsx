import { useCallback, useEffect, useState } from "react";
import { ADMIN_ONLY, describeError, GENERIC_ERROR, hasStatus } from "../api";
import { ConfirmDialog } from "../components/Dialog";
import { Icon } from "../components/Icon";
import { LoadError } from "../components/LoadError";
import { Loading } from "../components/Loading";
import { PageHead } from "../components/PageHead";
import { type User, UserForm, type UserInput } from "../components/UserForm";
import { useMe, useSession } from "../session";

const EMAIL_EXISTS = "Já existe um usuário com este email.";
const LAST_ADMIN = "O último administrador não pode ser removido nem virar member.";
const USER_GONE = "Este usuário não existe mais. A lista foi atualizada.";

export function UsersPage() {
  const { role } = useMe();
  if (role === "admin") return <UserList />;
  return (
    <>
      <PageHead title="Usuários" />
      <p className="alert" role="alert">
        {ADMIN_ONLY}
      </p>
    </>
  );
}

type OpenDialog = { kind: "create" } | { kind: "edit" | "delete"; user: User };

function UserList() {
  const { call, reload } = useSession();
  const me = useMe();
  const [users, setUsers] = useState<User[] | null>(null);
  const [projects, setProjects] = useState<string[]>([]);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [notice, setNotice] = useState<string | null>(null);
  const [dialog, setDialog] = useState<OpenDialog | null>(null);
  const [busy, setBusy] = useState(false);

  /** Busca a lista. Em caso de falha mostra o erro na página e devolve false. */
  const refresh = useCallback(async () => {
    setLoadError(null);
    try {
      const [loaded, withFlags] = await Promise.all([
        call<User[] | null>("GET", "/users"),
        call<string[] | null>("GET", "/featureflag/projects"),
      ]);
      setUsers((loaded ?? []).toSorted((a, b) => a.email.localeCompare(b.email)));
      setProjects(withFlags ?? []);
      return true;
    } catch (failure) {
      setLoadError(describeError(failure));
      return false;
    }
  }, [call]);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  const closeDialog = () => setDialog(null);

  function openDialog(next: OpenDialog) {
    setNotice(null);
    setDialog(next);
  }

  /** Quem altera a própria conta pode perder o acesso a esta página. */
  async function refreshAfterWrite(email: string) {
    if (email === me.email) {
      const next = await reload();
      if (next.status !== "signed-in" || next.me.role !== "admin" || next.me.must_change_password) return;
    }
    await refresh();
  }

  async function create(input: UserInput): Promise<string | null> {
    try {
      await call("POST", "/users", input);
    } catch (failure) {
      return hasStatus(failure, 409) ? EMAIL_EXISTS : describeError(failure);
    }
    closeDialog();
    await refresh();
    return null;
  }

  async function edit({ role, projects }: UserInput, email: string): Promise<string | null> {
    try {
      await call("PATCH", userPath(email), { role, projects });
    } catch (failure) {
      return explainFailure(failure);
    }
    closeDialog();
    await refreshAfterWrite(email);
    return null;
  }

  async function writeFromList(email: string, write: () => Promise<unknown>) {
    setNotice(null);
    setBusy(true);
    try {
      await write();
      await refreshAfterWrite(email);
    } catch (failure) {
      setNotice(await explainFailure(failure));
    }
    setBusy(false);
  }

  async function explainFailure(failure: unknown): Promise<string> {
    if (hasStatus(failure, 409)) return LAST_ADMIN;
    if (!hasStatus(failure, 404)) return describeError(failure);
    return (await refresh()) ? USER_GONE : GENERIC_ERROR;
  }

  function requirePasswordChange({ email }: User) {
    void writeFromList(email, () => call("POST", `${userPath(email)}/require-password-change`));
  }

  async function confirmRemoval({ email }: User) {
    await writeFromList(email, () => call("DELETE", userPath(email)));
    closeDialog();
  }

  return (
    <>
      <PageHead title="Usuários" text="Admin acessa tudo. Member acessa só os projects liberados.">
        {users && (
          <button className="btn btn--primary" type="button" onClick={() => openDialog({ kind: "create" })}>
            <Icon name="plus" />
            Novo usuário
          </button>
        )}
      </PageHead>
      {loadError && <LoadError text={loadError} onRetry={refresh} />}
      {!users && !loadError && <Loading text="Carregando os usuários." shape="rows" />}
      {notice && (
        <p className="alert alert--sticky" role="alert">
          {notice}
        </p>
      )}
      {users && (
        <div className="panel panel--table">
          <UserTable
            users={users}
            busy={busy}
            onEdit={(user) => openDialog({ kind: "edit", user })}
            onRequirePasswordChange={requirePasswordChange}
            onDelete={(user) => openDialog({ kind: "delete", user })}
          />
        </div>
      )}
      {dialog?.kind === "create" && <UserForm projects={projects} onSave={create} onClose={closeDialog} />}
      {dialog?.kind === "edit" && (
        <UserForm
          user={dialog.user}
          projects={projects}
          onSave={(input) => edit(input, dialog.user.email)}
          onClose={closeDialog}
        />
      )}
      {dialog?.kind === "delete" && (
        <ConfirmDialog
          title={`Remover ${dialog.user.email}?`}
          text="A pessoa perde o acesso ao painel."
          action="Remover"
          busy={busy}
          onConfirm={() => void confirmRemoval(dialog.user)}
          onClose={closeDialog}
        />
      )}
    </>
  );
}

type UserTableProps = {
  users: User[];
  busy: boolean;
  onEdit(user: User): void;
  onRequirePasswordChange(user: User): void;
  onDelete(user: User): void;
};

function UserTable({ users, busy, onEdit, onRequirePasswordChange, onDelete }: UserTableProps) {
  return (
    <table className="stacked">
      <thead>
        <tr>
          <th scope="col">Email</th>
          <th scope="col">Papel</th>
          <th scope="col">Projects</th>
          <th className="at-end" scope="col">
            Ações
          </th>
        </tr>
      </thead>
      <tbody>
        {users.map((user) => (
          <tr key={user.email}>
            <th scope="row">
              {user.email}
              {user.must_change_password && <span className="pending">Troca de senha pendente</span>}
            </th>
            <td data-label="Papel">{user.role}</td>
            <td data-label="Projects">
              <UserProjects user={user} />
            </td>
            <td className="actions" data-label="Ações">
              <button
                className="btn btn--quiet"
                type="button"
                aria-label={`Editar ${user.email}`}
                disabled={busy}
                onClick={() => onEdit(user)}
              >
                Editar
              </button>
              {!user.must_change_password && (
                <button
                  className="btn btn--quiet"
                  type="button"
                  aria-label={`Exigir troca de senha de ${user.email}`}
                  disabled={busy}
                  onClick={() => onRequirePasswordChange(user)}
                >
                  Exigir troca de senha
                </button>
              )}
              <button
                className="btn btn--quiet btn--danger"
                type="button"
                aria-label={`Remover ${user.email}`}
                disabled={busy}
                onClick={() => onDelete(user)}
              >
                Remover
              </button>
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function UserProjects({ user }: { user: User }) {
  if (user.role === "admin") return "Todos";
  if (!user.projects?.length) return "Nenhum";
  return (
    <ul className="chips mono">
      {user.projects.map((project) => (
        <li key={project}>{project}</li>
      ))}
    </ul>
  );
}

function userPath(email: string): string {
  return `/users/${encodeURIComponent(email)}`;
}
