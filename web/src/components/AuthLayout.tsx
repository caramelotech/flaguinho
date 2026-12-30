import type { ReactNode } from "react";
import logo from "../../../site/assets/img/logo-dark.svg";
import { Signature } from "./Signature";
import { ThemeButton } from "./ThemeButton";
import { Toggle } from "./Toggle";

// Quais interruptores do painel de marca aparecem ligados. Fixo, para a tela não mudar a cada carga.
const PATTERN = "0010010100001000101000010";

/** Moldura das páginas anteriores ao painel: login, troca de senha e falha ao carregar. */
export function AuthLayout({ children }: { children: ReactNode }) {
  return (
    <div className="auth">
      <a className="skip-link" href="#conteudo">
        Pular para o conteúdo
      </a>
      <div className="auth__brand">
        <div className="on-brand">
          <img src={logo} alt="flaguinho" width="164" height="36" />
          <p className="auth__claim">Ligue, libere aos poucos e desligue features sem redeploy.</p>
          <div className="auth__pattern" aria-hidden="true">
            {[...PATTERN].map((state, index) => (
              <Toggle key={index} on={state === "1"} />
            ))}
          </div>
          <Signature />
        </div>
      </div>
      <main className="auth__main" id="conteudo">
        <ThemeButton />
        <div className="auth__content">{children}</div>
      </main>
    </div>
  );
}
