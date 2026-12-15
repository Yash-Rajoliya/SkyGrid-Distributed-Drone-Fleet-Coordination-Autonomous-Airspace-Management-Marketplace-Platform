
# Software Supply Chain Security

## 1. Overview

Software Supply Chain Security protects the software lifecycle from source-code development through dependency resolution, building, artifact publication, deployment, and runtime operation.

The platform uses multiple languages and delivery technologies, including Go, Python, TypeScript, container images, Kubernetes manifests, and Terraform.

## 2. Objectives

- Reduce dependency compromise risk.
- Protect source repositories.
- Secure CI/CD pipelines.
- Verify build artifact integrity.
- Track software provenance.
- Detect malicious or vulnerable components.
- Prevent unauthorized deployments.

## 3. Supply Chain Components

The software supply chain includes:

- Source repositories.
- Developer workstations.
- Third-party dependencies.
- Package registries.
- Build runners.
- Build tools.
- Container base images.
- Artifact registries.
- Infrastructure-as-code modules.
- Deployment pipelines.
- Runtime images and packages.

## 4. Source Control Security

Controls include:

- Protected branches.
- Required code review.
- Restricted repository administration.
- Multi-factor authentication.
- Signed commits or tags where required.
- Secret scanning.
- Branch protection.
- Review of privileged workflow changes.

Production code should not be deployed directly from unreviewed branches.

## 5. Dependency Management

Dependencies should be:

- Explicitly declared.
- Version-controlled.
- Locked where supported.
- Retrieved from approved registries.
- Scanned for known vulnerabilities.
- Reviewed for license and provenance concerns.

Unnecessary dependencies should be removed.

## 6. Build Pipeline Security

Build pipelines should:

- Use isolated runners.
- Restrict pipeline permissions.
- Use short-lived workload credentials.
- Avoid exposing production secrets to untrusted jobs.
- Pin critical build actions and tools.
- Validate build inputs.
- Preserve build logs and provenance.
- Separate build and deployment permissions.

## 7. Artifact Integrity

Production artifacts should be traceable to approved source revisions and build workflows.

Controls may include:

- Artifact digests.
- Signed container images.
- Software Bills of Materials.
- Build provenance attestations.
- Registry access control.
- Deployment admission verification.

## 8. Software Bill of Materials

Generate an SBOM for applicable release artifacts.

An SBOM should identify:

- Component name.
- Version.
- Supplier or origin.
- Dependency relationships.
- License information where available.
- Package identifiers.

SBOMs should be associated with the artifact digest and release.

## 9. Container Security

Container images should:

- Use approved base images.
- Be scanned for vulnerabilities.
- Avoid unnecessary packages.
- Run as non-root where practical.
- Use read-only filesystems where feasible.
- Drop unnecessary Linux capabilities.
- Avoid embedded credentials.
- Be rebuilt when critical base-image updates are required.

## 10. Infrastructure-as-Code Security

Terraform, Kubernetes manifests, and deployment configuration should be checked for:

- Public exposure.
- Excessive permissions.
- Unencrypted storage.
- Insecure network rules.
- Secret leakage.
- Missing resource restrictions.
- Policy violations.

## 11. Deployment Verification

Before production deployment, verify:

- Artifact provenance.
- Artifact signature where required.
- Vulnerability policy.
- Deployment approval.
- Configuration integrity.
- Environment authorization.
- Rollback readiness.

## 12. Compromised Dependency Response

If a dependency is suspected of compromise:

1. Identify affected packages and versions.
2. Identify dependent services and releases.
3. Block or quarantine affected artifacts.
4. Assess exposure and execution history.
5. Replace or remove the dependency.
6. Rebuild affected artifacts.
7. Validate provenance and deployment integrity.
8. Preserve evidence.
9. Document remediation.

## 13. Observability

Track:

- Vulnerable dependency count.
- Untrusted package sources.
- Build failures.
- Artifact signature failures.
- SBOM generation failures.
- Deployment policy violations.
- Secret scanning findings.

## 14. Testing

- Dependency scanning.
- Secret scanning.
- SAST.
- Container image scanning.
- IaC scanning.
- SBOM validation.
- Artifact signature verification.
- Build provenance verification.
- CI/CD permission tests.

## 15. Design Principles

- Source and build workflows are protected.
- Dependencies are traceable.
- Artifacts have verifiable provenance.
- Deployment verifies approved artifacts.
- CI/CD permissions are least-privilege.
- Supply-chain incidents have a defined response.
