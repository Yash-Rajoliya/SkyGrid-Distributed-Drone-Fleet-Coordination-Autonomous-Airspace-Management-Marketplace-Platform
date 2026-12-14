
# Pagination and Filtering

## 1. Overview

Pagination and Filtering define how API consumers retrieve large collections of platform resources without overloading services or transferring unnecessary data.

The conventions apply to REST collection endpoints and GraphQL connection-based queries.

## 2. Objectives

- Bound response sizes.
- Reduce database and network load.
- Support efficient navigation.
- Provide consistent filtering.
- Enable stable sorting.
- Preserve tenant and regional isolation.
- Prevent expensive collection queries.

## 3. Pagination Strategies

The platform supports two primary pagination approaches.

### 3.1 Offset Pagination

Example:

`GET /api/v1/missions?limit=50&offset=100`

Suitable for smaller collections and use cases where approximate positional navigation is acceptable.

Limitations:

- Large offsets can become expensive.
- Concurrent inserts and deletes may shift results.
- Pages may contain duplicates or omissions during changing datasets.

### 3.2 Cursor Pagination

Example:

`GET /api/v1/missions?limit=50&cursor=eyJpZCI6...`

Recommended for large, frequently changing collections.

Cursors should be opaque, validated, and bound to the relevant query and authorization scope.

## 4. Response Structure

Example:

```json
{
  "data": [
    {
      "missionId": "mission-123",
      "status": "ACTIVE"
    }
  ],
  "pagination": {
    "limit": 50,
    "nextCursor": "opaque-cursor-value",
    "hasMore": true
  }
}
```

The exact response structure may vary by API version but must be documented consistently.

## 5. Default and Maximum Limits

Every collection endpoint must define:

- Default page size.
- Maximum page size.
- Maximum query execution time.
- Supported pagination method.
- Ordering guarantees.

Maximum values should be configured according to service capacity and query cost.

Clients must not be allowed to request unbounded collection responses.

## 6. Filtering

Use explicit query parameters.

Example:

`GET /api/v1/missions?status=ACTIVE&regionId=region-1`

Supported filters should be documented by endpoint.

Common filter dimensions include:

- Resource status.
- Region.
- Fleet.
- Mission type.
- Creation time.
- Update time.
- Resource owner.

Filtering must always be applied within the caller's authorized data scope.

## 7. Time Filters

Use UTC timestamps with explicit ISO 8601 formatting.

Example:

`GET /api/v1/missions?createdAfter=2026-12-01T00:00:00Z`

Document whether time ranges are inclusive or exclusive.

Prefer half-open intervals where appropriate:

`[startTime, endTime)`

## 8. Sorting

Use an explicit sort parameter.

Example:

`GET /api/v1/missions?sort=createdAt:desc`

Supported fields and directions must be documented.

Sorting must include a stable tie-breaker, typically a unique resource identifier, to reduce pagination instability.

## 9. Cursor Integrity

Cursors should encode or reference:

- Last observed sort values.
- Unique tie-breaker.
- Query fingerprint.
- Relevant filter context.
- Expiration metadata, where applicable.

Clients must treat cursors as opaque tokens.

Cursors must not grant access beyond the caller's authorization scope.

## 10. Consistency

Pagination over changing data may not represent a single immutable snapshot unless the API explicitly provides snapshot semantics.

The API documentation must describe the consistency guarantees.

For audit-sensitive exports, use a dedicated export or snapshot workflow rather than assuming normal pagination provides a consistent historical view.

## 11. GraphQL Connections

GraphQL collection fields should use cursor-based connections where appropriate.

Common arguments include:

- `first`
- `after`
- `last`
- `before`

Avoid combining incompatible pagination arguments unless explicitly supported.

## 12. Performance

Use:

- Indexed filter fields.
- Bounded page sizes.
- Query execution limits.
- Efficient cursor predicates.
- Database query plans.
- Request cost controls.

Expensive filtering and sorting combinations may require explicit restrictions.

## 13. Observability

Track:

- Page size distribution.
- Pagination requests.
- Query latency.
- Large offset usage.
- Invalid cursor count.
- Filter usage.
- Query timeout rate.

## 14. Testing

- Default and maximum page size tests.
- Cursor integrity tests.
- Concurrent insert/delete tests.
- Stable sorting tests.
- Tenant isolation tests.
- Filter validation tests.
- Large collection performance tests.

## 15. Design Principles

- Collection responses are bounded.
- Cursor pagination is preferred for large dynamic datasets.
- Filters are explicit and validated.
- Sorting is deterministic.
- Authorization applies before data exposure.
- Snapshot consistency is never implied without an explicit guarantee.
