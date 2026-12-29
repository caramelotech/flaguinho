type LoadingProps = {
  /** Lido pelo leitor de tela. */
  text: string;
  shape: "cards" | "rows" | "panel";
};

const BLOCKS = { cards: 3, rows: 5, panel: 1 };

/** Ocupa o lugar do conteúdo enquanto ele carrega, para a página não pular. */
export function Loading({ text, shape }: LoadingProps) {
  return (
    <>
      <p className="visually-hidden" role="status">
        {text}
      </p>
      <div className={`loading loading--${shape}`} aria-hidden="true">
        {Array.from({ length: BLOCKS[shape] }, (_, index) => (
          <span key={index} />
        ))}
      </div>
    </>
  );
}
