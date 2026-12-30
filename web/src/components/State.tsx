/** Estado só para leitura. O ponto cheio ou vazado repete o que o texto diz. */
export function State({ on, onLabel = "Ligada", offLabel = "Desligada" }: { on: boolean; onLabel?: string; offLabel?: string }) {
  return (
    <span className="state" data-on={on}>
      {on ? onLabel : offLabel}
    </span>
  );
}
