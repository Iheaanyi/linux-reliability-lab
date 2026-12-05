#!/usr/bin/env bash
set -u

TARGET_IP="${1:-10.97.0.135}"
TARGET_PORT="${2:-8080}"
BASE_URL="http://${TARGET_IP}:${TARGET_PORT}"

STATE_DIR="/opt/pulse-monitor/state"
LOG_FILE="/var/log/pulse-monitor/events.log"
METRICS_LOG="/var/log/pulse-monitor/metrics.log"
ALERT_LOG="/var/log/pulse-monitor/alerts.log"

mkdir -p "$STATE_DIR"
STATE_FILE="${STATE_DIR}/status_${TARGET_IP}.state"
TS=$(date -u +"%Y-%m-%dT%H:%M:%SZ")

emit_alert() {
  local severity="$1"
  local message="$2"
  echo "${TS} [${severity}] target=${TARGET_IP}:${TARGET_PORT} ${message}" | tee -a "$ALERT_LOG" "$LOG_FILE"
}

# 1. Check /health endpoint with timeout
HEALTH_JSON=$(curl -fsS --max-time 3 "${BASE_URL}/health" 2>/dev/null)
HEALTH_EXIT=$?

if [ "$HEALTH_EXIT" -ne 0 ]; then
  PREV_STATE=$(cat "$STATE_FILE" 2>/dev/null || echo "UNKNOWN")
  echo "DOWN" > "$STATE_FILE"
  if [ "$PREV_STATE" != "DOWN" ]; then
    emit_alert "CRITICAL" "Health check failed (curl exit=${HEALTH_EXIT}). Service appears down or unreachable."
  else
    echo "${TS} [INFO] target=${TARGET_IP}:${TARGET_PORT} Still DOWN." >> "$LOG_FILE"
  fi
  exit 0
fi

# 2. Fetch /metrics endpoint
METRICS_RAW=$(curl -fsS --max-time 3 "${BASE_URL}/metrics" 2>/dev/null)
if [ -z "$METRICS_RAW" ]; then
  emit_alert "WARNING" "Health returned 200 OK, but /metrics returned empty output."
  exit 0
fi

REQ_TOTAL=$(echo "$METRICS_RAW" | awk '/^pulse_requests_total / {print $2}')
UPTIME_SEC=$(echo "$METRICS_RAW" | awk '/^pulse_uptime_seconds / {print $2}')
LEAKED_MB=$(echo "$METRICS_RAW" | awk '/^pulse_leaked_mb / {print $2}')

# Record clean metric snapshot
echo "${TS} target=${TARGET_IP}:${TARGET_PORT} requests=${REQ_TOTAL:-0} uptime_sec=${UPTIME_SEC:-0} leaked_mb=${LEAKED_MB:-0}" >> "$METRICS_LOG"

# 3. Check state transitions (recovery detection)
PREV_STATE=$(cat "$STATE_FILE" 2>/dev/null || echo "UNKNOWN")
echo "UP" > "$STATE_FILE"

if [ "$PREV_STATE" = "DOWN" ]; then
  emit_alert "RECOVERY" "Service recovered and /health is responding (uptime_sec=${UPTIME_SEC:-0})."
fi

# 4. Threshold alert on simulated memory allocation
if [ "${LEAKED_MB:-0}" -ge 150 ]; then
  emit_alert "WARNING" "Elevated memory buffer detected: leaked_mb=${LEAKED_MB}MB (threshold >= 150MB)."
fi
EOF


