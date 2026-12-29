import { type FormEvent, useState } from "react";
import { hasStatus, request } from "../api";
import { type Session, type SignOutReason, useSession } from "../session";

const LOGIN_FAILED = "Não foi possível entrar. Tente de novo.";

const signOutTexts: Partial<Record<SignOutReason, string>> = {
  expired: "Sua sessão terminou. Entre de novo.",
  removed: "Sua conta não tem mais acesso.",
};

export function LoginPage() {
  const { session, reload } = useSession();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState(() => signOutText(session));
  const [sending, setSending] = useState(false);

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError(null);
    setSending(true);
    setError(await signIn());
    setSending(false);
  }

  async function signIn(): Promise<string | null> {
    try {
      await request("POST", "/auth/login", { email: email.trim(), password });
    } catch (failure) {
      return loginErrorText(failure);
    }
    const next = await reload();
    // O login passou, mas o navegador não guardou o cookie.
    return next.status === "signed-out" ? (signOutText(next) ?? LOGIN_FAILED) : null;
  }

  return (
    <>
      <h1>Entrar no painel</h1>
      <form className="form" onSubmit={(event) => void submit(event)}>
        <label className="field">
          Email
          <input type="email" required value={email} autoComplete="username" onChange={(event) => setEmail(event.target.value)} />
        </label>
        <label className="field">
          Senha
          <input
            type="password"
            required
            value={password}
            autoComplete="current-password"
            onChange={(event) => setPassword(event.target.value)}
          />
        </label>
        {error && (
          <p className="alert" role="alert">
            {error}
          </p>
        )}
        <button className="btn btn--primary" type="submit" disabled={sending}>
          Entrar
        </button>
      </form>
    </>
  );
}

function signOutText(session: Session): string | null {
  if (session.status !== "signed-out" || !session.reason) return null;
  return signOutTexts[session.reason] ?? null;
}

function loginErrorText(error: unknown): string {
  if (hasStatus(error, 401)) return "Email ou senha incorretos.";
  if (hasStatus(error, 429)) return "Muitas tentativas. Aguarde um minuto e tente de novo.";
  return LOGIN_FAILED;
}
