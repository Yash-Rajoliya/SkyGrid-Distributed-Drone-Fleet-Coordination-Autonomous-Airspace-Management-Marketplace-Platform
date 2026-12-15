
# Data Classification

## 1. Overview

Data Classification defines how platform information is categorized according to sensitivity, business impact, privacy obligations, and security requirements.

Classification determines how data may be accessed, stored, transmitted, retained, and shared.

## 2. Objectives

- Identify sensitive information.
- Apply proportionate security controls.
- Support privacy and compliance obligations.
- Prevent unauthorized disclosure.
- Define handling and retention requirements.
- Enable consistent access-control decisions.

## 3. Classification Levels

| Classification | Description | Examples |
|---|---|---|
| Public | Approved for unrestricted public distribution. | Published product information. |
| Internal | Intended for authorized platform users. | Internal service documentation. |
| Confidential | Sensitive business or operational information. | Mission records, partner agreements, operational reports. |
| Restricted | Highly sensitive information requiring additional controls. | Authentication secrets, private keys, sensitive personal data, security incident evidence. |

The organization must approve the authoritative classification taxonomy.

## 4. Data Categories

Platform data may include:

- User identity information.
- Pilot credentials and certification records.
- Drone registration and device identifiers.
- Fleet and mission information.
- Airspace and route information.
- Telemetry.
- Location information.
- Marketplace transactions.
- Payment references.
- Security and audit records.
- AI-generated recommendations.
- Model and training datasets.

Classification must consider the sensitivity of the actual content, not only its storage location.

## 5. Classification Ownership

Each important data domain should have an assigned data owner.

The owner is responsible for:

- Defining classification.
- Approving access requirements.
- Reviewing sharing rules.
- Defining retention needs.
- Resolving classification questions.
- Approving exceptions.

## 6. Handling Requirements

### Public

- Approved publication.
- Integrity protection where necessary.
- No confidential information.

### Internal

- Authenticated access.
- Approved internal sharing.
- Standard platform security controls.

### Confidential

- Restricted access.
- Encryption in transit and at rest.
- Auditable access.
- Controlled external sharing.

### Restricted

- Strong identity verification.
- Explicit authorization.
- Strong encryption.
- Minimal access.
- Enhanced audit and monitoring.
- Approved handling and retention procedures.

## 7. Metadata

Where practical, data assets should include:

- Classification.
- Data owner.
- Tenant scope.
- Region.
- Source.
- Creation timestamp.
- Retention category.
- Applicable privacy restrictions.

## 8. Derived and Aggregated Data

Derived data does not automatically become less sensitive.

Aggregated, anonymized, or transformed datasets must be assessed for re-identification and inference risks.

## 9. Data Movement

Data exports, cross-region replication, analytics ingestion, and partner sharing must preserve classification and applicable restrictions.

## 10. AI and Machine Learning Data

Training, evaluation, and inference datasets must retain their classification.

Personal information and restricted operational data must not be used for model training without appropriate approval and legal basis.

## 11. Review

Classification should be reviewed when:

- Data use changes.
- New integrations are introduced.
- Privacy requirements change.
- New analytics or AI use cases are proposed.
- A security incident exposes unexpected sensitivity.

## 12. Testing

- Classification metadata validation.
- Access policy tests.
- Data export controls.
- Cross-tenant sharing tests.
- Sensitive-field discovery.
- AI dataset governance tests.

## 13. Design Principles

- Data is classified according to sensitivity.
- Owners are accountable for handling rules.
- Derived data is reassessed.
- Sharing preserves classification.
- Restricted data receives enhanced protection.
