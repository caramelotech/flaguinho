import { createContext, type ReactNode, useCallback, useContext, useMemo, useRef, useState } from "react";
import { type Flag, flagsPath, sortFlags } from "./flags";
import { useSession } from "./session";

type FlagListsContextValue = {
  /** Lista já carregada deste project, ou null se ainda não foi buscada. */
  peek(project: string): Flag[] | null;
  /** Usa o cache quando ele existe. Senão, busca `/all`. */
  load(project: string): Promise<Flag[]>;
  /** Busca `/all` de novo e atualiza o cache. */
  refresh(project: string): Promise<Flag[]>;
};

const FlagListsContext = createContext<FlagListsContextValue | null>(null);

export function useFlagLists(): FlagListsContextValue {
  const value = useContext(FlagListsContext);
  if (!value) throw new Error("useFlagLists outside FlagListsProvider");
  return value;
}

/**
 * A home, a lista e a página da flag leem a mesma lista do project.
 * `GET /{key}` continua sendo a avaliação, então o valor gravado sai de `/all`.
 */
export function FlagListsProvider({ children }: { children: ReactNode }) {
  const { call } = useSession();
  const cache = useRef(new Map<string, Flag[]>());
  const inflight = useRef(new Map<string, Promise<Flag[]>>());
  const generation = useRef(new Map<string, number>());
  const [, bump] = useState(0);

  const fetchList = useCallback(
    async (project: string, force: boolean) => {
      if (!force) {
        const cached = cache.current.get(project);
        if (cached) return cached;
        const pending = inflight.current.get(project);
        if (pending) return pending;
      }
      const ticket = (generation.current.get(project) ?? 0) + 1;
      generation.current.set(project, ticket);
      const pending = call<Flag[] | null>("GET", `${flagsPath(project)}/all`)
        .then((loaded) => {
          const flags = sortFlags(loaded ?? []);
          if (generation.current.get(project) !== ticket) return cache.current.get(project) ?? flags;
          cache.current.set(project, flags);
          bump((count) => count + 1);
          return flags;
        })
        .finally(() => {
          if (inflight.current.get(project) === pending) inflight.current.delete(project);
        });
      inflight.current.set(project, pending);
      return pending;
    },
    [call],
  );

  const peek = useCallback((project: string) => cache.current.get(project) ?? null, []);
  const load = useCallback((project: string) => fetchList(project, false), [fetchList]);
  const refresh = useCallback((project: string) => fetchList(project, true), [fetchList]);

  const value = useMemo(() => ({ peek, load, refresh }), [peek, load, refresh]);
  return <FlagListsContext value={value}>{children}</FlagListsContext>;
}
