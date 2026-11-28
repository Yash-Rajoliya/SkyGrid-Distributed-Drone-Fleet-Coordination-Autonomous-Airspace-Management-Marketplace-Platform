
import { useConflicts } from "../hooks/useConflicts";
import { ConflictPanel } from "../components/ConflictPanel";

export function ConflictsPage({ regionId }: { regionId: string }) {
  const { conflicts, loading, error } = useConflicts(regionId);
  return <div className="page"><h1>Airspace conflicts</h1>
    {loading && <p>Loading conflicts…</p>}
    {error && <p role="alert" className="notice">{error}</p>}
    <ConflictPanel conflicts={conflicts} />
  </div>;
}
