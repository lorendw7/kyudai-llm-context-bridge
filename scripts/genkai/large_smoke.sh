#!/bin/bash
#PJM -L rscgrp=b-batch
#PJM -L node=1
#PJM -L elapse=0:30:00
#PJM -j
#PJM -N large_smoke
# Smoke for Genkai Node Group B: do the two large models chosen on 2026-12-25
# fit on one H100, and do they answer the bridge's request? Needs
# $HOME/llm-bridge with Ollama from s2_1_fetch.sh and the models from
# fetch_large.sh, and large_smoke.py in $HOME/llm-bridge/large_smoke.
# Downloads nothing. Submit with:
#   pjsub large_smoke.sh
# It takes a whole node for the short-job priority but uses one GPU.
# Ollama listens on loopback only and stops with the job. The job's output
# file name and log may name paths: keep them out of the repository.

set -u
export PYTHONIOENCODING=utf-8
ROOT="$HOME/llm-bridge"
HERE="$ROOT/large_smoke"
OLLAMA="$ROOT/ollama-0.40.25/bin/ollama"
started=$(date +%s)

for f in "$OLLAMA" "$HERE/large_smoke.py"; do
  [ -f "$f" ] || { echo "ERROR: $f not found"; exit 1; }
done
mkdir -p "$HERE/results"
result="$HERE/results/large_${PJM_JOBID:-manual}_$(date -u +%Y%m%dT%H%M%SZ).txt"

export CUDA_DEVICE_ORDER=PCI_BUS_ID # GPU 0 is then the same one in nvidia-smi
export CUDA_VISIBLE_DEVICES=0
port="$(python3 -c 'import socket
s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])')"
export OLLAMA_HOST="127.0.0.1:$port"
export OLLAMA_MODELS="$ROOT/models"
export OLLAMA_MAX_LOADED_MODELS=1
export OLLAMA_KEEP_ALIVE=30m
# Ollama gives up on a load that shows no progress for 5 minutes by default.
# The first call for a 17.7 GB model took 143 s here on 2026-12-22; if reading
# is equally slow, 65 GB and 81 GB take about 9 and 11 minutes.
export OLLAMA_LOAD_TIMEOUT=25m
log="$(mktemp)"
"$OLLAMA" serve > "$log" 2>&1 &
server=$!
trap 'kill "$server" 2>/dev/null; wait "$server" 2>/dev/null; rm -f "$log"' EXIT
for _ in $(seq 60); do
  curl -sf --noproxy '*' -m 2 "http://$OLLAMA_HOST/api/version" > /dev/null && break
  sleep 1
done

# 131072 comes before 32768: LongMemEval s has about 115,000 tokens per
# question, so when time runs out 32768 is the one to lose. A model that is
# fully on the GPU at 131072 also is at 32768.
python3 -u "$HERE/large_smoke.py" --ollama "http://$OLLAMA_HOST" --budget 1620 \
  --context 8192 --context 131072 --context 32768 \
  --model "gpt-oss:120b=714d86958b6e870a9320e78126ac1ce3477727a1cd9bf7194b8ace0d84c62fd8" \
  --model "qwen3.5:122b=8b9d11d807c57feb1e2ecb0d6cbf40334c37dcc3523bed5540af4f927f112a37" \
  | tee "$result"
status=${PIPESTATUS[0]}
[ "$status" -eq 0 ] || tail -60 "$log"
printf 'result=%s elapsed_seconds=%s\n' "$([ "$status" -eq 0 ] && echo PASS || echo FAIL)" "$(( $(date +%s) - started ))"
exit "$status"
