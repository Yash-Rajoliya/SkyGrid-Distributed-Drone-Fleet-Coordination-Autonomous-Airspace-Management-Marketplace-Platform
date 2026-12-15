# Hardware-in-the-Loop Testing

## 1. Purpose

Validate interfaces between platform software and physical or representative flight hardware under controlled, approved conditions.

## 2. Hardware Scope

Depending on the approved test setup, hardware may include flight controllers, telemetry radios, GNSS receivers, sensors, companion computers, power monitors and actuator interfaces.

## 3. Test Bench

A test bench should define:

- Hardware and firmware versions.
- Electrical and mechanical safeguards.
- Network isolation and command routing.
- Simulation and hardware time synchronization.
- Emergency stop or equivalent approved termination mechanism.
- Test operator roles and authorization.
- Instrumentation and evidence capture.
- Safe handling of batteries, motors and moving components.

## 4. Test Classes

- Protocol compatibility.
- Command acceptance and rejection.
- Telemetry units, timing and sequence.
- Communication loss and recovery.
- Sensor faults and inconsistent readings.
- Mode transitions and takeover.
- Emergency handling.
- Firmware and configuration compatibility.

## 5. Physical Safety

Use an approved bench, restrained setup or controlled test facility appropriate to the hazard. Propellers, motors and batteries introduce physical risk. No live-flight test should be inferred from the existence of a hardware-in-the-loop plan.

## 6. Command Control

Use test-only credentials and isolated endpoints. Verify that no bench command can escape to production or another aircraft. Hardware receipts must be correlated with the submitted command and its sequence.

## 7. Evidence

Record wiring/configuration, hardware and firmware versions, test scripts, environment conditions, expected results, observed telemetry and operator sign-off where required.

## 8. Acceptance

HIL results support interface qualification for the tested configuration. They do not prove safety across all hardware revisions, environments or flight conditions.