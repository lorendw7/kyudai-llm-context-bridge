#!/bin/bash
#PJM -L rscgrp=b-batch
#PJM -L node=1
#PJM -L elapse=0:15:00
#PJM -j
#PJM -N s6_1_ollama
# S6-1 second smoke job for Genkai Node Group B: does Ollama really run with
# user privileges, and does each chosen model answer once?
# Run s2_1_fetch.sh first; this job downloads nothing. Submit with:
#   pjsub s6_1_ollama_smoke.sh
# It takes a whole node for the short-job priority (see s6_1_smoke.sh) but
# uses one GPU. Ollama listens on loopback only and stops with the job.
# Only synthetic text is sent. The output names paths: keep it out of the
# repository.

set -u
ROOT="$HOME/llm-bridge"
OLLAMA="$ROOT/ollama-0.40.25/bin/ollama"
started=$(date +%s)

section() { printf '\n===== %s =====\n' "$1"; }

[ -x "$OLLAMA" ] || { echo "ERROR: $OLLAMA not found; run s2_1_fetch.sh first"; exit 1; }

section "time and GPU"
date -u +%Y-%m-%dT%H:%M:%SZ
export CUDA_VISIBLE_DEVICES=0
nvidia-smi --query-gpu=index,name,memory.used,driver_version --format=csv

section "start Ollama"
port="$(python3 -c 'import socket
s = socket.socket(); s.bind(("127.0.0.1", 0)); print(s.getsockname()[1])')"
export OLLAMA_HOST="127.0.0.1:$port"
export OLLAMA_MODELS="$ROOT/models"
export OLLAMA_CONTEXT_LENGTH=8192   # fixed, so memory use is comparable
export OLLAMA_MAX_LOADED_MODELS=2   # both models stay loaded for A -> B -> A
export OLLAMA_KEEP_ALIVE=30m
log="$(mktemp)"
"$OLLAMA" serve > "$log" 2>&1 &
server=$!
trap 'kill "$server" 2>/dev/null; wait "$server" 2>/dev/null; rm -f "$log"' EXIT

section "ask each model once, then return to the first"
BASE_URL="http://$OLLAMA_HOST" python3 - <<'PY'
import json, os, sys, time, urllib.request

base = os.environ["BASE_URL"]
opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
want = {
    "qwen3.8:27b-q4_K_M": "25b843619e944cd0ae6069f94ff4e5e26a16e109ccbc0a66a0f05979ed70098e",
    "gemma4:31b-it-q4_K_M": "17ba34c06c801ba22f6047bab21ced9429c6d43e0e42ecf339b0f3e5a61e8d97",
}

def call(path, body=None, timeout=10):
    data = None if body is None else json.dumps(body).encode()
    request = urllib.request.Request(base + path, data=data,
                                     headers={"Content-Type": "application/json"})
    with opener.open(request, timeout=timeout) as response:
        return json.loads(response.read().decode())

for _ in range(60):
    try:
        print("version", call("/api/version")["version"])
        break
    except OSError:
        time.sleep(1)
else:
    sys.exit("ERROR: Ollama did not start within 60 seconds")

have = {m["name"]: m["digest"] for m in call("/api/tags")["models"]}
for name, digest in want.items():
    if have.get(name) != digest:
        sys.exit("ERROR: %s is missing or has another digest: %s" % (name, have.get(name)))
print("both model digests match")

failed = False
a, b = want
for name in (a, b, a):
    begin = time.time()
    try:
        r = call("/api/chat", {
            "model": name, "stream": False, "think": False,
            "messages": [
                {"role": "user", "content": "The report deadline is November 12."},
                {"role": "assistant", "content": "Noted: November 12."},
                {"role": "user", "content": "Correction: the deadline is November 15. "
                                            "When is the report due? Answer with the date only."},
            ],
        }, timeout=300)
    except OSError as error:
        print("ERROR %s: %s" % (name, error))
        failed = True
        continue
    answer = r.get("message", {}).get("content", "")
    ok = r.get("done") is True and r.get("model") == name and answer.strip() != ""
    failed = failed or not ok
    print(json.dumps({
        "model": r.get("model"), "ok": ok, "answer": answer[:200],
        "done_reason": r.get("done_reason"),
        "prompt_eval_count": r.get("prompt_eval_count"), "eval_count": r.get("eval_count"),
        "load_seconds": round(r.get("load_duration", 0) / 1e9, 2),
        "wall_seconds": round(time.time() - begin, 2),
    }, ensure_ascii=False))

for m in call("/api/ps")["models"]:
    print("loaded %s: %.1f GB, %.1f GB on GPU, context %s" % (
        m["name"], m["size"] / 1e9, m["size_vram"] / 1e9, m.get("context_length")))
sys.exit(1 if failed else 0)
PY
status=$?

section "GPU memory with both models"
nvidia-smi --query-gpu=index,memory.used,memory.total --format=csv

if [ "$status" -ne 0 ]; then
  section "end of the Ollama log"
  tail -40 "$log"
fi

section "done"
printf 'result=%s elapsed_seconds=%s\n' "$([ "$status" -eq 0 ] && echo PASS || echo FAIL)" "$(( $(date +%s) - started ))"
exit "$status"
