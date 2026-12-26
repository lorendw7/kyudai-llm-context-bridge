#!/bin/bash
#PJM -L rscgrp=b-batch
#PJM -L node=1
#PJM -L elapse=0:30:00
#PJM -j
#PJM -N s3_4a_policies
# S3-4a for Genkai Node Group B: compare the context policies on the synthetic
# deadline cases with the two models chosen in S2-1, through the real bridge.
# A single development observation, not an evaluation.
# Needs $HOME/llm-bridge from s2_1_fetch.sh, and bridge, s3_4a_policies.py and
# s3_4a_cases.json in $HOME/llm-bridge/s3_4a. Downloads nothing. Build with:
#   GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o bridge ./cmd/bridge
# and submit with:
#   pjsub s3_4a_policies.sh
# It takes a whole node for the short-job priority but uses one GPU.
# Everything listens on loopback only and stops with the job. The detailed
# record is written to $HOME/llm-bridge/s3_4a/results; the text is synthetic,
# but keep the output out of the repository because it may name paths.

set -u
export PYTHONIOENCODING=utf-8
ROOT="$HOME/llm-bridge"
S34A="$ROOT/s3_4a"
OLLAMA="$ROOT/ollama-0.40.25/bin/ollama"
CONTEXT_TOKENS=8192
started=$(date +%s)

section() { printf '\n===== %s =====\n' "$1"; }

for f in "$OLLAMA" "$S34A/bridge" "$S34A/s3_4a_policies.py" "$S34A/s3_4a_cases.json"; do
  [ -f "$f" ] || { echo "ERROR: $f not found"; exit 1; }
done
chmod u+x "$S34A/bridge"
mkdir -p "$S34A/results"
result="$S34A/results/s3_4a_${PJM_JOBID:-manual}_$(date -u +%Y%m%dT%H%M%SZ).jsonl"

section "start Ollama"
date -u +%Y-%m-%dT%H:%M:%SZ
export CUDA_VISIBLE_DEVICES=0
port="$(python3 -c 'import socket
s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])')"
export OLLAMA_HOST="127.0.0.1:$port"
export OLLAMA_MODELS="$ROOT/models"
export OLLAMA_CONTEXT_LENGTH="$CONTEXT_TOKENS"
export OLLAMA_MAX_LOADED_MODELS=2
export OLLAMA_KEEP_ALIVE=30m
log="$(mktemp)"
"$OLLAMA" serve > "$log" 2>&1 &
server=$!
trap 'kill "$server" 2>/dev/null; wait "$server" 2>/dev/null; rm -f "$log"' EXIT
for _ in $(seq 60); do
  curl -sf --noproxy '*' -m 2 "http://$OLLAMA_HOST/api/version" && break
  sleep 1
done

section "context policies"
python3 -u "$S34A/s3_4a_policies.py" \
  --ollama "http://$OLLAMA_HOST" \
  --bridge "$S34A/bridge" --cases "$S34A/s3_4a_cases.json" \
  --model-a "qwen3.8:27b-q4_K_M=25b843619e944cd0ae6069f94ff4e5e26a16e109ccbc0a66a0f05979ed70098e" \
  --model-b "gemma4:31b-it-q4_K_M=17ba34c06c801ba22f6047bab21ced9429c6d43e0e42ecf339b0f3e5a61e8d97" \
  --context-tokens "$CONTEXT_TOKENS" --out "$result"
status=$?

section "GPU memory"
nvidia-smi --query-gpu=index,memory.used,memory.total --format=csv

if [ "$status" -ne 0 ]; then
  section "end of the Ollama log"
  tail -40 "$log"
fi

# 3 means that some run lacks a measurement, for example because this bridge
# does not have a policy yet. The table above names the reason.
case "$status" in
  0) outcome=COMPLETE ;;
  3) outcome=INCOMPLETE ;;
  *) outcome=ERROR ;;
esac
section "done"
printf 'result=%s record=%s elapsed_seconds=%s\n' "$outcome" "$result" "$(( $(date +%s) - started ))"
exit "$status"
