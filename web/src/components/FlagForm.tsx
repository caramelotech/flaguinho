import { type FormEvent, useId, useState } from "react";
import {
  type Flag,
  type FlagInput,
  INVALID_FLAG_NAME,
  INVALID_PERCENT,
  isValidFlagName,
  parsePercent,
  parseSessions,
  sessionsOf,
} from "../flags";
import { Dialog } from "./Dialog";

type FlagFormProps = {
  /** Flag lida da API. Sem ela, o formulário cria uma flag. */
  flag?: Flag;
  /** Devolve o texto do erro, ou null quando salvou. */
  onSave(input: FlagInput): Promise<string | null>;
  onClose(): void;
};

export function FlagForm({ flag, onSave, onClose }: FlagFormProps) {
  const [name, setName] = useState(flag?.flag_name ?? "");
  const [active, setActive] = useState(flag?.active ?? false);
  const [percent, setPercent] = useState(flag ? initialPercent(flag) : "");
  const [sessions, setSessions] = useState(flag ? sessionsOf(flag.strategy).join(", ") : "");
  const [error, setError] = useState<string | null>(null);
  const [sending, setSending] = useState(false);
  const helpId = useId();

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError(null);

    const flagName = name.trim();
    const parsedPercent = parsePercent(percent);
    if (!flag && !isValidFlagName(flagName)) return setError(INVALID_FLAG_NAME);
    if (parsedPercent === null) return setError(INVALID_PERCENT);

    setSending(true);
    const failure = await onSave({
      flag_name: flagName,
      active,
      strategy: { percent: parsedPercent, session_id: parseSessions(sessions) },
    });
    setSending(false);
    setError(failure);
  }

  return (
    <Dialog title={flag ? `Editar ${flag.flag_name}` : "Nova flag"} busy={sending} onClose={onClose}>
      <form className="form" noValidate onSubmit={(event) => void submit(event)}>
        {!flag && (
          <label className="field">
            Nome
            <input className="mono" value={name} autoComplete="off" onChange={(event) => setName(event.target.value)} />
          </label>
        )}
        <label className="check">
          <input type="checkbox" role="switch" checked={active} onChange={(event) => setActive(event.target.checked)} />
          Ligada
        </label>
        <label className="field">
          Percentual do rollout
          <input
            value={percent}
            inputMode="decimal"
            autoComplete="off"
            aria-describedby={helpId}
            onChange={(event) => setPercent(event.target.value)}
          />
        </label>
        <label className="field">
          Sessões, separadas por vírgula
          <input
            className="mono"
            value={sessions}
            autoComplete="off"
            aria-describedby={helpId}
            onChange={(event) => setSessions(event.target.value)}
          />
        </label>
        <p className="help" id={helpId}>
          Sem percentual e sem sessões, a flag ligada vale para todos. Com sessões, só elas recebem a feature e o
          percentual não é usado.
        </p>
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
            {flag ? "Salvar" : "Criar flag"}
          </button>
        </div>
      </form>
    </Dialog>
  );
}

function initialPercent({ strategy }: Flag): string {
  return strategy.percent > 0 ? String(strategy.percent).replace(".", ",") : "";
}
