# Event Security

## 1. Purpose

Event security protects event producers, consumers, schemas, brokers, payloads, and replay tooling from unauthorized access, tampering, data leakage, and resource abuse.

Security controls must preserve the platform's regional ownership and safety boundaries.

## 2. Identity and authentication

- Authenticate service identities using the platform's approved workload identity and credential mechanisms.
- Avoid shared long-lived credentials where short-lived workload identity is available.
- Rotate credentials under a documented process.
- Restrict administrative identities separately from producer and consumer identities.
- Verify that the logical producer in the event envelope is consistent with the authenticated publisher.

Envelope fields alone are not proof of identity.

## 3. Authorization

Apply least-privilege topic ACLs:

- Producers receive write permission only for approved topics.
- Consumers receive read permission only for required topics and consumer groups.
- Schema registration is restricted to approved automation or domain owners.
- Replay access is separated from normal consumption.
- DLQ payload access is limited and audited.
- Cross-region replication is explicitly authorized.

## 4. Encryption and network controls

Use approved transport encryption and broker-side storage encryption. Restrict broker, registry, and administrative endpoints to authorized network paths. Certificate and key rotation must be tested for continuity and failure behavior.

## 5. Payload minimization

Events should contain the minimum information required by their consumers. Prefer stable identifiers and controlled references over embedding large records or sensitive documents.

Never publish credentials, private keys, payment secrets, access tokens, or unrestricted personal information. Precise location, identity, and flight history must follow their data classification and access policy.

## 6. Integrity and trust

Use authenticated transport and the platform's approved integrity controls. For safety-sensitive contracts, validate provenance, source version, and any required signature or attestation at the relevant trust boundary.

A syntactically valid event is not necessarily trustworthy. Consumers must validate producer permissions and domain invariants.

## 7. Untrusted content

Treat payload strings, trace metadata, schema content, and DLQ records as untrusted input. Apply size limits, parser limits, safe logging, and output encoding in tools and dashboards.

## 8. Replay and incident response

Replay can create broad downstream effects. Require scoped permissions, approval where appropriate, rate limits, audit records, and explicit side-effect controls. Security incidents may require credential revocation, topic isolation, producer quarantine, and controlled reprocessing.

## 9. Regional isolation

Do not replicate all events globally by default. Cross-region transfer must have an approved purpose, data classification review, authorized destination, and documented handling of replicated data.

## 10. Audit and monitoring

Record administrative topic changes, ACL changes, schema registrations, sensitive payload access, replay starts/stops, and DLQ remediation. Monitor unauthorized publication, unknown producers, schema violations, anomalous volume, and unexpected cross-region traffic.

## 11. Threat scenarios

Assess spoofed producers, compromised consumers, malicious or oversized payloads, schema abuse, credential leakage, replay attacks, topic misconfiguration, unauthorized archive access, and event poisoning.

## 12. Safety boundary

No event, including an event produced by an AI service, can independently authorize a physical command. Authorization and deterministic safety checks remain separate mandatory controls.