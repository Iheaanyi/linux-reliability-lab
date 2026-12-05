# Pulse Reliability Lab — Runbook

## 1. Alert: `CRITICAL` — Health check failed on `app-node`
1. Check poller alerts and recent metrics on `obs-node`:
   `tail -n 20 /var/log/pulse-monitor/alerts.log`
2. SSH into `app-node` (`10.97.0.135`) and inspect service state and logs:
   `systemctl status pulse-api.service --no-pager`
   `journalctl -u pulse-api.service -n 30 --no-pager`
3. If stopped or stuck, restart and verify local health:
   `sudo systemctl restart pulse-api.service && curl -fsS http://127.0.0.1:8080/health`

## 2. Alert: `WARNING` — Elevated memory buffer (`pulse_leaked_mb >= 150`)
1. Inspect current metrics and cgroup memory usage on `app-node`:
   `curl -s http://127.0.0.1:8080/metrics`
   `systemctl show pulse-api.service -p MemoryCurrent,MemoryHigh,MemoryMax,NRestarts`
2. Check if `MemoryMax` (`250M`) triggered an OOM restart or if the service needs a clean restart to release test buffers:
   `sudo systemctl restart pulse-api.service`
