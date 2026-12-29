import { type CSSProperties, useCallback, useEffect, useRef, useState } from "react";
import { describeError, hasStatus } from "../api";
import { flagsPath } from "../flags";
import {
  axisTop,
  type Bucket,
  formatExposure,
  type Histogram,
  histogramQuery,
  PERIODS,
  type Period,
  sumBuckets,
} from "../metrics";
import { useSession } from "../session";
import { Loading } from "./Loading";
import { Segmented } from "./Segmented";

const METRICS_DISABLED =
  "As métricas estão desligadas neste servidor. Para ligar, defina METRICS_STORE=mongodb e reinicie o servidor.";
const METRICS_UNAVAILABLE = "O banco de métricas não respondeu. Tente de novo.";

type Loaded = { period: Period; buckets: Bucket[] };

export function FlagMetrics({ project, name }: { project: string; name: string }) {
  const { call } = useSession();
  const [period, setPeriod] = useState(PERIODS[1]);
  const [loaded, setLoaded] = useState<Loaded | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);
  const latest = useRef(0);

  const load = useCallback(async () => {
    // Trocar de período depressa pode inverter a ordem das respostas. Só a última vale.
    const request = ++latest.current;
    setLoading(true);
    setError(null);
    try {
      const path = `${flagsPath(project)}/metrics/${encodeURIComponent(name)}`;
      const { buckets } = await call<Histogram>("GET", `${path}?${histogramQuery(period, new Date())}`);
      if (request === latest.current) setLoaded({ period, buckets });
    } catch (failure) {
      if (request !== latest.current) return;
      setLoaded(null);
      setError(describeMetricsError(failure));
    }
    if (request === latest.current) setLoading(false);
  }, [call, project, name, period]);

  useEffect(() => {
    void load();
  }, [load]);

  if (error === METRICS_DISABLED) return <p className="empty">{METRICS_DISABLED}</p>;

  return (
    <section aria-label="Métricas" aria-busy={loading}>
      <div className="toolbar">
        <Segmented
          legend="Período"
          value={period.label}
          onChange={(label) => setPeriod(findPeriod(label))}
          options={PERIODS.map(({ label }) => ({ value: label, label }))}
        />
        <button className="btn btn--ghost" type="button" disabled={loading} onClick={() => void load()}>
          Atualizar
        </button>
      </div>
      {error && (
        <p className="alert" role="alert">
          {error}
        </p>
      )}
      {!loaded && !error && <Loading text="Carregando as métricas." shape="panel" />}
      {loaded && <Report {...loaded} />}
    </section>
  );
}

function Report({ period, buckets }: Loaded) {
  const totals = sumBuckets(buckets);
  if (totals.total === 0) {
    return (
      <div className="empty">
        <p>Nenhuma leitura neste período.</p>
        <p className="help">O SDK envia as leituras a cada 60 segundos, por padrão, enquanto o Listen está rodando.</p>
      </div>
    );
  }

  return (
    <>
      <div className="panel">
        <dl className="totals">
          <Total label="Exposição" value={formatExposure(totals)} />
          <Total label="Leituras" value={formatCount(totals.total)} />
          <Total label="Ligada" value={formatCount(totals.true)} tone="on" />
          <Total label="Desligada" value={formatCount(totals.false)} tone="off" />
        </dl>
        <Chart period={period} buckets={buckets} />
        <p className="help">
          Exposição é a parte das leituras em que a feature estava ligada. Cada consulta ao SDK conta como uma leitura,
          então os números não são de usuários únicos.
        </p>
      </div>
      <h2 className="section-title">Leituras por intervalo</h2>
      <div className="panel panel--table">
        <BucketTable period={period} buckets={buckets} />
      </div>
    </>
  );
}

function Total({ label, value, tone }: { label: string; value: string; tone?: "on" | "off" }) {
  return (
    <div>
      <dt data-tone={tone}>{label}</dt>
      <dd>{value}</dd>
    </div>
  );
}

/** Só visual: a tabela logo abaixo traz os mesmos números em texto. */
function Chart({ period, buckets }: Loaded) {
  const top = axisTop(Math.max(...buckets.map(({ total }) => total)));
  const labelEvery = Math.ceil(buckets.length / 6);

  return (
    <div className="chart" aria-hidden="true">
      <div className="chart__axis">
        <span>{formatCount(top)}</span>
        <span>{formatCount(top / 2)}</span>
        <span>0</span>
      </div>
      <div className="chart__bars">
        {buckets.map((bucket) => (
          <div className="chart__slot" key={bucket.at} title={describeBucket(period, bucket)}>
            <div className="chart__bar" data-tone="off" style={barHeight(bucket.false, top)} />
            <div className="chart__bar" data-tone="on" style={barHeight(bucket.true, top)} />
          </div>
        ))}
      </div>
      <div className="chart__times">
        {buckets.map(({ at }, index) => (
          <span key={at}>{index % labelEvery === 0 && <span>{formatTime(at)}</span>}</span>
        ))}
      </div>
    </div>
  );
}

function BucketTable({ period, buckets }: Loaded) {
  const withReads = buckets.filter(({ total }) => total > 0).reverse();
  return (
    <table className="numbers">
      <thead>
        <tr>
          <th scope="col">Início</th>
          <th scope="col">Leituras</th>
          <th scope="col">Ligada</th>
          <th scope="col">Desligada</th>
          <th scope="col">Exposição</th>
        </tr>
      </thead>
      <tbody>
        {withReads.map((bucket) => (
          <tr key={bucket.at}>
            <th scope="row">{formatStart(period, bucket.at)}</th>
            <td>{formatCount(bucket.total)}</td>
            <td>{formatCount(bucket.true)}</td>
            <td>{formatCount(bucket.false)}</td>
            <td>{formatExposure(bucket)}</td>
          </tr>
        ))}
      </tbody>
    </table>
  );
}

function describeMetricsError(failure: unknown): string {
  if (hasStatus(failure, 404) && failure.body === "metrics_disabled") return METRICS_DISABLED;
  if (hasStatus(failure, 503)) return METRICS_UNAVAILABLE;
  return describeError(failure);
}

function findPeriod(label: string): Period {
  return PERIODS.find((period) => period.label === label) ?? PERIODS[1];
}

function barHeight(value: number, top: number): CSSProperties {
  return { height: `${(value / top) * 100}%` };
}

function describeBucket(period: Period, bucket: Bucket): string {
  return `${formatStart(period, bucket.at)}: ${formatCount(bucket.true)} ligada, ${formatCount(bucket.false)} desligada`;
}

function formatCount(value: number): string {
  return value.toLocaleString("pt-BR");
}

function formatTime(at: string): string {
  return new Date(at).toLocaleTimeString("pt-BR", { hour: "2-digit", minute: "2-digit" });
}

/** Na última hora o dia é óbvio. Nos outros períodos a mesma hora aparece em mais de um dia. */
function formatStart(period: Period, at: string): string {
  if (period.step === "5m") return formatTime(at);
  const day = new Date(at).toLocaleDateString("pt-BR", { day: "2-digit", month: "2-digit" });
  return `${day}, ${formatTime(at)}`;
}
