#!/bin/bash
#PJM -L rscgrp=b-batch
#PJM -L node=1
#PJM -L elapse=0:10:00
#PJM -j
#PJM -N s6_1_smoke
# S6-1 smoke job for Genkai Node Group B: one whole node (four GPUs), at
# most ten minutes. A whole-node job of one hour or less on b-batch gets
# short-job priority; a gpu= request does not (notice of 2025-03-19).
# On 2026-12-18 a one-GPU request was estimated to wait five days.
# Read-only survey of the compute node: it downloads nothing, installs
# nothing and starts no model. Submit from /home or /fast:
#   pjsub s6_1_smoke.sh
# The output names the account and paths: keep it out of the repository.

section() { printf '\n===== %s =====\n' "$1"; }
try() { printf '$ %s\n' "$*"; "$@" 2>&1 || printf '(exit %s)\n' "$?"; }
started=$(date +%s)

section "time, host and job"
try date -u +%Y-%m-%dT%H:%M:%SZ
try hostname
printf 'PJM_JOBID=%s\n' "${PJM_JOBID:-unset}"
printf 'CUDA_VISIBLE_DEVICES=%s\n' "${CUDA_VISIBLE_DEVICES:-unset}"
try nproc
try free -g

section "GPU"
try nvidia-smi --query-gpu=index,name,memory.total,memory.used,driver_version --format=csv
try nvidia-smi -L

section "CUDA module"
module load cuda 2>&1
try module list
command -v nvcc >/dev/null 2>&1 && try nvcc --version

section "compute node outbound HTTPS (status code only, nothing saved)"
for url in https://registry.ollama.ai/v2/ https://huggingface.co/ https://github.com/; do
  code=$(curl -sS -o /dev/null -w '%{http_code}' --max-time 10 "$url" 2>&1)
  printf '%-36s %s\n' "$url" "$code"
done

section "can a user process listen on loopback (Ollama uses 127.0.0.1:11434)"
if command -v python3 >/dev/null 2>&1; then
  python3 - <<'PY' 2>&1
import socket
s = socket.socket()
try:
    s.bind(("127.0.0.1", 0))
    s.listen(1)
    print("loopback listen ok on port", s.getsockname()[1])
finally:
    s.close()
PY
else
  echo "python3 not found"
fi

section "can a user binary run from home and from a node-local temp dir"
for dir in "$HOME" "${PJM_LOCALTMP:-/tmp}"; do
  probe="$dir/.s6_1_exec_probe_$$"
  if printf '#!/bin/sh\necho exec ok\n' > "$probe" 2>/dev/null && chmod +x "$probe"; then
    printf '%s: %s\n' "$dir" "$("$probe" 2>&1)"
    rm -f "$probe"
  else
    printf '%s: cannot write\n' "$dir"
  fi
done
[ -n "${PJM_LOCALTMP:-}" ] && try df -h "$PJM_LOCALTMP"

section "container runtimes and Ollama on the compute node"
for c in singularity apptainer ollama; do
  printf '%-12s %s\n' "$c" "$(command -v "$c" || echo 'not found')"
done

section "done"
printf 'elapsed_seconds=%s\n' "$(( $(date +%s) - started ))"
