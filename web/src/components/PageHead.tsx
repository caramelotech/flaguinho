import { Fragment, type ReactNode } from "react";
import { Link } from "react-router";

type Crumb = {
  to: string;
  label: string;
  mono?: boolean;
};

type PageHeadProps = {
  title: string;
  /** Para nomes de project e de flag, que a pessoa copia para o código. */
  mono?: boolean;
  crumbs?: Crumb[];
  text?: ReactNode;
  /** Ações da página. */
  children?: ReactNode;
};

export function PageHead({ title, mono, crumbs = [], text, children }: PageHeadProps) {
  return (
    <header className="page-head">
      {crumbs.length > 0 && (
        <nav className="crumbs" aria-label="Você está em">
          {crumbs.map((crumb, index) => (
            <Fragment key={crumb.to}>
              {index > 0 && <span aria-hidden="true">/</span>}
              <Link className={crumb.mono ? "mono" : undefined} to={crumb.to}>
                {crumb.label}
              </Link>
            </Fragment>
          ))}
        </nav>
      )}
      <div className="page-head__row">
        <h1 className={mono ? "mono" : undefined}>{title}</h1>
        {children && <div className="actions">{children}</div>}
      </div>
      {text && <p className="page-head__text">{text}</p>}
    </header>
  );
}
