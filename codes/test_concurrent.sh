#!/bin/bash

# Configuration
ADDR="http://127.0.0.1:9009"
URL="$ADDR/api/download/stream?path=btc_large.csv"
STATS_URL="$ADDR/api/memstats"
CONCURRENT_USERS=15
TOTAL_REQUESTS=75

echo "=== 1. Baseline Memory Stats ==="
curl -s "$STATS_URL"
echo ""

echo "=== 2. Starting $TOTAL_REQUESTS requests with concurrency of $CONCURRENT_USERS ==="

# Run curl requests in parallel using xargs -P
seq $TOTAL_REQUESTS | xargs -I {} -P $CONCURRENT_USERS bash -c '
  res=$(curl -s -o /dev/null -w "%{http_code} %{size_download} %{time_total}" "$1")
  read -r code bytes time <<< "$res"
  mb=$(awk -v b="$bytes" "BEGIN {printf \"%.2f\", b/1024/1024}")
  echo "Request $2 completed: HTTP $code | Size: ${mb} MB | Time: ${time}s"
' _ "$URL" {}


# Wait for background sampler to finish
# wait $SAMPLER_PID 2>/dev/null
sleep 0.5
echo ""

echo "=== 3. Post-Test Memory Stats ==="
curl -s "$STATS_URL"
