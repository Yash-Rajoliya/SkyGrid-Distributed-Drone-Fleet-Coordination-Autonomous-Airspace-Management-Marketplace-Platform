import { useState } from "react";
import { useMission } from "../hooks/useMission";
import { MissionBoard } from "../components/MissionBoard";

const PAGE_SIZE = 50;

export function MissionPage({ regionId }: { regionId: string }) {
  const [offset, setOffset] = useState(0);
  const { missions, loading, error } = useMission(regionId, PAGE_SIZE, offset);

  return (
    <div className="page">
      <h1>Missions</h1>
      {loading && <p role="status">Loading missions…</p>}
      {error && (
        <p role="alert" className="notice">
          {error}
        </p>
      )}
      <MissionBoard missions={missions} />
      <div className="actions-row">
        <button
          type="button"
          disabled={loading || offset <= 0}
          onClick={() => setOffset(prev => Math.max(0, prev - PAGE_SIZE))}
        >
          Previous
        </button>
        <span className="muted">Page {Math.floor(offset / PAGE_SIZE) + 1}</span>
        <button
          type="button"
          disabled={loading || missions.length < PAGE_SIZE}
          onClick={() => setOffset(prev => prev + PAGE_SIZE)}
        >
          Next
        </button>
      </div>
    </div>
  );
}