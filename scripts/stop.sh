#!/bin/bash

AGENT_HOME="$(cd "$(dirname "$0")" && pwd)"

PID_FILE=$(ls "$AGENT_HOME"/*.scouter 2>/dev/null | head -1)

if [ -z "$PID_FILE" ]; then
    echo "Scouter Host Agent is not running (no .scouter PID file found)"
    exit 0
fi

PID=$(basename "$PID_FILE" .scouter)

echo "Stopping Scouter Host Agent (PID: $PID)..."
rm -f "$PID_FILE"

# Wait for graceful shutdown
for i in $(seq 1 10); do
    if ! kill -0 "$PID" 2>/dev/null; then
        echo "Scouter Host Agent stopped."
        exit 0
    fi
    sleep 1
done

# Force kill if still running
echo "Graceful shutdown timed out. Force killing..."
kill -9 "$PID" 2>/dev/null
echo "Scouter Host Agent killed."
