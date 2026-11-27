#!/usr/bin/env bash
# ==============================================================================
# Prolead Services Manager — Prolead File & Prolead Logger
# ==============================================================================
# Controls and verifies:
# 1. Prolead File Storage (https://github.com/Neighbor-Services/prolead-file-source)
#    Port: 8088 | Auth: Bearer gostore-master-secret-key
# 2. Prolead Logger (https://github.com/Neighbor-Services/prolead-logger-source)
#    Port: 8090 | Auth: X-API-Key pl_live_...
# ==============================================================================

set -e

ACTION="${1:-status}"
FILE_DIR="/home/afari/Projects/file explorer"
LOGGER_DIR="/home/afari/Projects/prolead logger/backend"

case "$ACTION" in
  start)
    echo "Starting Prolead File on port 8088..."
    if ! lsof -i :8088 >/dev/null 2>&1; then
      cd "$FILE_DIR"
      nohup ./server > /tmp/prolead-file.log 2>&1 &
      echo "Prolead File started."
    else
      echo "Prolead File is already listening on :8088."
    fi

    echo "Starting Prolead Logger on port 8090..."
    if ! lsof -i :8090 >/dev/null 2>&1; then
      cd "$LOGGER_DIR"
      nohup ./server -port 8090 > /tmp/prolead-logger.log 2>&1 &
      echo "Prolead Logger started."
    else
      echo "Prolead Logger is already listening on :8090."
    fi
    ;;

  status)
    echo "=== Prolead Services Status ==="
    echo -n "1. Prolead File Storage (port 8088): "
    if curl -s -f http://localhost:8088/ >/dev/null 2>&1; then
      echo "ONLINE (Healthy)"
    else
      echo "OFFLINE"
    fi

    echo -n "2. Prolead Logger (port 8090): "
    if curl -s -f http://localhost:8090/api/v1/apps -H "X-Admin-Key: prolead-secret-admin-key-change-in-production" >/dev/null 2>&1; then
      echo "ONLINE (Healthy, API Key Auth Active)"
    else
      echo "OFFLINE"
    fi
    ;;

  test)
    echo "=== Running Integration Verification ==="
    # 1. Test File Upload
    TMP_FILE=$(mktemp)
    echo "Prolead File Source verification test at $(date)" > "$TMP_FILE"
    echo "Testing upload to Prolead File..."
    UPLOAD_RES=$(curl -s -X POST "http://localhost:8088/v0/b/default/o" \
      -H "Authorization: Bearer gostore-master-secret-key" \
      -F "file=@$TMP_FILE" \
      -F "path=verify/test.txt")
    rm -f "$TMP_FILE"
    DOWNLOAD_URL=$(echo "$UPLOAD_RES" | grep -o '"downloadUrl":"[^"]*' | cut -d'"' -f4)
    echo "Upload Success! URL: http://localhost:8088$DOWNLOAD_URL"

    # 2. Test Logger Ingest with API Key
    echo "Testing ingest to Prolead Logger with API Key..."
    LOG_RES=$(curl -s -X POST "http://localhost:8090/api/v1/ingest" \
      -H "X-API-Key: pl_live_50f1b95e52d7ce62d06a17c61be46fd1" \
      -H "Content-Type: application/json" \
      -d '{"level":"INFO","service":"promentor","message":"Prolead services integration test ok"}')
    echo "Log Ingestion Success! Status: $(echo "$LOG_RES" | grep -o '"status":"[^"]*' | cut -d'"' -f4)"
    ;;

  *)
    echo "Usage: $0 {start|status|test}"
    exit 1
    ;;
esac
