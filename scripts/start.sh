#!/bin/bash

AGENT_HOME="$(cd "$(dirname "$0")" && pwd)"

# Find binary (dist/ for dev, root for distribution)
if [ -f "$AGENT_HOME/dist/scouter-agent-host" ]; then
    BINARY="$AGENT_HOME/dist/scouter-agent-host"
else
    BINARY="$AGENT_HOME/scouter-agent-host"
fi

LOG_FILE="$AGENT_HOME/logs/agent-startup.log"

# Check if binary exists
if [ ! -f "$BINARY" ]; then
    echo "Binary not found: $BINARY"
    echo "Run 'make build' first."
    exit 1
fi

# Check if already running
PID_FILE=$(ls "$AGENT_HOME"/*.scouter 2>/dev/null | head -1)
if [ -n "$PID_FILE" ]; then
    PID=$(basename "$PID_FILE" .scouter)
    if kill -0 "$PID" 2>/dev/null; then
        echo "Scouter Host Agent is already running (PID: $PID)"
        exit 1
    else
        rm -f "$PID_FILE"
    fi
fi

# Start agent
cd "$AGENT_HOME"
nohup "$BINARY" > "$LOG_FILE" 2>&1 &
AGENT_PID=$!

sleep 1

if kill -0 "$AGENT_PID" 2>/dev/null; then
    echo "Scouter Host Agent started (PID: $AGENT_PID)"
else
    echo "Failed to start Scouter Host Agent. Check $LOG_FILE"
    exit 1
fi
