export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly body: string,
  ) {
    super(`request failed with status ${status}`);
  }
}

export const GENERIC_ERROR = "Não foi possível concluir. Tente de novo.";
export const ADMIN_ONLY = "Só administradores acessam esta página.";

// Textos da API que decidem a mensagem, porque o status sozinho não basta.
const forbiddenTexts: Record<string, string> = {
  "no access to this project": "Você não tem acesso a este project.",
  "admin role required": ADMIN_ONLY,
  "no permission for this action": "Você não tem permissão para esta ação.",
};

export async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const response = await fetch(`/v1${path}`, {
    method,
    headers: body === undefined ? {} : { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!response.ok) throw new ApiError(response.status, (await response.text()).trim());

  const isJSON = response.headers.get("Content-Type")?.includes("application/json");
  return (isJSON ? await response.json() : null) as T;
}

export function hasStatus(error: unknown, ...statuses: number[]): error is ApiError {
  return error instanceof ApiError && statuses.includes(error.status);
}

export function isPasswordChangeRequired(error: unknown): boolean {
  return hasStatus(error, 403) && error.body === "password change required";
}

export function describeError(error: unknown): string {
  if (hasStatus(error, 403)) return forbiddenTexts[error.body] ?? GENERIC_ERROR;
  return GENERIC_ERROR;
}
