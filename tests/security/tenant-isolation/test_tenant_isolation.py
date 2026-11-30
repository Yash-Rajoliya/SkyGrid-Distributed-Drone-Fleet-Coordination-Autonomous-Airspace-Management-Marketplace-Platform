"""Security tests enforcing strict tenant isolation across resources, queries, and cross-tenant reads."""

from __future__ import annotations


def authorize_tenant_resource(
    *,
    caller_tenant_id: str,
    resource_tenant_id: str,
    is_global_admin: bool = False,
) -> bool:
    if not caller_tenant_id.strip() or not resource_tenant_id.strip():
        return False
    if is_global_admin:
        return False
    return caller_tenant_id == resource_tenant_id


def filter_tenant_records(caller_tenant_id: str, records: list[dict[str, str]]) -> list[dict[str, str]]:
    if not caller_tenant_id.strip():
        return []
    return [rec for rec in records if rec.get("tenant_id") == caller_tenant_id]


def test_tenant_isolation_blocks_cross_tenant_access_and_filters_queries() -> None:
    assert authorize_tenant_resource(caller_tenant_id="tenant-alpha", resource_tenant_id="tenant-alpha") is True
    assert authorize_tenant_resource(caller_tenant_id="tenant-alpha", resource_tenant_id="tenant-beta") is False
    assert (
        authorize_tenant_resource(
            caller_tenant_id="tenant-alpha",
            resource_tenant_id="tenant-beta",
            is_global_admin=True,
        )
        is False
    )
    assert authorize_tenant_resource(caller_tenant_id="", resource_tenant_id="tenant-alpha") is False

    records = [
        {"id": "m-1", "tenant_id": "tenant-alpha"},
        {"id": "m-2", "tenant_id": "tenant-beta"},
        {"id": "m-3", "tenant_id": "tenant-alpha"},
    ]
    visible = filter_tenant_records("tenant-alpha", records)
    assert [r["id"] for r in visible] == ["m-1", "m-3"]