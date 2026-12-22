#!/bin/bash
# S6-1 login-node survey for Genkai (Kyushu University).
# Read-only: it prints facts about the environment and changes nothing.
# It downloads nothing and installs nothing. Run it on the login node:
#   bash s6_1_login_survey.sh > login_survey.txt 2>&1
# The output contains account and path names: keep it out of the repository.

section() { printf '\n===== %s =====\n' "$1"; }
try() { printf '$ %s\n' "$*"; "$@" 2>&1 || printf '(exit %s)\n' "$?"; }

section "time and host"
try date -u +%Y-%m-%dT%H:%M:%SZ
try hostname
try uname -srm
grep -E '^(NAME|VERSION)=' /etc/os-release 2>&1

section "glibc (a prebuilt Ollama binary needs a recent one)"
try ldd --version

section "scheduler"
for c in pjsub pjstat pjdel pjshowrsc show_rsc; do
  printf '%-10s %s\n' "$c" "$(command -v "$c" || echo 'not found')"
done
try pjstat
try pjshowrsc

section "storage areas and free space"
printf 'HOME=%s\n' "$HOME"
for d in "$HOME" /fast "/fast/$USER" /home; do
  [ -e "$d" ] && try df -h "$d"
done

section "quota and budget commands present"
compgen -c | grep -i -E 'quota|charge|point|budget|usage' | sort -u | head -40
for c in quota show_quota lfs; do
  command -v "$c" >/dev/null 2>&1 && printf 'found: %s\n' "$c"
done

section "groups"
try id -Gn

section "container runtimes and Ollama"
for c in singularity apptainer podman docker ollama python3 curl; do
  printf '%-12s %s\n' "$c" "$(command -v "$c" || echo 'not found')"
done

section "modules matching cuda, ollama, singularity, python"
module avail 2>&1 | grep -i -E 'cuda|ollama|singularity|apptainer|python' | head -40

section "login node outbound HTTPS (status code only, nothing saved)"
for url in https://registry.ollama.ai/v2/ https://huggingface.co/ https://github.com/; do
  code=$(curl -sS -o /dev/null -w '%{http_code}' --max-time 10 "$url" 2>&1)
  printf '%-36s %s\n' "$url" "$code"
done

section "done"
