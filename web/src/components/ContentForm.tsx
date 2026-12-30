import { type FormEvent, useId, useState } from "react";
import {
  type Content,
  type ContentInput,
  INVALID_CONTENT_KEY,
  INVALID_DEFAULT_SESSION,
  INVALID_JSON,
  INVALID_WEIGHTS,
  parseJSON,
  prettyJSON,
  sessionsOf,
  weightSum,
  weightsOf,
} from "../contents";

type SessionDraft = { session_id: string; response: string };
type WeightDraft = { weight: string; response: string };

type ContentFormProps = {
  content?: Content;
  onSave(input: ContentInput): Promise<string | null>;
  onClose(): void;
};

export function ContentForm({ content, onSave, onClose }: ContentFormProps) {
  const [key, setKey] = useState(content?.key ?? "");
  const [description, setDescription] = useState(content?.description ?? "");
  const [active, setActive] = useState(content?.active ?? false);
  const [value, setValue] = useState(content ? prettyJSON(content.value) : "{\n  \n}");
  const [sessions, setSessions] = useState<SessionDraft[]>(() =>
    content ? sessionsOf(content).map((item) => ({ session_id: item.session_id, response: prettyJSON(item.response) })) : [],
  );
  const [weights, setWeights] = useState<WeightDraft[]>(() =>
    content
      ? weightsOf(content).map((item) => ({ weight: String(item.weight), response: prettyJSON(item.response) }))
      : [{ weight: "100", response: "{\n  \n}" }],
  );
  const [error, setError] = useState<string | null>(null);
  const [sending, setSending] = useState(false);
  const valueId = useId();

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError(null);
    const parsed = readForm({ key, description, active, value, sessions, weights, creating: !content });
    if (typeof parsed === "string") return setError(parsed);
    setSending(true);
    const failure = await onSave(parsed);
    setSending(false);
    if (failure) setError(failure);
  }

  return (
    <form className="panel content-form" onSubmit={(event) => void submit(event)}>
      {!content && (
        <label>
          Chave
          <input
            className="mono"
            value={key}
            autoComplete="off"
            spellCheck={false}
            onChange={(event) => setKey(event.target.value)}
          />
        </label>
      )}
      <label>
        Descrição
        <input value={description} autoComplete="off" onChange={(event) => setDescription(event.target.value)} />
      </label>
      <label className="check">
        <input type="checkbox" role="switch" checked={active} onChange={(event) => setActive(event.target.checked)} />
        {active ? "Ligado" : "Desligado"}
      </label>
      <label htmlFor={valueId}>Valor</label>
      <textarea
        id={valueId}
        className="mono"
        rows={8}
        value={value}
        spellCheck={false}
        onChange={(event) => setValue(event.target.value)}
      />
      <fieldset>
        <legend>Sessões</legend>
        <p className="help">Se houver sessão, inclua default. A resposta de cada sessão é um JSON.</p>
        {sessions.map((session, index) => (
          <div className="rule" key={index}>
            <label>
              Sessão
              <input
                className="mono"
                value={session.session_id}
                autoComplete="off"
                spellCheck={false}
                onChange={(event) => setSessions(replace(sessions, index, { ...session, session_id: event.target.value }))}
              />
            </label>
            <label htmlFor={`${valueId}-session-${index}`}>Resposta</label>
            <textarea
              id={`${valueId}-session-${index}`}
              className="mono"
              rows={4}
              value={session.response}
              spellCheck={false}
              onChange={(event) => setSessions(replace(sessions, index, { ...session, response: event.target.value }))}
            />
            <button className="btn btn--quiet" type="button" onClick={() => setSessions(sessions.filter((_, item) => item !== index))}>
              Remover sessão
            </button>
          </div>
        ))}
        <button
          className="btn btn--ghost"
          type="button"
          onClick={() => setSessions([...sessions, { session_id: sessions.length === 0 ? "default" : "", response: "{\n  \n}" }])}
        >
          Adicionar sessão
        </button>
      </fieldset>
      <fieldset>
        <legend>Pesos</legend>
        <p className="help">Os pesos precisam somar 100. Soma atual: {sumDraft(weights)}.</p>
        {weights.map((item, index) => (
          <div className="rule" key={index}>
            <label>
              Peso
              <input
                inputMode="numeric"
                value={item.weight}
                onChange={(event) => setWeights(replace(weights, index, { ...item, weight: event.target.value }))}
              />
            </label>
            <label htmlFor={`${valueId}-weight-${index}`}>Resposta</label>
            <textarea
              id={`${valueId}-weight-${index}`}
              className="mono"
              rows={4}
              value={item.response}
              spellCheck={false}
              onChange={(event) => setWeights(replace(weights, index, { ...item, response: event.target.value }))}
            />
            <button className="btn btn--quiet" type="button" onClick={() => setWeights(weights.filter((_, current) => current !== index))}>
              Remover peso
            </button>
          </div>
        ))}
        <button className="btn btn--ghost" type="button" onClick={() => setWeights([...weights, { weight: "0", response: "{\n  \n}" }])}>
          Adicionar peso
        </button>
      </fieldset>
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
          {content ? "Salvar" : "Criar conteúdo"}
        </button>
      </div>
    </form>
  );
}

function readForm(form: {
  key: string;
  description: string;
  active: boolean;
  value: string;
  sessions: SessionDraft[];
  weights: WeightDraft[];
  creating: boolean;
}): ContentInput | string {
  const key = form.key.trim();
  if (form.creating && key === "") return INVALID_CONTENT_KEY;
  const value = readJSON(form.value);
  if (value === null) return INVALID_JSON;
  const sessions = [];
  for (const session of form.sessions) {
    const sessionId = session.session_id.trim();
    if (sessionId === "") return "Informe o nome de cada sessão.";
    const response = readJSON(session.response);
    if (response === null) return INVALID_JSON;
    sessions.push({ session_id: sessionId, response: response.value });
  }
  if (sessions.length > 0 && !sessions.some((session) => session.session_id === "default")) return INVALID_DEFAULT_SESSION;
  const weights = [];
  for (const item of form.weights) {
    const weight = Number(item.weight);
    if (!Number.isInteger(weight) || weight < 0) return "Informe um peso inteiro, zero ou maior.";
    const response = readJSON(item.response);
    if (response === null) return INVALID_JSON;
    weights.push({ weight, response: response.value });
  }
  if (weightSum(weights) !== 100) return INVALID_WEIGHTS;
  return {
    key,
    value: typeof value.value === "string" ? value.value : JSON.stringify(value.value),
    description: form.description.trim(),
    active: form.active,
    session_strategy: sessions,
    balancer_strategy: weights,
  };
}

function readJSON(text: string) {
  const parsed = parseJSON(text);
  return parsed.ok ? parsed : null;
}

function sumDraft(weights: WeightDraft[]): number {
  return weights.reduce((total, item) => total + (Number(item.weight) || 0), 0);
}

function replace<T>(items: T[], index: number, next: T): T[] {
  return items.map((item, current) => (current === index ? next : item));
}
