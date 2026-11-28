import { useState } from "react";
import AirspaceOverview from "../components/AirspaceOverview";

export default function AirspacePage() {
  const [region, setRegion] = useState("all");
  return (
    <>
      <h1>Airspace oversight</h1>
      <p className="muted">Review regional airspace reservations and reported conflicts.</p>
      <div className="toolbar">
        <label>Region filter <input value={region} onChange={(e) => setRegion(e.target.value)} placeholder="all regions" /></label>
      </div>
      {region !== "all" && <p className="muted">Selected filter: {region}. Connect this control to a server-side filtered query before relying on it.</p>}
      <AirspaceOverview />
    </>
  );
}