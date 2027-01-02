import { createContext, type ReactNode, useCallback, useContext, useEffect, useMemo, useState } from "react";
import { hasStatus, isPasswordChangeRequired, request } from "./api";

export type GrantRole = "viewer" | "writer" | "admin";

export type Grant = {
  project: string;
  role: GrantRole;
};

export type Me = {
  email: string;
  owner: boolean;
  grants: Grant[];
  must_change_password: boolean;
};

export type SignOutReason = "logout" | "expired" | "removed";

export type Session =
  | { status: "loading" }
  | { status: "failed" }
  | { status: "signed-out"; reason?: SignOutReason }
  | { status: "signed-in"; me: Me };

type SessionContextValue = {
  session: Session;
  reload(): Promise<Session>;
  logout(): Promise<void>;
  /** Como request, mas encerra a sessão ou exige a troca de senha quando a API pede. */
  call: typeof request;
};

const SessionContext = createContext<SessionContextValue | null>(null);

export function useSession(): SessionContextValue {
  const value = useContext(SessionContext);
  if (!value) throw new Error("useSession outside SessionProvider");
  return value;
}

/** Só para páginas que o App abre com sessão. */
export function useMe(): Me {
  const { session } = useSession();
  if (session.status !== "signed-in") throw new Error("useMe without a session");
  return session.me;
}

export function roleOn(me: Me, project: string): GrantRole | "" {
  if (me.owner) return "admin";
  return me.grants.find((grant) => grant.project === project)?.role ?? "";
}

export function canOpenProject(me: Me): boolean {
  return me.owner || me.grants.some((grant) => grant.role === "writer" || grant.role === "admin");
}

export function managesUsers(me: Me): boolean {
  return me.owner || me.grants.some((grant) => grant.role === "admin");
}

export function accountLabel(me: Me): string {
  if (me.owner) return "owner";
  if (me.grants.length === 0) return "sem project";
  return me.grants.map((grant) => `${grant.project}:${grant.role}`).join(", ");
}

export function SessionProvider({ children }: { children: ReactNode }) {
  const [session, setSession] = useState<Session>({ status: "loading" });

  const reload = useCallback(async () => {
    const next = await loadSession();
    setSession(next);
    return next;
  }, []);

  const logout = useCallback(async () => {
    try {
      await request("POST", "/auth/logout");
    } catch (error) {
      // Com 401 a sessão já terminou. Nos outros erros o cookie continua valendo.
      if (!hasStatus(error, 401)) throw error;
    }
    setSession({ status: "signed-out", reason: "logout" });
  }, []);

  const call = useCallback(async <T,>(method: string, path: string, body?: unknown) => {
    try {
      return await request<T>(method, path, body);
    } catch (error) {
      if (hasStatus(error, 401)) setSession({ status: "signed-out", reason: "expired" });
      if (isPasswordChangeRequired(error)) setSession(requirePasswordChange);
      throw error;
    }
  }, []);

  useEffect(() => {
    void reload();
  }, [reload]);

  const value = useMemo(() => ({ session, reload, logout, call }), [session, reload, logout, call]);
  return <SessionContext value={value}>{children}</SessionContext>;
}

async function loadSession(): Promise<Session> {
  try {
    return { status: "signed-in", me: await request<Me>("GET", "/me") };
  } catch (error) {
    if (hasStatus(error, 401)) return { status: "signed-out" };
    if (hasStatus(error, 404)) return signOutRemovedUser();
    return { status: "failed" };
  }
}

async function signOutRemovedUser(): Promise<Session> {
  // Sem o logout o cookie ficaria, mas a API já nega tudo a quem foi removido.
  await request("POST", "/auth/logout").catch(() => null);
  return { status: "signed-out", reason: "removed" };
}

function requirePasswordChange(session: Session): Session {
  if (session.status !== "signed-in") return session;
  return { ...session, me: { ...session.me, must_change_password: true } };
}
