#!/bin/sh
set -e

# Start headless Chrome in the background
# The chromedp/headless-shell image provides /headless-shell/headless-shell
/headless-shell/headless-shell \
    --no-sandbox \
    --disable-gpu \
    --disable-dev-shm-usage \
    --remote-debugging-address=0.0.0.0 \
    --remote-debugging-port=9222 \
    &

# Wait for Chrome to be ready
echo "Waiting for Chrome to start..."
for i in $(seq 1 30); do
    if wget -q -O /dev/null http://localhost:9222/json/version 2>/dev/null; then
        echo "Chrome is ready"
        break
    fi
    if [ "$i" -eq 30 ]; then
        echo "Chrome failed to start within 30 seconds"
        exit 1
    fi
    sleep 1
done

# Run the application
exec ./trainingpeaks-mcp "$@"
