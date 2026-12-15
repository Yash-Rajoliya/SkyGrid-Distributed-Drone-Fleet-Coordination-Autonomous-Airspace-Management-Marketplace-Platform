# Infrastructure as Code

## 1. Purpose

Make infrastructure changes reviewable, repeatable, testable and auditable.

## 2. Standard

Terraform is the preferred baseline for cloud resource provisioning. Kubernetes manifests, Helm charts or another approved deployment mechanism may manage application resources. Tool choices must be version-pinned and documented.

## 3. Repository Organization

Organize reusable modules, environment-specific composition, backend configuration, policy checks and deployment instructions. Keep module interfaces explicit and avoid a single unreviewable configuration that mixes all environments.

## 4. State Management

Store Terraform state in a protected remote backend with encryption, access control, versioning and state-locking support. Never commit production state files or sensitive state output to source control.

## 5. Change Workflow

1. Format and validate configuration.
2. Run static and policy checks.
3. Generate a plan against the intended environment.
4. Review resource creation, replacement, deletion and access changes.
5. Obtain required approval.
6. Apply using a restricted deployment identity.
7. Verify actual resources and application behavior.
8. Record the result and any drift.

## 6. Drift and Imports

Detect drift through scheduled or event-driven checks. Do not automatically overwrite unexplained changes in production. Import existing resources only through a reviewed ownership and state-reconciliation process.

## 7. Module Safety

Version modules, test upgrades and document breaking changes. Use least-privilege IAM, encryption defaults, restricted network exposure and explicit deletion protection for critical resources.

## 8. Secrets

Sensitive values should be retrieved from an approved secret-management system. Marking a Terraform value as sensitive limits display but does not guarantee that the value is absent from state.

## 9. Testing

Use formatting, validation, policy-as-code, plan inspection and isolated environment tests. Test destructive changes and recovery paths before applying them to production.

## 10. Governance

Require code review for production infrastructure changes and retain plans, approvals, execution identity, commit revision and post-change verification evidence.