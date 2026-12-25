#!/bin/bash
#PJM -L rscgrp=b-batch
#PJM -L node=1
#PJM -L elapse=0:15:00
#PJM -j
#PJM -N s2_2_tokens
# S2-2 for Genkai Node Group B: count the tokens of six synthetic texts with
# the two models chosen in S2-1. Needs $HOME/llm-bridge from s2_1_fetch.sh and
# s2_2_tokens.py in $HOME/llm-bridge/s2_2. Downloads nothing. Submit with:
#   pjsub s2_2_tokens.sh
# It takes a whole node for the short-job priority but uses one GPU.
# Ollama listens on loopback only and stops with the job. The job's output
# file name and log may name paths: keep them out of the repository.

set -u
export PYTHONIOENCODING=utf-8
ROOT="$HOME/llm-bridge"
OLLAMA="$ROOT/ollama-0.40.25/bin/ollama"
started=$(date +%s)

for f in "$OLLAMA" "$ROOT/s2_2/s2_2_tokens.py"; do
  [ -f "$f" ] || { echo "ERROR: $f not found"; exit 1; }
done
export CUDA_VISIBLE_DEVICES=0
port="$(python3 -c 'import socket
s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])')"
export OLLAMA_HOST="127.0.0.1:$port"
export OLLAMA_MODELS="$ROOT/models"
export OLLAMA_CONTEXT_LENGTH=8192
log="$(mktemp)"
"$OLLAMA" serve > "$log" 2>&1 &
server=$!
trap 'kill "$server" 2>/dev/null; wait "$server" 2>/dev/null; rm -f "$log"' EXIT
for _ in $(seq 60); do
  curl -sf --noproxy '*' -m 2 "http://$OLLAMA_HOST/api/version" > /dev/null && break
  sleep 1
done

python3 -u "$ROOT/s2_2/s2_2_tokens.py" --ollama "http://$OLLAMA_HOST" \
  --model "qwen3.8:27b-q4_K_M=25b843619e944cd0ae6069f94ff4e5e26a16e109ccbc0a66a0f05979ed70098e" \
  --model "gemma4:31b-it-q4_K_M=17ba34c06c801ba22f6047bab21ced9429c6d43e0e42ecf339b0f3e5a61e8d97"
status=$?
[ "$status" -eq 0 ] || tail -40 "$log"
printf 'result=%s elapsed_seconds=%s\n' "$([ "$status" -eq 0 ] && echo PASS || echo FAIL)" "$(( $(date +%s) - started ))"
exit "$status"
