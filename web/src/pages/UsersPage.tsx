import { useCallback, useEffect, useState } from "react";
import { ADMIN_ONLY, describeError, GENERIC_ERROR, hasStatus } from "../api";
import { ConfirmDialog } from "../components/Dialog";
import { Icon } from "../components/Icon";
import { LoadError } from "../components/LoadError";
import { Loading } from "../components/Loading";
import { PageHead } from "../components/PageHead";
import { type User, UserForm, type UserInput } from "../components/UserForm";
import { managesUsers, useMe, useSession } from "../session";

const EMAIL_EXISTS = "Já existe um usuário com este email.";
const LAST_OWNER = "O último owner não pode ser removido nem perder o papel de owner.";
const USER_GONE = "Este usuário não existe mais. A lista foi atualizada.";

export function UsersPage() {
  const me = useMe();
  if (managesUsers(me)) return <UserList />;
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

  async function refreshAfterWrite(email: string) {
    if (email === me.email) {
      const next = await reload();
      if (next.status !== "signed-in" || !managesUsers(next.me) || next.me.must_change_password) return;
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

  async function edit({ owner, grants }: UserInput, email: string): Promise<string | null> {
    try {
      await call("PATCH", userPath(email), { owner, grants });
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
    if (hasStatus(failure, 409)) return LAST_OWNER;
    if (!hasStatus(failure, 404)) return describeError(failure);
    return (await refresh()) ? USER_GONE : GENERIC_ERROR;
  }

  function requirePasswordChange({ email }: User) {
    void writeFromList(email, () => call("POST", `${userPath(email)}/require-password-change`));
  }

  function confirmRemoval({ email }: User) {
    closeDialog();
    void writeFromList(email, () => call("DELETE", userPath(email)));
  }

  return (
    <>
      <PageHead title="Usuários" text="Owner acessa tudo. Os demais papéis valem em cada project.">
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
            owner={me.owner}
            onEdit={(user) => openDialog({ kind: "edit", user })}
            onRequirePasswordChange={requirePasswordChange}
            onDelete={(user) => openDialog({ kind: "delete", user })}
          />
        </div>
      )}
      {dialog?.kind === "create" && <UserForm projects={projects} caller={me} onSave={create} onClose={closeDialog} />}
      {dialog?.kind === "edit" && (
        <UserForm user={dialog.user} projects={projects} caller={me} onSave={(input) => edit(input, dialog.user.email)} onClose={closeDialog} />
      )}
      {dialog?.kind === "delete" && (
        <ConfirmDialog
          title={`Remover ${dialog.user.email}?`}
          text="A pessoa perde o acesso ao painel."
          action="Remover"
          onConfirm={() => confirmRemoval(dialog.user)}
          onClose={closeDialog}
        />
      )}
    </>
  );
}

type UserTableProps = {
  users: User[];
  busy: boolean;
  owner: boolean;
  onEdit(user: User): void;
  onRequirePasswordChange(user: User): void;
  onDelete(user: User): void;
};

function UserTable({ users, busy, owner, onEdit, onRequirePasswordChange, onDelete }: UserTableProps) {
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
            <td>{user.owner ? "owner" : "grant"}</td>
            <td>
              <UserProjects user={user} />
            </td>
            <td className="actions">
              <button className="btn btn--quiet" type="button" aria-label={`Editar ${user.email}`} disabled={busy} onClick={() => onEdit(user)}>
                Editar
              </button>
              {owner && !user.must_change_password && (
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
              {owner && (
                <button
                  className="btn btn--quiet btn--danger"
                  type="button"
                  aria-label={`Remover ${user.email}`}
                  disabled={busy}
                  onClick={() => onDelete(user)}
                >
                  Remover
                </button>
              )}
            </td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function UserProjects({ user }: { user: User }) {
  if (user.owner) return "Todos";
  if (!user.grants?.length) return "Nenhum";
  return (
    <ul className="chips mono">
      {user.grants.map((grant) => (
        <li key={grant.project}>
          {grant.project} {grant.role}
        </li>
      ))}
    </ul>
  );
}

function userPath(email: string): string {
  return `/users/${encodeURIComponent(email)}`;
}
