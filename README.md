# Multipass Linux Reliability & Observability Lab

A two-node Ubuntu lab built on Multipass to practice Linux systems administration, `systemd` resource guardrails, health/metrics polling, alert logging, and incident runbooks within an 8 GB RAM / 256 GB SSD laptop budget.

## Architecture

| Node | Role | Specs | Key Components |
| :--- | :--- | :--- | :--- |
| `app-node` (`10.97.0.135`) | Workload & Guardrails | 2 vCPU, 2 GB RAM, 15 GB Disk | Go `pulse-api` service (`/health`, `/metrics`, `/stress/memory`) managed by `systemd` (`MemoryHigh=200M`, `MemoryMax=250M`, `CPUQuota=35%`) |
| `obs-node` (`10.97.0.85`) | Monitoring & Alerting | 1 vCPU, 2 GB RAM, 15 GB Disk | `systemd` timer polling `app-node` every 10s, recording metric snapshots, state transitions, and threshold alerts |

## Repository Structure

```text
linux-reliability-lab/
├── cloud-init/
│   └── base-node.yaml          # First-boot user creation, SSH key setup, and SSH hardening
├── main.go                     # Lightweight Go HTTP service exposing /health, /metrics, and /stress/memory
├── systemd/
│   ├── pulse-api.service       # Hardened systemd unit with restart policy and cgroup limits
│   ├── pulse-monitor.service   # Oneshot poller service on obs-node
│   └── pulse-monitor.timer     # 10-second polling schedule
├── scripts/
│   └── monitor.sh              # Health/metrics poller with state tracking and memory threshold alerts
└── docs/
    └── runbook.md              # On-call triage steps for service downtime and memory pressure
