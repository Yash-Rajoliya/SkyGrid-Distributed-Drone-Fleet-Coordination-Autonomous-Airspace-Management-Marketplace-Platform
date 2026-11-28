
import type { OperationalWarning } from "../types/flight";

export function WeatherWarnings({ warnings }: { warnings: OperationalWarning[] }) {
  const weather = warnings.filter(w => w.source === "weather");
  return <section className="panel">
    <h2>Weather warnings</h2>
    {weather.length === 0 && <p>Weather data unavailable or no weather warnings reported. Do not interpret missing data as safe conditions.</p>}
    {weather.map(w => <article className="list-item" key={w.id}>
      <div className="split"><strong>{w.severity.toUpperCase()}</strong><small>{w.observedAt}</small></div>
      <p>{w.message}</p>
    </article>)}
  </section>;
}
