
# Domain Model Catalog

## 1. Purpose

This catalog lists the core domain concepts and defines their intended meanings and ownership. Detailed attributes, validation rules, and relationships belong in the relevant domain and data-model documents.

The catalog is the terminology baseline for APIs, events, database schemas, state machines, and tests.

## 2. Identity and organization

| Entity | Meaning | Primary ownership |
|---|---|---|
| Tenant | An organization or customer boundary within the platform | Identity / tenant administration |
| User | A human identity with assigned permissions | Identity |
| Service Identity | A non-human identity used by a service or workload | Identity |
| Role / Policy | A named permission grouping or rule set | Identity / policy management |
| Audit Record | A record of a security-sensitive or significant action | Audit |

Tenant identity must be propagated and enforced at service boundaries where data is tenant-scoped. Tenant identifiers supplied by clients are not, by themselves, proof of authorization.

## 3. Fleet and pilot domain

| Entity | Meaning | Primary ownership |
|---|---|---|
| Drone | A registered aircraft or drone platform identity | Fleet |
| Drone Capability Profile | Supported payload, endurance, operating envelope, and capability metadata | Fleet |
| Fleet | A managed group of drones | Fleet |
| Fleet Membership | The relationship between a drone and a fleet over a defined period | Fleet |
| Drone Health Snapshot | A timestamped view of reported operational condition | Fleet / telemetry projections |
| Pilot | A human operator identity and operational profile | Pilot |
| Pilot Certification | A qualification with scope, issuer, and validity period | Pilot |
| Pilot Assignment | A time-bounded relationship between a pilot and an operation | Pilot / mission workflow |

Capability and health information may be derived from telemetry, but its freshness and source must remain visible.

## 4. Airspace domain

| Entity | Meaning | Primary ownership |
|---|---|---|
| Airspace Zone | A spatially and temporally defined area with operational rules | Airspace |
| Corridor | A defined route region or passage with applicable constraints | Airspace |
| Temporary Restriction | A time-bounded or event-triggered restriction | Airspace |
| Airspace Slot | A bounded capacity allocation for a time and spatial scope | Airspace |
| Airspace Reservation | A request or confirmed allocation of airspace capacity | Airspace / reservation workflow |
| Weather Observation | A time- and location-qualified observation or forecast | External-data integration / weather domain if introduced |

Spatial validity alone is insufficient. A route must also satisfy temporal, altitude-reference, vehicle, authorization, and applicable jurisdictional constraints.

## 5. Marketplace domain

| Entity | Meaning | Primary ownership |
|---|---|---|
| Listing | An offer for a defined service, capacity, or operational resource | Marketplace |
| Price Quote | A price calculated for a defined scope and validity interval | Marketplace |
| Reservation | A commercial or capacity commitment with explicit status | Marketplace or airspace, depending on reservation type |
| Payment Intent | A request to collect or authorize funds through a payment provider | Marketplace/payment integration |
| Settlement | Reconciliation and allocation of captured funds or payable amounts | Marketplace/payment integration |
| Refund | A compensating financial operation | Marketplace/payment integration |

Commercial reservation state and airspace allocation state are related but not interchangeable. Their relationship must be coordinated through an explicit workflow.

## 6. Mission and execution domain

| Entity | Meaning | Primary ownership |
|---|---|---|
| Mission | An intended operation with goals, constraints, and lifecycle state | Mission orchestrator |
| Mission Assignment | The selected drone, pilot, fleet, or execution resources | Mission workflow |
| Mission Plan | A versioned plan describing intended execution | Mission / planning |
| Route | A spatial-temporal path proposed or approved for a mission | Planning / mission |
| Conflict Assessment | An assessment of incompatible or unsafe overlapping operations | Conflict engine |
| Safety Evaluation | A recorded result of evaluating applicable safety rules | Safety engine |
| Command | An authenticated, authorized, sequenced instruction intended for a drone or controller | Command service |
| Telemetry Event | A timestamped report from a drone or related system | Telemetry pipeline |
| Mission Outcome | A verified result of execution or termination | Mission orchestrator |

A proposed route is not necessarily approved. A command being delivered is not proof that it was executed. Mission completion must use defined outcome evidence.

## 7. Autonomy and control domain

| Entity | Meaning | Primary ownership |
|---|---|---|
| Operating Mode | The declared control/autonomy mode for an operation | Mission / autonomy policy |
| Autonomy Policy | Versioned rules governing permitted autonomous actions | Autonomy policy |
| Takeover Request | A request to transfer or prioritize control to an authorized human | Operating-mode / command workflow |
| Emergency Action | A defined response triggered by an emergency condition | Safety and command workflow |
| Model Version | An identified model artifact with evaluation and deployment metadata | AI/model governance |
| Decision Proposal | An AI or optimization output awaiting policy and safety checks | AI/planning component |

AI decision proposals are not authoritative commands.

## 8. Ownership and identity rules

- Persistent entities must have stable identifiers.
- State changes must include the authoritative actor or service and relevant timestamps.
- Time-bounded records must define timezone and validity semantics.
- Spatial records must define coordinate reference and altitude conventions where relevant.
- Events must identify the entity, event type, schema version, occurrence time, and correlation context.
- Derived records must identify their source and freshness where the distinction affects correctness.
- Cross-service references must use published contracts rather than implicit database relationships.

## 9. Detailed model references

Detailed schemas and relationship constraints belong in:
- `03-data/domain-data-model.md`
- `03-data/logical-data-model.md`
- `03-data/physical-data-model.md`
- Relevant documents under `05-domain-specific/`
- `state-machine-catalog.md`
- `event-catalog.md`

This catalog should change whenever a new canonical entity is introduced, renamed, split, merged, or assigned to a different authoritative owner.
