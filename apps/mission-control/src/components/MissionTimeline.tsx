import type { MissionEvent } from "../types/mission";

export function MissionTimeline({ events }: { events: MissionEvent[] }) {
  const sorted = [...events].sort((a, b) => {
    const timeDiff = Date.parse(a.timestamp) - Date.parse(b.timestamp);
    if (!Number.isNaN(timeDiff) && timeDiff !== 0) {
      return timeDiff;
    }
    return a.timestamp.localeCompare(b.timestamp);
  });

  return (
    <section className="panel">
      <h2>Mission timeline</h2>
      {sorted.length === 0 && <p>No timeline events available.</p>}
      <ol>
        {sorted.map(event => (
          <li className="list-item" key={event.id}>
            <strong>{event.type}</strong> · {event.timestamp}
            <p>{event.detail}</p>
            <small>Actor: {event.actor}</small>
          </li>
        ))}
      </ol>
    </section>
  );
}