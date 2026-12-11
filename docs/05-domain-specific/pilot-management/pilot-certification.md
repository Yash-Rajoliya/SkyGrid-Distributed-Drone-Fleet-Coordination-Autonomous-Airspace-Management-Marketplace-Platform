# Pilot Certification

## 1. Purpose

Pilot Certification records qualifications and evidence needed to determine whether a pilot is eligible for a defined operational duty.

## 2. Certification Record

A record includes:
- Credential ID and pilot ID.
- Issuing authority and credential type.
- Scope, class, endorsements, and limitations.
- Issue date and expiry date, if applicable.
- Verification status and verification source.
- Evidence reference and integrity metadata.
- Revocation or suspension status.
- Last verification time and record version.

## 3. Verification States

Suggested states are `PENDING_VERIFICATION`, `VERIFIED`, `REJECTED`, `EXPIRED`, `SUSPENDED`, and `REVOKED`. The implementation must define transition rules and distinguish an expired credential from one whose status cannot currently be verified.

## 4. Verification Workflow

1. Authenticate the requesting actor.
2. Validate the credential schema and issuer metadata.
3. Verify the credential through an approved source or review process.
4. Check authenticity, scope, validity interval, and restrictions.
5. Persist evidence references and the verification outcome.
6. Publish the versioned certification event.
7. Recompute affected pilot eligibility.

## 5. Expiry and Revocation

Expiry must be evaluated against the requested operation time, not only the current time. Revocation and suspension events must invalidate dependent eligibility projections within the documented propagation objective. If the authoritative status is unavailable, apply the operation's fail-closed policy.

## 6. Audit and Privacy

Restrict access to credential evidence and retain only required information. Record who verified, changed, or accessed a sensitive certification record.

## 7. Acceptance Tests

Test expiry boundaries, issuer unavailability, revoked credentials, conflicting evidence, duplicate updates, and delayed revocation events.

## 8. Related Documents

- `pilot-management.md`
- `pilot-authorization.md`
- `pilot-assignment.md`