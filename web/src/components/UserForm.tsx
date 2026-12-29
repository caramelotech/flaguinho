import { type FormEvent, useState } from "react";
import { mergeProjects } from "../flags";
import type { Role } from "../session";
import { Dialog } from "./Dialog";

export type User = {
  email: string;
  role: Role;
  projects: string[] | null;
  must_change_password: boolean;
};

export type UserInput = {
  email: string;
  password: string;
  role: Role;
  projects: string[];
};

type UserFormProps = {
  /** Usuário lido da API. Sem ele, o formulário cria um usuário. */
  user?: User;
  /** Projects que já têm flag. */
  projects: string[];
  /** Devolve o texto do erro, ou null quando salvou. */
  onSave(input: UserInput): Promise<string | null>;
  onClose(): void;
};

export function UserForm({ user, projects, onSave, onClose }: UserFormProps) {
  const [email, setEmail] = useState(user?.email ?? "");
  const [password, setPassword] = useState("");
  const [role, setRole] = useState<Role>(user?.role ?? "member");
  const [selected, setSelected] = useState<string[]>(user?.projects ?? []);
  const [error, setError] = useState<string | null>(null);
  const [sending, setSending] = useState(false);

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError(null);
    setSending(true);
    const failure = await onSave({
      email: email.trim(),
      password,
      role,
      // Admin acessa todos os projects, então a lista não se aplica.
      projects: role === "admin" ? [] : mergeProjects(selected),
    });
    setSending(false);
    setError(failure);
  }

  function toggleProject(project: string, checked: boolean) {
    setSelected((current) => (checked ? [...current, project] : current.filter((item) => item !== project)));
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
            <label className="field">
              Senha temporária
              <input
                type="password"
                required
                value={password}
                autoComplete="new-password"
                onChange={(event) => setPassword(event.target.value)}
              />
            </label>
            <p className="help">A pessoa troca esta senha no primeiro acesso.</p>
          </>
        )}
        <label className="field">
          Papel
          <select value={role} onChange={(event) => setRole(event.target.value as Role)}>
            <option value="member">member</option>
            <option value="admin">admin</option>
          </select>
        </label>
        {role === "admin" ? (
          <p className="help">Admin acessa todos os projects e gerencia os usuários.</p>
        ) : (
          <ProjectChoices projects={mergeProjects(projects, user?.projects)} selected={selected} onToggle={toggleProject} />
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

type ProjectChoicesProps = {
  projects: string[];
  selected: string[];
  onToggle(project: string, checked: boolean): void;
};

function ProjectChoices({ projects, selected, onToggle }: ProjectChoicesProps) {
  return (
    <fieldset className="choices">
      <legend>Projects liberados</legend>
      {projects.length === 0 && <p className="help">Ainda não há projects. Eles surgem quando a primeira flag é criada.</p>}
      {projects.map((project) => (
        <label className="check mono" key={project}>
          <input
            type="checkbox"
            checked={selected.includes(project)}
            onChange={(event) => onToggle(project, event.target.checked)}
          />
          {project}
        </label>
      ))}
    </fieldset>
  );
}
