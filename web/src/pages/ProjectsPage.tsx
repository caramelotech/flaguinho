import { useEffect, useState } from "react";
import { Link } from "react-router";
import { Icon } from "../components/Icon";
import { LoadError } from "../components/LoadError";
import { Loading } from "../components/Loading";
import { PageHead } from "../components/PageHead";
import { useFlagLists } from "../flagLists";
import { describeActive, describeDistribution, type Flag } from "../flags";
import { useProjects } from "../projects";
import { useMe } from "../session";

/** Linhas de flags no cartão. Acima disso, a última linha diz quantas faltam. */
const MAX_ROWS = 4;

export function ProjectsPage() {
  const { role } = useMe();
  const { projects, error, reload } = useProjects();
  const isAdmin = role === "admin";

  return (
    <>
      <PageHead title="Projects" text="Cada project separa as flags de uma aplicação ou de um time.">
        {isAdmin && <NewProjectLink />}
      </PageHead>
      {error && <LoadError text={error} onRetry={reload} />}
      {!projects && !error && <Loading text="Carregando os projects." shape="cards" />}
      {projects?.length === 0 && <NoProjects isAdmin={isAdmin} />}
      {projects && projects.length > 0 && (
        <ul className="projects">
          {projects.map((project) => (
            <ProjectCard key={project} project={project} />
          ))}
        </ul>
      )}
    </>
  );
}

function NewProjectLink() {
  return (
    <Link className="btn btn--primary" to="/projects/new">
      <Icon name="plus" />
      Novo project
    </Link>
  );
}

function NoProjects({ isAdmin }: { isAdmin: boolean }) {
  return (
    <div className="empty">
      <h2>{isAdmin ? "Crie o primeiro project" : "Nenhum project liberado"}</h2>
      <p>
        {isAdmin
          ? "Dê um nome ao project e crie a primeira flag dele na mesma tela."
          : "Peça a um administrador para liberar um project para a sua conta."}
      </p>
    </div>
  );
}

function ProjectCard({ project }: { project: string }) {
  const { peek, load } = useFlagLists();
  const [flags, setFlags] = useState<Flag[] | null>(() => peek(project));
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    let ignore = false;
    const cached = peek(project);
    if (cached) {
      setFlags(cached);
      setFailed(false);
      return;
    }
    load(project).then(
      (loaded) => !ignore && setFlags(loaded),
      () => !ignore && setFailed(true),
    );
    return () => {
      ignore = true;
    };
  }, [load, peek, project]);

  return (
    <li className="project">
      <h2 className="mono">
        {/* O link cobre o cartão todo, por CSS. */}
        <Link to={`/flags/${project}`}>{project}</Link>
        <Icon name="next" />
      </h2>
      {flags && flags.length > 0 && <FlagPreview flags={flags} />}
      <p>
        {failed && "Não foi possível carregar as flags."}
        {!failed && (flags ? describeActive(flags) : "Carregando as flags.")}
      </p>
    </li>
  );
}

function FlagPreview({ flags }: { flags: Flag[] }) {
  const shown = flags.length > MAX_ROWS ? flags.slice(0, MAX_ROWS - 1) : flags;
  return (
    <ul className="preview">
      {shown.map((flag) => (
        <li key={flag.id} data-on={flag.active}>
          <span className="preview__name mono">{flag.flag_name}</span>
          <span>{flag.active ? describeDistribution(flag.strategy) : "Desligada"}</span>
        </li>
      ))}
      {flags.length > shown.length && <li className="preview__more">e mais {flags.length - shown.length}</li>}
    </ul>
  );
}
