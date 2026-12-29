import { type FormEvent, useId, useState } from "react";
import { describeError, hasStatus } from "../api";
import { LogoutButton } from "../components/LogoutButton";
import { brokenPasswordRules, passwordRules } from "../password";
import { useSession } from "../session";

// Textos da API para os dois motivos de 400 que a tela não confere antes.
const refusalTexts: Record<string, string> = {
  "current password is incorrect": "A senha atual está incorreta.",
  "new password must be different from the current password": "A senha nova precisa ser diferente da atual.",
};

export function PasswordPage() {
  const { call, reload } = useSession();
  const [current, setCurrent] = useState("");
  const [password, setPassword] = useState("");
  const [confirmation, setConfirmation] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [sending, setSending] = useState(false);
  const rulesId = useId();

  async function submit(event: FormEvent) {
    event.preventDefault();
    const invalid = validate(password, confirmation);
    setError(invalid);
    if (invalid) return;

    setSending(true);
    try {
      await call("PATCH", "/me/password", { current_password: current, new_password: password });
      await reload();
    } catch (failure) {
      setError(passwordErrorText(failure));
    }
    setSending(false);
  }

  return (
    <>
      <h1>Troque sua senha</h1>
      <p>Para continuar, troque a senha temporária por uma que só você conheça.</p>
      <form className="form" onSubmit={(event) => void submit(event)}>
        <label className="field">
          Senha atual
          <input
            type="password"
            required
            value={current}
            autoComplete="current-password"
            onChange={(event) => setCurrent(event.target.value)}
          />
        </label>
        <label className="field">
          Senha nova
          <input
            type="password"
            value={password}
            autoComplete="new-password"
            aria-describedby={rulesId}
            onChange={(event) => setPassword(event.target.value)}
          />
        </label>
        <ul className="rules" id={rulesId} aria-label="A senha nova precisa ter">
          {passwordRules.map((rule) => (
            <li key={rule.text} data-ok={rule.accepts(password)}>
              {rule.text}
            </li>
          ))}
        </ul>
        <label className="field">
          Confirme a senha nova
          <input
            type="password"
            value={confirmation}
            autoComplete="new-password"
            onChange={(event) => setConfirmation(event.target.value)}
          />
        </label>
        {error && (
          <p className="alert" role="alert">
            {error}
          </p>
        )}
        <button className="btn btn--primary" type="submit" disabled={sending}>
          Trocar senha
        </button>
      </form>
      <LogoutButton />
    </>
  );
}

function validate(password: string, confirmation: string): string | null {
  const broken = brokenPasswordRules(password);
  if (broken.length > 0) return `Falta na senha nova: ${broken.map((rule) => rule.text).join(", ")}.`;
  if (password !== confirmation) return "A confirmação não confere com a senha nova.";
  return null;
}

function passwordErrorText(error: unknown): string {
  if (hasStatus(error, 400) && refusalTexts[error.body]) return refusalTexts[error.body];
  return describeError(error);
}
