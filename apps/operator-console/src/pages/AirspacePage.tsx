
import { useEffect, useState } from "react";
import { airspaceService } from "../services/airspace";
import type { AirspaceZone } from "../types/airspace";
import { AirspaceMap } from "../components/AirspaceMap";

export function AirspacePage({ regionId }: { regionId: string }) {
  const [zones, setZones] = useState<AirspaceZone[]>([]);
  const [error, setError] = useState<string | null>(null);
  useEffect(() => {
    const controller = new AbortController();
    airspaceService.zones(regionId, controller.signal).then(setZones)
      .catch(e => { if (!controller.signal.aborted) setError(e instanceof Error ? e.message : "Airspace unavailable"); });
    return () => controller.abort();
  }, [regionId]);

  return <div className="page"><h1>Airspace</h1>
    {error && <p role="alert" className="notice">{error}</p>}
    <AirspaceMap zones={zones} />
  </div>;
}
