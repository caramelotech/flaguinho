/** Leituras de uma flag em um intervalo. A API devolve também os intervalos sem leitura. */
export type Bucket = {
  at: string;
  true: number;
  false: number;
  total: number;
};

export type Histogram = {
  buckets: Bucket[];
};

export type Period = {
  label: string;
  step: "5m" | "1h";
  buckets: number;
};

// A API aceita passo de 5m ou 1h e janela de até 48 horas.
export const PERIODS: Period[] = [
  { label: "Última hora", step: "5m", buckets: 12 },
  { label: "Últimas 24 horas", step: "1h", buckets: 24 },
  { label: "Últimas 48 horas", step: "1h", buckets: 48 },
];

const STEP_MS = { "5m": 5 * 60_000, "1h": 60 * 60_000 };

/** Começa no início de um intervalo, para a primeira barra não sair pela metade. */
export function histogramQuery({ step, buckets }: Period, now: Date): string {
  const size = STEP_MS[step];
  const currentBucket = Math.floor(now.getTime() / size) * size;
  const from = new Date(currentBucket - (buckets - 1) * size);
  return new URLSearchParams({ from: from.toISOString(), to: now.toISOString(), step }).toString();
}

export type Totals = Pick<Bucket, "true" | "false" | "total">;

export function sumBuckets(buckets: Bucket[]): Totals {
  const totals = { true: 0, false: 0, total: 0 };
  for (const bucket of buckets) {
    totals.true += bucket.true;
    totals.false += bucket.false;
    totals.total += bucket.total;
  }
  return totals;
}

export function formatExposure({ true: on, total }: Totals): string {
  if (total === 0) return "–";
  return (on / total).toLocaleString("pt-BR", { style: "percent", maximumFractionDigits: 1 });
}

/** Topo do eixo: o menor número redondo e par que cabe o maior intervalo. */
export function axisTop(highest: number): number {
  if (highest <= 2) return 2;
  const magnitude = 10 ** Math.floor(Math.log10(highest));
  const candidates = [1, 2, 4, 6, 8, 10].map((factor) => factor * magnitude);
  return candidates.find((top) => top >= highest && top % 2 === 0) ?? 20 * magnitude;
}
