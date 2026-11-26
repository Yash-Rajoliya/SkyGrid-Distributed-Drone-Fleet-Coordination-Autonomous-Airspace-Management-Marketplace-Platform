
---
name: Security issue
about: Report a suspected vulnerability or security weakness
title: "[SECURITY] "
labels: ["security", "triage"]
assignees: []
---

## Important
Do not disclose exploitable vulnerability details, credentials, private keys, personal information, or sensitive operational data in a public issue.

For suspected exploitable vulnerabilities, follow the repository's private security reporting process described in SECURITY.md. If no private reporting process exists, establish one before accepting public vulnerability reports.

## Summary
Describe the suspected weakness at a high level.

## Affected component
- Service, application, dependency, or infrastructure:
- Version / commit:
- Environment:
- Exposure: [internal / authenticated / public / unknown]

## Potential impact
- [ ] Authentication or authorization bypass
- [ ] Data exposure
- [ ] Integrity or replay risk
- [ ] Denial of service
- [ ] Supply-chain or dependency risk
- [ ] Cloud or infrastructure privilege escalation
- [ ] Flight-command or mission-control integrity
- [ ] Other:

## Reproduction status
- [ ] Confirmed in an isolated test environment
- [ ] Suspected but not confirmed
- [ ] Identified by automated scanning
- [ ] Reported by a third party

Do not test against production systems or real drones without explicit authorization.

## Safe evidence
Provide sanitized scanner output, affected dependency names, and non-sensitive logs. Put exploit details in the approved private reporting channel.

## Mitigation
Describe any known safe mitigation without exposing exploit instructions publicly.

## Remediation and verification
- [ ] Patch or configuration fix
- [ ] Regression test
- [ ] Dependency or container scan
- [ ] Credential rotation, if required
- [ ] Audit and incident review
- [ ] Release and rollback plan

## Disclosure coordination
Describe any applicable disclosure timeline and coordination needs.
