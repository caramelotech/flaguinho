import { useCallback, useEffect, useState } from "react";
import { Link, useParams } from "react-router";
import { describeError, hasStatus } from "../api";
import { FlagForm } from "../components/FlagForm";
import { Icon } from "../components/Icon";
import { LoadError } from "../components/LoadError";
import { Loading } from "../components/Loading";
import { PageHead } from "../components/PageHead";
import { Segmented } from "../components/Segmented";
import { State } from "../components/State";
import {
  describeDistribution,
  FLAG_EXISTS,
  type Flag,
  type FlagInput,
  flagsPath,
  INVALID_PROJECT,
  isValidProject,
} from "../flags";
import { useFlagLists } from "../flagLists";
import { useProjects } from "../projects";
import { useSession } from "../session";

const CRUMBS = [{ to: "/projects", label: "Projects" }];

export function FlagsPage() {
  const { project = "" } = useParams();
  if (!isValidProject(project)) {
    return (
      <>
        <PageHead title={project} mono crumbs={CRUMBS} />
        <p className="alert" role="alert">
          {INVALID_PROJECT}
        </p>
      </>
    );
  }
  // A key descarta a busca e o filtro ao trocar de project.
  return <ProjectFlags key={project} project={project} />;
}

type StateFilter = "all" | "on" | "off";

function ProjectFlags({ project }: { project: string }) {
  const { call } = useSession();
  const { reload: reloadProjects } = useProjects();
  const { peek, load, refresh: refreshFlags } = useFlagLists();
  const [flags, setFlags] = useState<Flag[] | null>(() => peek(project));
  const [loadError, setLoadError] = useState<string | null>(null);
  const [creating, setCreating] = useState(false);
  const [search, setSearch] = useState("");
  const [state, setState] = useState<StateFilter>("all");

  const show = useCallback(async (read: () => Promise<Flag[]>) => {
    setLoadError(null);
    try {
      setFlags(await read());
    } catch (failure) {
      setLoadError(describeError(failure));
    }
  }, []);

  const refresh = useCallback(() => show(() => refreshFlags(project)), [project, refreshFlags, show]);

  useEffect(() => {
    const cached = peek(project);
    if (cached) {
      setFlags(cached);
      return;
    }
    void show(() => load(project));
  }, [load, peek, project, show]);

  async function create(input: FlagInput): Promise<string | null> {
    try {
      await call("PATCH", flagsPath(project), input);
    } catch (failure) {
      if (!hasStatus(failure, 409)) return describeError(failure);
      await refresh();
      return FLAG_EXISTS;
    }
    setCreating(false);
    await Promise.all([refresh(), reloadProjects()]);
    return null;
  }

  return (
    <>
      <PageHead title={project} mono crumbs={CRUMBS}>
        {flags && (
          <button className="btn btn--primary" type="button" onClick={() => setCreating(true)}>
            <Icon name="plus" />
            Nova flag
          </button>
        )}
      </PageHead>
      {loadError && <LoadError text={loadError} onRetry={refresh} />}
      {!flags && !loadError && <Loading text="Carregando as flags." shape="rows" />}
      {flags?.length === 0 && (
        <div className="empty">
          <h2>Este project ainda não tem flags.</h2>
          <p>Crie a primeira em Nova flag. A aplicação passa a recebê-la no próximo polling do SDK.</p>
        </div>
      )}
      {flags && flags.length > 0 && (
        <>
          <Filters flags={flags} search={search} onSearch={setSearch} state={state} onState={setState} />
          <FlagTable project={project} flags={filterFlags(flags, search, state)} />
        </>
      )}
      {creating && <FlagForm onSave={create} onClose={() => setCreating(false)} />}
    </>
  );
}

function filterFlags(flags: Flag[], search: string, state: StateFilter): Flag[] {
  const query = search.trim().toLowerCase();
  return flags.filter(
    (flag) => flag.flag_name.toLowerCase().includes(query) && (state === "all" || flag.active === (state === "on")),
  );
}

type FiltersProps = {
  flags: Flag[];
  search: string;
  onSearch(search: string): void;
  state: StateFilter;
  onState(state: StateFilter): void;
};

function Filters({ flags, search, onSearch, state, onState }: FiltersProps) {
  const on = flags.filter((flag) => flag.active).length;
  return (
    <div className="toolbar">
      <div className="search">
        <Icon name="search" />
        <input
          type="search"
          aria-label="Buscar flag"
          placeholder="Buscar flag"
          value={search}
          autoComplete="off"
          onChange={(event) => onSearch(event.target.value)}
        />
      </div>
      <Segmented
        legend="Estado"
        value={state}
        onChange={onState}
        options={[
          { value: "all", label: "Todas", count: flags.length },
          { value: "on", label: "Ligadas", count: on },
          { value: "off", label: "Desligadas", count: flags.length - on },
        ]}
      />
    </div>
  );
}

function FlagTable({ project, flags }: { project: string; flags: Flag[] }) {
  if (flags.length === 0) return <p className="empty">Nenhuma flag com esse filtro.</p>;
  return (
    <div className="panel panel--table">
      <table className="linked-rows stacked">
        <thead>
          <tr>
            <th scope="col">Flag</th>
            <th scope="col">Estado</th>
            <th scope="col">Distribuição</th>
          </tr>
        </thead>
        <tbody>
          {flags.map((flag) => (
            <tr key={flag.id} data-active={flag.active}>
              <th className="mono" scope="row">
                {/* O link cobre a linha toda, por CSS. */}
                <Link to={`/flags/${project}/${encodeURIComponent(flag.flag_name)}`}>{flag.flag_name}</Link>
              </th>
              <td>
                <State on={flag.active} />
              </td>
              <td>
                <span className="row-end">
                  {describeDistribution(flag.strategy)}
                  <Icon name="next" />
                </span>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
}
