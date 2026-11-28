
import { useMission } from "../hooks/useMission";
import { MissionBoard } from "../components/MissionBoard";

export function MissionPage({ regionId }: { regionId: string }) {
  const { missions, loading, error } = useMission(regionId);
  return <div className="page"><h1>Missions</h1>
    {loading && <p>Loading missions…</p>}
    {error && <p role="alert" className="notice">{error}</p>}
    <MissionBoard missions={missions} />
  </div>;
}
