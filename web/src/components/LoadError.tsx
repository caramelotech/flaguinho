import { GENERIC_ERROR } from "../api";

type LoadErrorProps = {
  text: string;
  onRetry(): Promise<unknown>;
};

/** Só o erro genérico pode se resolver sozinho, então só ele oferece nova tentativa. */
export function LoadError({ text, onRetry }: LoadErrorProps) {
  return (
    <div className="toolbar">
      <p className="alert" role="alert">
        {text}
      </p>
      {text === GENERIC_ERROR && (
        <button className="btn btn--ghost" type="button" onClick={() => void onRetry()}>
          Tentar de novo
        </button>
      )}
    </div>
  );
}
