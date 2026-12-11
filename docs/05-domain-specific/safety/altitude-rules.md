# Altitude Rules

## 1. Purpose

Altitude Rules validate vertical route profiles and ensure that planning and command execution use consistent altitude references and approved vertical limits.

## 2. Altitude Representation

Every altitude value must identify its unit and reference, such as a defined vertical datum or a specifically supported relative reference. Values using incompatible references must not be compared directly.

## 3. Rule Inputs

- Mission and vehicle operating limits.
- Route altitude profile.
- Airspace vertical boundaries.
- Corridor-specific limits.
- Terrain or obstacle elevation where applicable.
- Weather and vehicle performance constraints.
- Jurisdiction-specific policy.
- Measurement and prediction uncertainty.

## 4. Validation Process

1. Normalize altitude units and reference datums.
2. Validate the route's vertical profile and transitions.
3. Resolve applicable airspace and corridor limits.
4. Evaluate the trajectory over time.
5. Check climb, descent, and vehicle capability constraints.
6. Apply required uncertainty and boundary margins.
7. Reject or mark indeterminate any candidate that cannot be verified.
8. Bind the decision to the route and policy versions.

## 5. Vertical Transitions

A valid start and end altitude do not prove that the intermediate climb or descent is valid. Evaluate the entire transition, including time-dependent restrictions and predicted traffic.

## 6. Sensor and Datum Uncertainty

Reported altitude may differ from the reference used by an airspace dataset. Apply validated transformations and account for sensor quality. If uncertainty exceeds the permitted envelope, follow the relevant safety policy.

## 7. Reassessment

Reevaluate after route changes, relevant sensor changes, airspace updates, or detection of a vertical deviation.

## 8. Testing

Test unit conversion, datum conversion, boundary equality, vertical transitions, sensor uncertainty, missing altitude data, and conflicting regional definitions.