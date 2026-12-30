import { useCallback, useEffect, useState } from "react";
import { Link } from "react-router";
import { describeError } from "../api";
import { Icon } from "../components/Icon";
import { LoadError } from "../components/LoadError";
import { Loading } from "../components/Loading";
import { PageHead } from "../components/PageHead";
import { Segmented } from "../components/Segmented";
import { State } from "../components/State";
import { type Content, sortContents } from "../contents";
import { useMe, useSession } from "../session";

type StateFilter = "all" | "on" | "off";

export function ContentsPage() {
  const { call } = useSession();
  const { role } = useMe();
  const isAdmin = role === "admin";
  const [contents, setContents] = useState<Content[] | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [search, setSearch] = useState("");
  const [state, setState] = useState<StateFilter>("all");

  const refresh = useCallback(async () => {
    setLoadError(null);
    try {
      setContents(sortContents((await call<Content[] | null>("GET", "/contenthubs")) ?? []));
    } catch (failure) {
      setLoadError(describeError(failure));
    }
  }, [call]);

  useEffect(() => {
    void refresh();
  }, [refresh]);

  return (
    <>
      <PageHead title="Conteúdos" text="O Content Hub entrega JSON por peso ou por sessão. Ainda não é separado por project.">
        {isAdmin && contents && (
          <Link className="btn btn--primary" to="/contents/new">
            <Icon name="plus" />
            Novo conteúdo
          </Link>
        )}
      </PageHead>
      {loadError && <LoadError text={loadError} onRetry={refresh} />}
      {!contents && !loadError && <Loading text="Carregando os conteúdos." shape="rows" />}
      {contents?.length === 0 && (
        <div className="empty">
          <h2>{isAdmin ? "Ainda não há conteúdos." : "Nenhum conteúdo publicado."}</h2>
          <p>
            {isAdmin
              ? "Crie o primeiro em Novo conteúdo. A aplicação passa a recebê-lo no próximo polling do SDK."
              : "Peça a um administrador para publicar um conteúdo."}
          </p>
        </div>
      )}
      {contents && contents.length > 0 && (
        <>
          <Filters contents={contents} search={search} onSearch={setSearch} state={state} onState={setState} />
          <ContentTable contents={filterContents(contents, search, state)} />
        </>
      )}
    </>
  );
}

function filterContents(contents: Content[], search: string, state: StateFilter): Content[] {
  const query = search.trim().toLowerCase();
  return contents.filter(
    (content) =>
      (content.key.toLowerCase().includes(query) || content.description.toLowerCase().includes(query)) &&
      (state === "all" || content.active === (state === "on")),
  );
}

function Filters({
  contents,
  search,
  onSearch,
  state,
  onState,
}: {
  contents: Content[];
  search: string;
  onSearch(search: string): void;
  state: StateFilter;
  onState(state: StateFilter): void;
}) {
  const on = contents.filter((content) => content.active).length;
  return (
    <div className="toolbar">
      <div className="search">
        <Icon name="search" />
        <input
          type="search"
          aria-label="Buscar conteúdo"
          placeholder="Buscar conteúdo"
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
          { value: "all", label: "Todos", count: contents.length },
          { value: "on", label: "Ligados", count: on },
          { value: "off", label: "Desligados", count: contents.length - on },
        ]}
      />
    </div>
  );
}

function ContentTable({ contents }: { contents: Content[] }) {
  if (contents.length === 0) return <p className="empty">Nenhum conteúdo com esse filtro.</p>;
  return (
    <div className="panel panel--table">
      <table className="linked-rows stacked">
        <thead>
          <tr>
            <th scope="col">Chave</th>
            <th scope="col">Estado</th>
            <th scope="col">Descrição</th>
          </tr>
        </thead>
        <tbody>
          {contents.map((content) => (
            <tr key={content.key} data-active={content.active}>
              <th className="mono" scope="row">
                <Link to={`/contents/${encodeURIComponent(content.key)}`}>{content.key}</Link>
              </th>
              <td>
                <State on={content.active} onLabel="Ligado" offLabel="Desligado" />
              </td>
              <td>
                <span className="row-end">
                  {content.description || "Sem descrição"}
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
