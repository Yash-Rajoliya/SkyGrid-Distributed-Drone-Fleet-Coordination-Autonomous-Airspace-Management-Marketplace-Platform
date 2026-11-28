import RegionalHealth from "../components/RegionalHealth";
import ShardHealth from "../components/ShardHealth";

export default function RegionalHealthPage() {
  return (
    <>
      <h1>Regional health</h1>
      <p className="muted">Inspect cell-level availability and mission-shard ownership indicators.</p>
      <RegionalHealth />
      <ShardHealth />
    </>
  );
}