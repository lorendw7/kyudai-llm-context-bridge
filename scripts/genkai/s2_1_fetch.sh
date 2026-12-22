#!/bin/bash
# S2-1 download for Genkai: Ollama v0.40.25 and the two models the user chose
# on 2026-12-22 (PLAN.md, technology stack). About 40 GB in total.
# Run it on the login node, only after approving the download:
#   bash s2_1_fetch.sh
#
# It writes only under $HOME/llm-bridge, needs no root and starts no server.
# Every file is checked against a pinned SHA-256 before it is put in place.
# Running it again resumes: finished files are verified and skipped.

set -euo pipefail

ROOT="$HOME/llm-bridge"
OLLAMA_VERSION="0.40.25"
OLLAMA_URL="https://github.com/ollama/ollama/releases/download/v$OLLAMA_VERSION/ollama-linux-amd64.tar.zst"
OLLAMA_SHA="48dae470e2cf4a5d42d36dcf8a9364facef4bd277bf2a7a5e7518a9991d4ef99"
REGISTRY="https://registry.ollama.ai"
NEED_GB=60

# name, tag, SHA-256 of the manifest (which pins every file of the model)
MODELS=(
  "qwen3.8 27b-q4_K_M 25b843619e944cd0ae6069f94ff4e5e26a16e109ccbc0a66a0f05979ed70098e"
  "gemma4 31b-it-q4_K_M 17ba34c06c801ba22f6047bab21ced9429c6d43e0e42ecf339b0f3e5a61e8d97"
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
    curl -fL --retry 5 --retry-delay 5 -C - --progress-bar -o "$file.part" "$url" || rc=$?
    if [ "$rc" -eq 33 ]; then # the server cannot resume: overwrite from the start
      rc=0
      curl -fL --retry 5 --retry-delay 5 --progress-bar -o "$file.part" "$url" || rc=$?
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
for c in curl sha256sum python3 tar zstd; do
  command -v "$c" >/dev/null 2>&1 || fail "$c not found; nothing was downloaded"
done
mkdir -p "$ROOT/download" "$ROOT/models/blobs"
if command -v show_quota >/dev/null 2>&1; then
  free_gb="$(show_quota | awk '$1 == "/home" { print $3 - $2 }')"
  if [ -n "$free_gb" ] && [ "$free_gb" -lt "$NEED_GB" ]; then
    fail "only $free_gb GB left under the /home quota; $NEED_GB GB wanted"
  fi
fi

printf '\n== Ollama v%s ==\n' "$OLLAMA_VERSION"
archive="$ROOT/download/ollama-$OLLAMA_VERSION-linux-amd64.tar.zst"
fetch "$OLLAMA_URL" "$archive" "$OLLAMA_SHA"
target="$ROOT/ollama-$OLLAMA_VERSION"
if [ ! -x "$target/bin/ollama" ]; then
  rm -rf "$target.partial"
  mkdir -p "$target.partial"
  zstd -dc "$archive" | tar -x -C "$target.partial"
  [ -x "$target.partial/bin/ollama" ] || fail "the archive has no bin/ollama"
  mv "$target.partial" "$target"
fi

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
