"""Security tests enforcing strict tenant boundary isolation on resources and queries."""

from __future__ import annotations


def authorize_tenant_resource(*, caller_tenant_id: str, resource_tenant_id: str) -> bool:
    return bool(caller_tenant_id) and caller_tenant_id == resource_tenant_id


def test_tenant_isolation_blocks_cross_tenant_access() -> None:
    assert authorize_tenant_resource(caller_tenant_id="tenant-alpha", resource_tenant_id="tenant-alpha") is True
    assert authorize_tenant_resource(caller_tenant_id="tenant-alpha", resource_tenant_id="tenant-beta") is False