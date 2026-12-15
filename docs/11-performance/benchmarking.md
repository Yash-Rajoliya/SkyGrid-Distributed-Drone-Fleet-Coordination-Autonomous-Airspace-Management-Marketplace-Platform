# Benchmarking

## 1. Purpose

Provide repeatable evidence for performance decisions and capacity estimates.

## 2. Benchmark Types

- Microbenchmarks for algorithms and serialization.
- Component benchmarks for individual services or data stores.
- End-to-end benchmarks for complete workflows.
- Load and stress tests for throughput and saturation.
- Soak tests for sustained behavior.
- Comparative benchmarks for implementation alternatives.
- Recovery benchmarks for backlog drain and failover.

## 3. Reproducibility

Record source revision, dependency versions, container image, runtime settings, hardware, Kubernetes resources, dataset, generator version, seed, warm-up, test duration and concurrency.

A result without this context is not a reliable baseline.

## 4. Measurement Rules

- Separate warm-up from measurement.
- Report sample counts and latency distributions.
- Capture errors, timeouts and rejected work.
- Monitor CPU, memory, network, disk, GC, locks and queues.
- Identify the saturation point instead of reporting only peak throughput.
- Run repeated trials and investigate outliers.
- Distinguish offered load from successfully completed work.

## 5. Fair Comparisons

Keep workload, data, environment and measurement methodology consistent when comparing versions. If the environment changes, identify the change rather than attributing all differences to application code.

## 6. Safety and Isolation

Use synthetic drones or a simulator for command and flight workloads. Benchmark against production-like infrastructure only under an approved test plan. Never send benchmark traffic to real aircraft or live command channels without explicit authorization and controls.

## 7. Reporting

Every benchmark report should include purpose, hypotheses, environment, workload, results, errors, bottleneck analysis, confidence/limitations, decision and follow-up actions.

## 8. Performance Claims

Do not claim that a target throughput or latency has been achieved until reproducible test evidence supports it. Keep projected capacity, benchmark results and production measurements clearly separate.