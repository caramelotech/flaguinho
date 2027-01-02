import { createContext, type ReactNode, useCallback, useContext, useEffect, useMemo, useState } from "react";

import { describeError } from "./api";
import { mergeProjects } from "./flags";
import { useMe, useSession } from "./session";

type ProjectsContextValue = {
  /** null enquanto carrega. */
  projects: string[] | null;
  error: string | null;
  reload(): Promise<void>;
};

const ProjectsContext = createContext<ProjectsContextValue | null>(null);

export function useProjects(): ProjectsContextValue {
  const value = useContext(ProjectsContext);
  if (!value) throw new Error("useProjects outside ProjectsProvider");
  return value;
}

/** A barra lateral e as páginas usam a mesma lista, então ela é buscada uma vez só. */
export function ProjectsProvider({ children }: { children: ReactNode }) {
  const { call } = useSession();
  const me = useMe();
  const granted = useMemo(() => (me.owner ? null : me.grants.map((grant) => grant.project)), [me]);
  const [projects, setProjects] = useState<string[] | null>(null);
  const [error, setError] = useState<string | null>(null);

  const reload = useCallback(async () => {
    setError(null);
    try {
      const withFlags = await call<string[] | null>("GET", "/featureflag/projects");
      // Quem tem grant também vê o project liberado que ainda não tem flag.
      setProjects(mergeProjects(withFlags, granted));
    } catch (failure) {
      setError(describeError(failure));
    }
  }, [call, granted]);

  useEffect(() => {
    void reload();
  }, [reload]);

  const value = useMemo(() => ({ projects, error, reload }), [projects, error, reload]);
  return <ProjectsContext value={value}>{children}</ProjectsContext>;
}
