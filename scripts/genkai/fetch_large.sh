#!/bin/bash
# Large models and a public dataset for the Genkai measurements, chosen by the
# user on 2026-12-25 (PLAN.md, technology stack). About 147 GB in total.
# Run it on the login node, only after approving the download:
#   bash fetch_large.sh
#
# It writes only under $HOME/llm-bridge, needs no root and starts no server.
# Every file is checked against a pinned SHA-256 before it is put in place.
# Running it again resumes: finished files are verified and skipped.

set -euo pipefail

ROOT="$HOME/llm-bridge"
REGISTRY="https://registry.ollama.ai"
NEED_GB=200

# LongMemEval, cleaned release (MIT), pinned to one revision
DATASET="https://huggingface.co/datasets/xiaowu0162/longmemeval-cleaned/resolve/98d7416c24c778c2fee6e6f3006e7a073259d48f"

# name, tag, SHA-256 of the manifest (which pins every file of the model)
MODELS=(
  "gpt-oss 120b 714d86958b6e870a9320e78126ac1ce3477727a1cd9bf7194b8ace0d84c62fd8"
  "qwen3.5 122b 8b9d11d807c57feb1e2ecb0d6cbf40334c37dcc3523bed5540af4f927f112a37"
)

fail() { printf 'ERROR: %s\n' "$*" >&2; exit 1; }
sha_of() { sha256sum "$1" | cut -d' ' -f1; }

# fetch URL FILE SHA256: download to FILE.part, verify, then rename.
fetch() {
  local url="$1" file="$2" want="$3" got rc
  if [ -f "$file" ]; then
    [ "$(sha_of "$file")" = "$want" ] || fail "$file exists but does not match its SHA-256"
    printf 'ok (already here): %s\n' "$(basename "$file")"
    return
  fi
  # A complete .part left by an interrupted run is used as is.
  if [ ! -f "$file.part" ] || [ "$(sha_of "$file.part")" != "$want" ]; then
    rc=0
    curl -fL --retry 5 --retry-delay 5 -C - -sS -o "$file.part" "$url" || rc=$?
    if [ "$rc" -eq 33 ]; then # the server cannot resume: overwrite from the start
      rc=0
      curl -fL --retry 5 --retry-delay 5 -sS -o "$file.part" "$url" || rc=$?
    fi
    [ "$rc" -eq 0 ] || fail "download failed (curl $rc): $url
Run the script again to resume. If it keeps failing, delete $file.part first."
  fi
  got="$(sha_of "$file.part")"
  if [ "$got" != "$want" ]; then
    rm -f "$file.part"
    fail "SHA-256 mismatch for $url: got $got"
  fi
  mv "$file.part" "$file"
  printf 'ok: %s\n' "$(basename "$file")"
}

# Check the tools and the space before downloading anything.
for c in curl sha256sum python3; do
  command -v "$c" >/dev/null 2>&1 || fail "$c not found; nothing was downloaded"
done
mkdir -p "$ROOT/download" "$ROOT/models/blobs" "$ROOT/data/longmemeval"
if command -v show_quota >/dev/null 2>&1; then
  free_gb="$(show_quota | awk '$1 == "/home" { print $3 - $2 }')"
  if [ -n "$free_gb" ] && [ "$free_gb" -lt "$NEED_GB" ]; then
    fail "only $free_gb GB left under the /home quota; $NEED_GB GB wanted"
  fi
fi

printf '\n== LongMemEval ==\n'
fetch "$DATASET/longmemeval_oracle.json" "$ROOT/data/longmemeval/longmemeval_oracle.json" \
  821a2034d219ab45846873dd14c14f12cfe7776e73527a483f9dac095d38620c
fetch "$DATASET/longmemeval_s_cleaned.json" "$ROOT/data/longmemeval/longmemeval_s_cleaned.json" \
  d6f21ea9d60a0d56f34a05b609c79c88a451d2ae03597821ea3d5a9678c3a442

for entry in "${MODELS[@]}"; do
  read -r name tag manifest_sha <<< "$entry"
  printf '\n== %s:%s ==\n' "$name" "$tag"
  manifest="$ROOT/download/$name-$tag.json"
  fetch "$REGISTRY/v2/library/$name/manifests/$tag" "$manifest" "$manifest_sha"
  digests="$(python3 -c '
import json, sys
m = json.load(open(sys.argv[1]))
for part in [m["config"]] + m["layers"]:
    print(part["digest"])
' "$manifest")"
  for digest in $digests; do
    hex="${digest#sha256:}"
    fetch "$REGISTRY/v2/library/$name/blobs/$digest" "$ROOT/models/blobs/sha256-$hex" "$hex"
  done
  # The manifest goes in last, so Ollama never sees a half-downloaded model.
  place="$ROOT/models/manifests/registry.ollama.ai/library/$name"
  mkdir -p "$place"
  cp "$manifest" "$place/$tag"
done

printf '\nDONE\n'
du -sh "$ROOT"
