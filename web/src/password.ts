export type PasswordRule = {
  text: string;
  accepts(password: string): boolean;
};

// Mesmas regras de ValidatePassword, em internal/user/password_policy.go.
export const passwordRules: PasswordRule[] = [
  { text: "8 caracteres ou mais", accepts: (password) => [...password].length >= 8 },
  { text: "uma letra maiúscula", accepts: (password) => /\p{Lu}/u.test(password) },
  { text: "uma letra minúscula", accepts: (password) => /\p{Ll}/u.test(password) },
  { text: "um número", accepts: (password) => /\p{Nd}/u.test(password) },
  { text: "um caractere especial", accepts: (password) => /[\p{P}\p{S}]/u.test(password) },
];

export function brokenPasswordRules(password: string): PasswordRule[] {
  return passwordRules.filter((rule) => !rule.accepts(password));
}
