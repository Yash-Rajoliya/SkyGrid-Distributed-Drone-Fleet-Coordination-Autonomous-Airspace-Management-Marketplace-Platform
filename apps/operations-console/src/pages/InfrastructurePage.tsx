import ServiceHealth from "../components/ServiceHealth";
import KafkaHealth from "../components/KafkaHealth";
import DatabaseHealth from "../components/DatabaseHealth";
import MissionWorkers from "../components/MissionWorkers";

export default function InfrastructurePage() {
  return (
    <>
      <h1>Infrastructure</h1>
      <p className="muted">Review service, streaming, persistence, and worker health.</p>
      <ServiceHealth />
      <KafkaHealth />
      <DatabaseHealth />
      <MissionWorkers />
    </>
  );
}