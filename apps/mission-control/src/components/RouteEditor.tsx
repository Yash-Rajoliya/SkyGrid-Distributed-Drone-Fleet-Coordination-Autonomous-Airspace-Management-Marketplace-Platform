
import { useState } from "react";
import type { Coordinate, MissionWaypoint } from "../types/mission";

export function RouteEditor(props: {
  origin: Coordinate;
  destination: Coordinate;
  waypoints: MissionWaypoint[];
  onChange: (value: { origin: Coordinate; destination: Coordinate; waypoints: MissionWaypoint[] }) => void;
}) {
  const [origin, setOrigin] = useState(props.origin);
  const [destination, setDestination] = useState(props.destination);
  const [error, setError] = useState("");

  function update(
    setter: (value: Coordinate) => void,
    current: Coordinate,
    key: keyof Coordinate,
    value: string
  ) {
    const number = Number(value);
    if (!Number.isFinite(number)) return;
    setter({ ...current, [key]: number });
  }

  function save() {
    const valid = (p: Coordinate) => p.latitude >= -90 && p.latitude <= 90
      && p.longitude >= -180 && p.longitude <= 180
      && Number.isFinite(p.altitudeM);
    if (!valid(origin) || !valid(destination)) {
      setError("Coordinates are outside the accepted numeric range.");
      return;
    }
    setError("");
    props.onChange({ origin, destination, waypoints: props.waypoints });
  }

  const fields = (title: string, value: Coordinate, setter: (value: Coordinate) => void) =>
    <fieldset><legend>{title}</legend>
      {(["latitude", "longitude", "altitudeM"] as const).map(key =>
        <label key={key}>{key}
          <input type="number" step="any" value={value[key]}
            onChange={e => update(setter, value, key, e.target.value)} />
        </label>)}
    </fieldset>;

  return <section className="panel">
    <h2>Route editor</h2>
    <p className="notice">Coordinate checks here are basic input validation only. The server must validate route geometry, terrain, geofences, altitude limits, weather and separation.</p>
    {fields("Origin", origin, setOrigin)}
    {fields("Destination", destination, setDestination)}
    <p>Existing intermediate waypoints: {props.waypoints.length}</p>
    {error && <p role="alert">{error}</p>}
    <button onClick={save}>Submit route draft</button>
  </section>;
}
