export type FlagStrategy = {
  session_id: Record<string, boolean> | null;
  percent: number;
};

export type Flag = {
  id: string;
  flag_name: string;
  active: boolean;
  strategy: FlagStrategy;
  version: number;
  created_at: string;
};

export type FlagInput = {
  flag_name: string;
  active: boolean;
  strategy: ReturnType<typeof toWriteStrategy>;
};

export const INVALID_PROJECT = "Use letras minúsculas, números e hífen, até 64 caracteres.";
export const INVALID_FLAG_NAME = "Use letras, números, hífen e sublinhado.";
export const INVALID_PERCENT = "Informe um percentual entre 0 e 100.";
export const FLAG_EXISTS = "Já existe uma flag com esse nome neste project.";
export const FLAG_CHANGED = "Outra pessoa alterou esta flag. A tela mostra o valor atual.";
export const FLAG_DELETED = "Outra pessoa apagou esta flag.";

export function flagsPath(project: string): string {
  return `/featureflag/${encodeURIComponent(project)}`;
}

/** Igual a ValidateProject, em internal/featureflag/project.go. */
export function isValidProject(project: string): boolean {
  return /^[a-z0-9][a-z0-9-]{0,63}$/.test(project);
}

export function isValidFlagName(name: string): boolean {
  return /^[a-zA-Z0-9_-]+$/.test(name);
}

/** Vazio vale 0. Devolve null quando o texto não é um percentual de 0 a 100. */
export function parsePercent(text: string): number | null {
  const value = text.trim().replace(",", ".");
  if (value === "") return 0;
  if (!/^\d+(\.\d+)?$/.test(value)) return null;
  return Number(value) <= 100 ? Number(value) : null;
}

export function parseSessions(text: string): string[] {
  const sessions = text.split(",").map((session) => session.trim());
  return [...new Set(sessions.filter(Boolean))];
}

export function sortFlags(flags: Flag[]): Flag[] {
  return flags.toSorted((a, b) => a.flag_name.localeCompare(b.flag_name));
}

export function describeActive(flags: Flag[]): string {
  if (flags.length === 0) return "Sem flags ainda";
  const on = flags.filter((flag) => flag.active).length;
  return `${on} de ${flags.length} ${flags.length === 1 ? "flag ligada" : "flags ligadas"}`;
}

export function sessionsOf(strategy: FlagStrategy): string[] {
  return Object.keys(strategy.session_id ?? {}).sort();
}

/** A leitura traz session_id como mapa, e a escrita envia lista. */
export function toWriteStrategy(strategy: FlagStrategy): { percent: number; session_id: string[] } {
  return { percent: strategy.percent, session_id: sessionsOf(strategy) };
}

export function formatPercent(percent: number): string {
  return `${percent.toLocaleString("pt-BR", { maximumFractionDigits: 10 })}%`;
}

export function describeDistribution(strategy: FlagStrategy): string {
  const sessions = sessionsOf(strategy).length;
  const parts = [];
  if (strategy.percent > 0) parts.push(formatPercent(strategy.percent));
  if (sessions > 0) parts.push(sessions === 1 ? "1 sessão" : `${sessions} sessões`);
  return parts.join(" e ") || "Todos";
}

/** Mesma ordem de decisão do SDK: desligada, sessões, percentual, todos. */
export function describeAudience({ active, strategy }: Flag): string {
  if (!active) return "Ninguém. A flag está desligada.";
  if (sessionsOf(strategy).length > 0) return "Só as sessões da lista. O percentual não é usado.";
  if (strategy.percent > 0 && strategy.percent < 100) {
    return `Cerca de ${formatPercent(strategy.percent)} dos usuários, sempre os mesmos.`;
  }
  return "Todos.";
}

/** Parte dos usuários que recebe a feature, de 0 a 100. null com sessões, que não formam um percentual. */
export function reachOf({ active, strategy }: Flag): number | null {
  if (!active) return 0;
  if (sessionsOf(strategy).length > 0) return null;
  return strategy.percent > 0 ? strategy.percent : 100;
}

export function describeConflict(current: Flag): string {
  const sessions = sessionsOf(current.strategy);
  const value = [
    current.active ? "ligada" : "desligada",
    formatPercent(current.strategy.percent),
    sessions.length > 0 ? `sessões ${sessions.join(", ")}` : "sem sessões",
    `versão ${current.version}`,
  ].join(", ");
  return `Outra pessoa alterou esta flag. Valor atual: ${value}. Salvar de novo substitui esse valor.`;
}

/** Junta as listas de projects sem repetição e em ordem alfabética. */
export function mergeProjects(...lists: (string[] | null | undefined)[]): string[] {
  return [...new Set(lists.flatMap((list) => list ?? []))].sort();
}
