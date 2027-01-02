import { type InputHTMLAttributes, useId, useState } from "react";
import { Icon } from "./Icon";

type PasswordFieldProps = {
  label: string;
  value: string;
  onChange(value: string): void;
  autoComplete: InputHTMLAttributes<HTMLInputElement>["autoComplete"];
  required?: boolean;
  describedBy?: string;
};

/** Campo de senha com botão para mostrar ou ocultar o que foi digitado. */
export function PasswordField({ label, value, onChange, autoComplete, required, describedBy }: PasswordFieldProps) {
  const id = useId();
  const [visible, setVisible] = useState(false);

  return (
    <div className="field">
      <label htmlFor={id}>{label}</label>
      <span className="password-field">
        <input
          id={id}
          type={visible ? "text" : "password"}
          required={required}
          value={value}
          autoComplete={autoComplete}
          aria-describedby={describedBy}
          onChange={(event) => onChange(event.target.value)}
        />
        <button
          className="icon-btn"
          type="button"
          aria-label={visible ? `Ocultar ${label}` : `Mostrar ${label}`}
          aria-pressed={visible}
          aria-controls={id}
          onClick={() => setVisible((current) => !current)}
        >
          <Icon name={visible ? "eye-off" : "eye"} />
        </button>
      </span>
    </div>
  );
}
