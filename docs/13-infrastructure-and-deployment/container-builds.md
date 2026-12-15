# Container Builds

## 1. Purpose

Standardize secure, reproducible and diagnosable container images for platform services.

## 2. Build Requirements

- Use maintained base images and pin versions or digests where appropriate.
- Prefer multi-stage builds.
- Run as a non-root user when compatible.
- Include only runtime dependencies.
- Exclude credentials, local artifacts and unnecessary files.
- Use explicit health and shutdown behavior.
- Publish software bill of materials and vulnerability results where supported.

## 3. Reproducibility

Record source revision, build tool versions, base image, dependency lockfiles and build configuration. Aim for reproducible builds and investigate unexpected artifact differences.

## 4. Image Identity

Deploy immutable image references, preferably by digest. Avoid mutable tags as the sole identity for a production release.

## 5. Supply-Chain Security

Scan source dependencies and images, sign artifacts where supported, and verify provenance and policy before deployment. Establish remediation rules based on severity, exploitability and operational risk.

## 6. Language-Specific Builds

For Go services, produce minimal runtime images where practical. For Python services, lock dependencies, minimize native packages and validate runtime compatibility. For frontend applications, separate build dependencies from static serving artifacts.

## 7. Runtime Controls

Use read-only filesystems where feasible, drop unnecessary Linux capabilities, configure resource requests and limits, and avoid privileged containers unless a reviewed requirement exists.

## 8. Build Validation

Run unit tests, static analysis, dependency scanning and image checks before publication. Test the built image rather than relying only on local development execution.

## 9. Release Integrity

Promote the same verified image through environments. If an image is rebuilt, rerun the required checks and assign it a distinct artifact identity.

## 10. Incident Handling

Retain sufficient metadata to identify the source revision and dependencies of a deployed image. Support rapid identification and rollback of a vulnerable artifact.