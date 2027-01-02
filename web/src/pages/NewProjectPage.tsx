import { type FormEvent, useId, useState } from "react";
import { Link, useNavigate } from "react-router";
import { ADMIN_ONLY, describeError, hasStatus } from "../api";
import { PageHead } from "../components/PageHead";
import { flagsPath, INVALID_FLAG_NAME, INVALID_PROJECT, isValidFlagName, isValidProject } from "../flags";
import { useProjects } from "../projects";
import { canOpenProject, useMe, useSession } from "../session";

const PROJECT_EXISTS = "Já existe um project com esse nome.";

export function NewProjectPage() {
  const me = useMe();
  return (
    <>
      <PageHead
        title="Novo project"
        crumbs={[{ to: "/projects", label: "Projects" }]}
        text="O project passa a existir com a primeira flag, então crie os dois aqui."
      />
      {canOpenProject(me) ? (
        <NewProjectForm />
      ) : (
        <p className="alert" role="alert">
          {ADMIN_ONLY}
        </p>
      )}
    </>
  );
}

function NewProjectForm() {
  const { call } = useSession();
  const { projects, reload } = useProjects();
  const navigate = useNavigate();
  const [project, setProject] = useState("");
  const [flag, setFlag] = useState("");
  const [active, setActive] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [sending, setSending] = useState(false);
  const projectHelp = useId();
  const flagHelp = useId();

  async function submit(event: FormEvent) {
    event.preventDefault();
    const projectName = project.trim();
    const flagName = flag.trim();
    const invalid = validate(projectName, flagName, projects ?? []);
    setError(invalid);
    if (invalid) return;

    setSending(true);
    try {
      const strategy = { percent: 0, session_id: [] };
      await call("PATCH", flagsPath(projectName), { flag_name: flagName, active, strategy });
    } catch (failure) {
      // A lista pode estar velha: se a flag já existe, o project também existe.
      setError(hasStatus(failure, 409) ? PROJECT_EXISTS : describeError(failure));
      setSending(false);
      return;
    }
    await reload();
    navigate(`/flags/${projectName}`);
  }

  return (
    <form className="panel form form--page" noValidate onSubmit={(event) => void submit(event)}>
      <label className="field">
        Nome do project
        <input
          className="mono"
          autoFocus
          value={project}
          autoComplete="off"
          aria-describedby={projectHelp}
          onChange={(event) => setProject(event.target.value)}
        />
      </label>
      <p className="help" id={projectHelp}>
        Letras minúsculas, números e hífen. É o nome que a aplicação informa ao SDK.
      </p>
      <h2>Primeira flag</h2>
      <label className="field">
        Nome da flag
        <input
          className="mono"
          value={flag}
          autoComplete="off"
          aria-describedby={flagHelp}
          onChange={(event) => setFlag(event.target.value)}
        />
      </label>
      <label className="check">
        <input type="checkbox" role="switch" checked={active} onChange={(event) => setActive(event.target.checked)} />
        Ligada
      </label>
      <p className="help" id={flagHelp}>
        Ligada, ela vale para todos. Depois de criar, você limita por percentual ou por sessões na página da flag.
      </p>
      {error && (
        <p className="alert" role="alert">
          {error}
        </p>
      )}
      <div className="actions actions--end">
        <Link className="btn btn--ghost" to="/projects">
          Cancelar
        </Link>
        <button className="btn btn--primary" type="submit" disabled={sending}>
          Criar project
        </button>
      </div>
    </form>
  );
}

function validate(project: string, flag: string, existing: string[]): string | null {
  if (!isValidProject(project)) return INVALID_PROJECT;
  if (existing.includes(project)) return PROJECT_EXISTS;
  return isValidFlagName(flag) ? null : INVALID_FLAG_NAME;
}
