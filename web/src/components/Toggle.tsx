/** O interruptor do logo em tamanho pequeno. Só visual: o estado também precisa aparecer em texto. */
export function Toggle({ on }: { on: boolean }) {
  return <span className="toggle" data-on={on} aria-hidden="true" />;
}
