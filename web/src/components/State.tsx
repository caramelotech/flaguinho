/** Estado de uma flag, só para leitura. O ponto cheio ou vazado repete o que o texto diz. */
export function State({ on }: { on: boolean }) {
  return (
    <span className="state" data-on={on}>
      {on ? "Ligada" : "Desligada"}
    </span>
  );
}
