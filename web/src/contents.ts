export type SessionRule = {
  session_id: string;
  response: unknown;
};

export type WeightRule = {
  weight: number;
  response: unknown;
};

export type Content = {
  id: string;
  key: string;
  value: string;
  description: string;
  active: boolean;
  created_at: string;
  session_strategy: SessionRule[] | null;
  balancer_strategy: WeightRule[] | null;
};

export type ContentInput = {
  key: string;
  value: string;
  description: string;
  active: boolean;
  session_strategy: SessionRule[];
  balancer_strategy: WeightRule[];
};

export const INVALID_CONTENT_KEY = "Informe a chave do conteúdo.";
export const INVALID_JSON = "O JSON não é válido.";
export const INVALID_WEIGHTS = "Os pesos precisam somar 100.";
export const INVALID_DEFAULT_SESSION = "Inclua a sessão default.";
export const CONTENT_EXISTS = "Já existe um conteúdo com essa chave.";
export const CONTENT_GONE = "Este conteúdo não existe mais.";

export function contentPath(key: string): string {
  return `/contenthub/${encodeURIComponent(key)}`;
}

export function sortContents(contents: Content[]): Content[] {
  return contents.toSorted((a, b) => a.key.localeCompare(b.key));
}

export function sessionsOf(content: Content): SessionRule[] {
  return content.session_strategy ?? [];
}

export function weightsOf(content: Content): WeightRule[] {
  return content.balancer_strategy ?? [];
}

export function weightSum(weights: { weight: number }[]): number {
  return weights.reduce((total, item) => total + item.weight, 0);
}

export function prettyJSON(value: unknown): string {
  if (typeof value === "string") {
    const parsed = parseJSON(value);
    return parsed.ok ? JSON.stringify(parsed.value, null, 2) : value;
  }
  return JSON.stringify(value ?? null, null, 2);
}

export function parseJSON(text: string): { ok: true; value: unknown } | { ok: false } {
  try {
    return { ok: true, value: JSON.parse(text) };
  } catch {
    return { ok: false };
  }
}

export function toContentInput(content: Content, patch: Partial<ContentInput> = {}): ContentInput {
  return {
    key: content.key,
    value: content.value,
    description: content.description,
    active: content.active,
    session_strategy: sessionsOf(content),
    balancer_strategy: weightsOf(content),
    ...patch,
  };
}
