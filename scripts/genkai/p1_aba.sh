#!/bin/bash
#PJM -L rscgrp=b-batch
#PJM -L node=1
#PJM -L elapse=0:20:00
#PJM -j
#PJM -N p1_aba
# P1 for Genkai Node Group B: A -> B -> A in one conversation with the two
# models chosen in S2-1, over HTTP through the real bridge and bridgectl.
# Needs $HOME/llm-bridge from s2_1_fetch.sh, and bridge, bridgectl and
# p1_aba.py in $HOME/llm-bridge/p1. Downloads nothing. Submit with:
#   pjsub p1_aba.sh
# It takes a whole node for the short-job priority but uses one GPU.
# Everything listens on loopback only and stops with the job. The detailed
# record is written to $HOME/llm-bridge/p1/results; the text is synthetic,
# but keep the output out of the repository because it names paths.

set -u
ROOT="$HOME/llm-bridge"
P1="$ROOT/p1"
OLLAMA="$ROOT/ollama-0.40.25/bin/ollama"
started=$(date +%s)

section() { printf '\n===== %s =====\n' "$1"; }

for f in "$OLLAMA" "$P1/bridge" "$P1/bridgectl" "$P1/p1_aba.py"; do
  [ -f "$f" ] || { echo "ERROR: $f not found"; exit 1; }
done
chmod u+x "$P1/bridge" "$P1/bridgectl"
mkdir -p "$P1/results"
result="$P1/results/p1_${PJM_JOBID:-manual}_$(date -u +%Y%m%dT%H%M%SZ).jsonl"

section "start Ollama"
date -u +%Y-%m-%dT%H:%M:%SZ
export CUDA_VISIBLE_DEVICES=0
port="$(python3 -c 'import socket
s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])')"
export OLLAMA_HOST="127.0.0.1:$port"
export OLLAMA_MODELS="$ROOT/models"
export OLLAMA_CONTEXT_LENGTH=8192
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

section "A -> B -> A"
python3 -u "$P1/p1_aba.py" \
  --ollama "http://$OLLAMA_HOST" \
  --bridge "$P1/bridge" --bridgectl "$P1/bridgectl" \
  --model-a "qwen3.8:27b-q4_K_M" --model-b "gemma4:31b-it-q4_K_M" \
  --out "$result"
status=$?

section "GPU memory"
nvidia-smi --query-gpu=index,memory.used,memory.total --format=csv

if [ "$status" -ne 0 ]; then
  section "end of the Ollama log"
  tail -40 "$log"
fi

section "record (JSONL)"
[ -f "$result" ] && cat "$result"

section "done"
printf 'result=%s elapsed_seconds=%s\n' "$([ "$status" -eq 0 ] && echo PASS || echo FAIL)" "$(( $(date +%s) - started ))"
exit "$status"
