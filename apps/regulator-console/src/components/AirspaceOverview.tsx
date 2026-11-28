import { useEffect, useState } from "react";
import { regulatorApi, type AirspaceSummary } from "../services/api";

export default function AirspaceOverview() {
  const [regions, setRegions] = useState<AirspaceSummary[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    let active = true;
    regulatorApi.airspace()
      .then((data) => { if (active) setRegions(data); })
      .catch((err: unknown) => {
        if (active) setError(err instanceof Error ? err.message : "Request failed");
      });
    return () => { active = false; };
  }, []);

  return (
    <section className="panel">
      <div className="row">
        <h2>Airspace by region</h2>
        <span className="pill">Reported data</span>
      </div>
      {error && <p className="error">{error}</p>}
      {!error && regions.length === 0 && <p className="muted">No regional records available.</p>}
      <div className="table-wrap">
        <table>
          <thead><tr><th>Region</th><th>Flights</th><th>Reservations</th><th>Restricted zones</th><th>Conflicts</th></tr></thead>
          <tbody>
            {regions.map((region) => (
              <tr key={region.regionId}>
                <td>{region.regionId}</td>
                <td>{region.activeFlights}</td>
                <td>{region.activeReservations}</td>
                <td>{region.restrictedZones}</td>
                <td className={region.conflictAlerts > 0 ? "warning" : ""}>{region.conflictAlerts}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}