import { type FormEvent, useState } from "react";
import { mergeProjects } from "../flags";
import type { Grant, GrantRole, Me } from "../session";
import { Dialog } from "./Dialog";
import { PasswordField } from "./PasswordField";

export type User = {
  email: string;
  owner: boolean;
  grants: Grant[];
  must_change_password: boolean;
};

export type UserInput = {
  email: string;
  password: string;
  owner: boolean;
  grants: Grant[];
};

type UserFormProps = {
  user?: User;
  projects: string[];
  caller: Me;
  onSave(input: UserInput): Promise<string | null>;
  onClose(): void;
};

const ROLES: GrantRole[] = ["viewer", "writer", "admin"];

export function UserForm({ user, projects, caller, onSave, onClose }: UserFormProps) {
  const adminProjects = caller.owner ? null : caller.grants.filter((grant) => grant.role === "admin").map((grant) => grant.project);
  const [email, setEmail] = useState(user?.email ?? "");
  const [password, setPassword] = useState("");
  const [owner, setOwner] = useState(user?.owner ?? false);
  const [grants, setGrants] = useState<Grant[]>(user?.grants ?? []);
  const [error, setError] = useState<string | null>(null);
  const [sending, setSending] = useState(false);
  const choices = mergeProjects(projects, user?.grants.map((grant) => grant.project), adminProjects ?? []);
  const visible = adminProjects ? choices.filter((project) => adminProjects.includes(project)) : choices;
  const roles = caller.owner ? ROLES : (["viewer", "writer"] as GrantRole[]);

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError(null);
    setSending(true);
    const kept = caller.owner || !user ? [] : user.grants.filter((grant) => !adminProjects?.includes(grant.project));
    const failure = await onSave({
      email: email.trim(),
      password,
      owner: caller.owner && owner,
      grants: caller.owner && owner ? [] : [...kept, ...grants.filter((grant) => !adminProjects || adminProjects.includes(grant.project))],
    });
    setSending(false);
    setError(failure);
  }

  function toggleProject(project: string, checked: boolean) {
    setGrants((current) =>
      checked ? [...current.filter((grant) => grant.project !== project), { project, role: "writer" }] : current.filter((grant) => grant.project !== project),
    );
  }

  function setRole(project: string, role: GrantRole) {
    setGrants((current) => current.map((grant) => (grant.project === project ? { ...grant, role } : grant)));
  }

  return (
    <Dialog title={user ? `Editar ${user.email}` : "Novo usuário"} busy={sending} onClose={onClose}>
      <form className="form" onSubmit={(event) => void submit(event)}>
        {!user && (
          <>
            <label className="field">
              Email
              <input type="email" required value={email} autoComplete="off" onChange={(event) => setEmail(event.target.value)} />
            </label>
            <PasswordField
              label="Senha temporária"
              value={password}
              autoComplete="new-password"
              required
              onChange={setPassword}
            />
            <p className="help">A pessoa troca esta senha no primeiro acesso.</p>
          </>
        )}
        {caller.owner && (
          <div className="owner-choice">
            <label className="check">
              <input type="checkbox" checked={owner} onChange={(event) => setOwner(event.target.checked)} />
              Owner
            </label>
            <p className="help">Owner acessa todos os projects e gerencia as contas.</p>
          </div>
        )}
        {!(owner && caller.owner) && (
          <fieldset className="choices">
            <legend>Acesso por project</legend>
            {visible.length === 0 && <p className="help">Ainda não há projects. Eles surgem quando a primeira flag é criada.</p>}
            {visible.map((project) => {
              const grant = grants.find((item) => item.project === project);
              return (
                <div className="grant" key={project}>
                  <label className="check">
                    <input type="checkbox" checked={Boolean(grant)} onChange={(event) => toggleProject(project, event.target.checked)} />
                    <span className="mono">{project}</span>
                  </label>
                  {grant && (
                    <select
                      aria-label={`Papel em ${project}`}
                      value={grant.role}
                      onChange={(event) => setRole(project, event.target.value as GrantRole)}
                    >
                      {roles.map((role) => (
                        <option key={role} value={role}>
                          {role}
                        </option>
                      ))}
                    </select>
                  )}
                </div>
              );
            })}
          </fieldset>
        )}
        {error && (
          <p className="alert" role="alert">
            {error}
          </p>
        )}
        <div className="actions actions--end">
          <button className="btn btn--ghost" type="button" disabled={sending} onClick={onClose}>
            Cancelar
          </button>
          <button className="btn btn--primary" type="submit" disabled={sending}>
            {user ? "Salvar" : "Criar usuário"}
          </button>
        </div>
      </form>
    </Dialog>
  );
}
