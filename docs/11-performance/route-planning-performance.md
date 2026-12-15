# Spatial Query Performance

## 1. Purpose

Define how to optimize geographic and four-dimensional feasibility queries without weakening airspace or separation rules.

## 2. Query Classes

- Point-in-zone checks.
- Route-versus-restricted-area intersection.
- Corridor membership.
- Candidate corridor and landing-site search.
- Time-windowed reservation overlap.
- Nearby resource discovery.
- Predicted trajectory conflict checks.

Spatial proximity alone does not establish operational compatibility. Altitude, time, jurisdiction, geometry version and policy constraints may also apply.

## 3. PostGIS Strategy

Use an appropriate spatial reference system, validated geometries and indexes suitable for the query operators. Apply indexed bounding-box filtering to reduce candidates, followed by exact predicates where required.

Use spatial joins carefully and inspect actual query plans. Simplified geometry may help discovery but must not replace authoritative geometry for final safety decisions.

## 4. Geometry Complexity

Bound vertex counts, route segment counts and query complexity. Validate and normalize incoming geometries. Treat invalid or unsupported geometry as a validation failure rather than silently repairing it in a way that changes meaning.

## 5. Time and Altitude

Spatial-only filtering is insufficient for four-dimensional conflicts. Narrow candidates by relevant time interval and altitude band where the data model supports it, then apply the approved conflict algorithm.

## 6. Cache Use

Cache candidate sets or discovery results only when the key includes relevant region, time bucket, policy/geometry version and other material dimensions. Cache entries require expiry and invalidation rules.

Cached results cannot authorize a mission or command. Final evaluation must verify current authoritative versions.

## 7. Benchmark Dataset

Include dense urban zones, overlapping restrictions, corridor intersections, boundary cases, invalid geometry, large route waypoint counts and temporal overlap cases.

## 8. Safety Requirement

Optimization must preserve the semantics of required safety checks. Any faster approximation must be proven conservative for its intended role and followed by the authoritative final validation where required.