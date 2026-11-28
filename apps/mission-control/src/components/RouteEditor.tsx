import { useEffect, useState } from "react";
import type { Coordinate, MissionWaypoint } from "../types/mission";

interface DraftCoord {
  latitude: string;
  longitude: string;
  altitudeM: string;
}

function toDraftCoord(coord: Coordinate): DraftCoord {
  return {
    latitude: String(coord.latitude),
    longitude: String(coord.longitude),
    altitudeM: String(coord.altitudeM),
  };
}

function parseCoordinate(draft: DraftCoord): { value?: Coordinate; error?: string } {
  const lat = Number(draft.latitude);
  const lon = Number(draft.longitude);
  const alt = Number(draft.altitudeM);

  if (
    draft.latitude.trim() === "" ||
    draft.longitude.trim() === "" ||
    draft.altitudeM.trim() === "" ||
    !Number.isFinite(lat) ||
    !Number.isFinite(lon) ||
    !Number.isFinite(alt)
  ) {
    return { error: "Coordinates and altitude must be finite numbers." };
  }
  if (lat < -90 || lat > 90) {
    return { error: "Latitude must be between -90 and 90." };
  }
  if (lon < -180 || lon > 180) {
    return { error: "Longitude must be between -180 and 180." };
  }
  if (alt < -500 || alt > 50000) {
    return { error: "Altitude is outside permitted planning bounds (-500m to 50000m)." };
  }

  return { value: { latitude: lat, longitude: lon, altitudeM: alt } };
}

export function RouteEditor(props: {
  origin: Coordinate;
  destination: Coordinate;
  waypoints: MissionWaypoint[];
  onChange: (value: {
    origin: Coordinate;
    destination: Coordinate;
    waypoints: MissionWaypoint[];
  }) => void;
}) {
  const [originDraft, setOriginDraft] = useState<DraftCoord>(() => toDraftCoord(props.origin));
  const [destinationDraft, setDestinationDraft] = useState<DraftCoord>(() =>
    toDraftCoord(props.destination),
  );
  const [error, setError] = useState("");
  const [savedNotice, setSavedNotice] = useState("");

  useEffect(() => {
    setOriginDraft(toDraftCoord(props.origin));
    setDestinationDraft(toDraftCoord(props.destination));
  }, [props.origin, props.destination]);

  function updateField(
    setter: React.Dispatch<React.SetStateAction<DraftCoord>>,
    key: keyof DraftCoord,
    rawValue: string,
  ) {
    setError("");
    setSavedNotice("");
    setter(prev => ({ ...prev, [key]: rawValue }));
  }

  function save() {
    const parsedOrigin = parseCoordinate(originDraft);
    if (!parsedOrigin.value) {
      setError(`Origin: ${parsedOrigin.error}`);
      return;
    }

    const parsedDest = parseCoordinate(destinationDraft);
    if (!parsedDest.value) {
      setError(`Destination: ${parsedDest.error}`);
      return;
    }

    for (let i = 0; i < props.waypoints.length; i++) {
      const wp = props.waypoints[i];
      const check = parseCoordinate(toDraftCoord(wp));
      if (!check.value) {
        setError(`Waypoint ${i + 1}: ${check.error}`);
        return;
      }
    }

    setError("");
    setSavedNotice("Route draft validated and staged for mission creation.");
    props.onChange({
      origin: parsedOrigin.value,
      destination: parsedDest.value,
      waypoints: props.waypoints,
    });
  }

  const renderCoordGroup = (
    title: string,
    draft: DraftCoord,
    setter: React.Dispatch<React.SetStateAction<DraftCoord>>,
  ) => (
    <fieldset>
      <legend>{title}</legend>
      {(["latitude", "longitude", "altitudeM"] as const).map(key => (
        <label key={key}>
          {key}
          <input
            type="number"
            step="any"
            value={draft[key]}
            onChange={e => updateField(setter, key, e.target.value)}
          />
        </label>
      ))}
    </fieldset>
  );

  return (
    <section className="panel">
      <h2>Route editor</h2>
      <p className="notice">
        Coordinate checks here are basic input validation only. The server must validate
        route geometry, terrain, geofences, altitude limits, weather and separation.
      </p>
      {renderCoordGroup("Origin", originDraft, setOriginDraft)}
      {renderCoordGroup("Destination", destinationDraft, setDestinationDraft)}
      <p>Existing intermediate waypoints: {props.waypoints.length}</p>
      {error && (
        <p role="alert" className="notice">
          {error}
        </p>
      )}
      {savedNotice && <p role="status">{savedNotice}</p>}
      <button type="button" onClick={save}>
        Validate &amp; stage route
      </button>
    </section>
  );
}