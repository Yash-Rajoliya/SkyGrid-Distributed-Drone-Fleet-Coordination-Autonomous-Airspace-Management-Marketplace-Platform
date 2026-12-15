# Secrets in Deployment

## 1. Purpose

Protect credentials, keys and sensitive configuration across build, deployment and runtime.

## 2. Secret Classes

Examples include database credentials, broker credentials, API tokens, TLS private keys, service credentials and command-signing keys. Classify each secret by owner, permitted use, rotation requirements and impact of compromise.

## 3. Storage and Distribution

Use an approved managed secret store and cloud key-management services. Prefer short-lived credentials and workload identity where supported. Deliver secrets only to workloads that require them.

## 4. Build-Time Protection

Do not embed secrets in source code, Docker build arguments, container layers, test fixtures, logs or build artifacts. Use secret-scanning checks and restrict access to build infrastructure.

## 5. Runtime Access

Apply least privilege and environment isolation. Restrict who can read or modify secret references. Avoid broad permissions that allow a compromised service to retrieve unrelated secrets.

## 6. Command-Signing Keys

Command-signing keys require stricter controls than ordinary application credentials. Use a dedicated key-management design, narrow signing permissions, audit records and explicit key lifecycle procedures. Application workloads must not be able to bypass command authorization simply because they can invoke a signing operation.

## 7. Rotation

Document overlap, consumer reload behavior, verification and rollback for key rotation. For compromised credentials, prioritize revocation and containment over uninterrupted compatibility.

## 8. Logging and Diagnostics

Redact secrets from application logs, traces, crash reports and CI output. Error messages should identify the failing dependency without exposing credential material.

## 9. Incident Response

Define procedures to revoke credentials, rotate keys, assess access logs, redeploy affected workloads and verify that obsolete credentials no longer work.

## 10. Verification

Test unauthorized access, rotation, revocation, workload isolation and secret-store unavailability. A deployment should fail safely when a required credential cannot be obtained.