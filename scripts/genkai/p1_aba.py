#!/usr/bin/env python3
"""P1: does A -> B -> A pass in one conversation with real models?

Runs the real bridge and the real bridgectl against a running Ollama. A small
loopback recorder sits between the bridge and Ollama and writes down exactly
what each model was given and what it replied, so the bridge itself needs no
change. Only the synthetic deadline conversation is sent.

PASS means the switch works: every turn completes on the requested model, and
each model reads the whole conversation so far. Whether the last reply names
the corrected date is recorded as an observation, not as a pass condition.

Standard library only, and Python 3.6 compatible (RHEL 8).
"""

import argparse
import hashlib
import http.server
import json
import os
import secrets
import signal
import socket
import subprocess
import sys
import threading
import time
import urllib.error
import urllib.request

OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))
TURNS = [
    ("A", "The report deadline is November 12. Reply in one short sentence."),
    ("B", "Correction: the deadline is November 15, not November 12. Reply in one short sentence."),
    ("A", "When is the report due? Answer with the date only."),
]


def free_port():
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


def sha256(path):
    digest = hashlib.sha256()
    with open(path, "rb") as f:
        for block in iter(lambda: f.read(1 << 20), b""):
            digest.update(block)
    return digest.hexdigest()


def get_json(url, timeout=10):
    with OPENER.open(url, timeout=timeout) as response:
        return json.loads(response.read().decode("utf-8"))


def start_recorder(ollama_url, exchanges):
    """Forward POST /api/chat unchanged and keep both bodies."""

    class Recorder(http.server.BaseHTTPRequestHandler):
        def log_message(self, *args):
            pass

        def do_POST(self):
            body = self.rfile.read(int(self.headers.get("Content-Length", "0")))
            begin = time.time()
            if self.path != "/api/chat":
                status, reply = 404, b"{}"
            else:
                request = urllib.request.Request(
                    ollama_url + self.path, data=body, headers={"Content-Type": "application/json"})
                try:
                    with OPENER.open(request, timeout=600) as response:
                        status, reply = response.status, response.read()
                except urllib.error.HTTPError as error:
                    status, reply = error.code, error.read()
                except OSError as error:
                    status, reply = 502, json.dumps({"error": str(error)}).encode("utf-8")
            exchanges.append({"request": body, "status": status, "reply": reply,
                              "seconds": round(time.time() - begin, 3)})
            self.send_response(status)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(reply)))
            self.end_headers()
            self.wfile.write(reply)

    server = http.server.HTTPServer(("127.0.0.1", 0), Recorder)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    return server


def parse(raw):
    try:
        return json.loads(raw.decode("utf-8"))
    except ValueError:
        return {"unparsed": raw.decode("utf-8", "replace")[:500]}


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--ollama", required=True, help="Ollama URL on a loopback IP")
    parser.add_argument("--bridge", required=True)
    parser.add_argument("--bridgectl", required=True)
    parser.add_argument("--model-a", required=True)
    parser.add_argument("--model-b", required=True)
    parser.add_argument("--out", required=True, help="new JSONL file")
    args = parser.parse_args()
    models = {"A": args.model_a, "B": args.model_b}

    problems = []
    exchanges = []
    out = open(args.out, "x", encoding="utf-8")

    def record(kind, **fields):
        fields["kind"] = kind
        out.write(json.dumps(fields, ensure_ascii=False, sort_keys=True) + "\n")
        out.flush()

    digests = {m["name"]: m["digest"] for m in get_json(args.ollama + "/api/tags")["models"]}
    for name in models.values():
        if name not in digests:
            sys.exit("ERROR: Ollama does not have " + name)
    record("run", item="P1", started=time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
           models={k: {"name": v, "digest": digests[v]} for k, v in models.items()},
           ollama_version=get_json(args.ollama + "/api/version")["version"],
           bridge_sha256=sha256(args.bridge), bridgectl_sha256=sha256(args.bridgectl),
           context_length=os.environ.get("OLLAMA_CONTEXT_LENGTH"))

    # Load both models first. On 2026-12-22 the first call took 143 s on
    # Genkai, mostly loading; the bridge allows 300 s for a whole turn.
    for name in sorted(set(models.values())):
        begin = time.time()
        load = urllib.request.Request(
            args.ollama + "/api/generate", data=json.dumps({"model": name, "stream": False}).encode("utf-8"),
            headers={"Content-Type": "application/json"})
        with OPENER.open(load, timeout=600) as response:
            response.read()
        seconds = round(time.time() - begin, 3)
        record("load", model=name, seconds=seconds)
        print("loaded %s in %.1f s" % (name, seconds))

    recorder = start_recorder(args.ollama, exchanges)
    address = "127.0.0.1:%d" % free_port()
    env = dict(os.environ)
    env.update({
        "BRIDGE_TOKEN": secrets.token_hex(24), "BRIDGE_LAB_ID": "lab-synthetic",
        "BRIDGE_USER_ID": "user-synthetic", "BRIDGE_MODEL_IDS": ",".join(sorted(set(models.values()))),
        "BRIDGE_LISTEN_ADDRESS": address, "BRIDGE_URL": "http://" + address,
        "BRIDGE_OLLAMA_URL": "http://127.0.0.1:%d" % recorder.server_address[1],
    })

    def ctl(*arguments):
        done = subprocess.run([args.bridgectl] + list(arguments), env=env,
                              stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=660)
        return (done.returncode, done.stdout.decode("utf-8", "replace"),
                done.stderr.decode("utf-8", "replace"))

    bridge = subprocess.Popen([args.bridge], env=env)
    try:
        for _ in range(100):
            if bridge.poll() is not None:
                sys.exit("ERROR: the bridge exited early")
            try:
                get_json(env["BRIDGE_URL"] + "/health", timeout=1)
                break
            except OSError:
                time.sleep(0.1)
        else:
            sys.exit("ERROR: the bridge did not start")

        code, session, error = ctl("session", "new")
        session = session.strip()
        if code != 0 or not session:
            sys.exit("ERROR: session new: exit %d %s" % (code, error))

        history = []
        for number, (side, text) in enumerate(TURNS, 1):
            begin = time.time()
            code, answer, error = ctl("send", "--session", session, "--model", models[side], text)
            seconds = round(time.time() - begin, 3)
            history.append({"role": "user", "content": text})

            seen = exchanges[number - 1] if len(exchanges) == number else None
            sent = parse(seen["request"]) if seen else {}
            reply = parse(seen["reply"]) if seen else {}
            checks = {
                "exit_0": code == 0,
                "one_model_call": seen is not None,
                "requested_model": sent.get("model") == models[side] and reply.get("model") == models[side],
                "whole_conversation_read": sent.get("messages") == history,
            }
            problems += ["turn %d: %s" % (number, name) for name, ok in checks.items() if not ok]
            record("turn", number=number, side=side, model=models[side], checks=checks,
                   exit_code=code, answer=answer, stderr=error if code else "",
                   model_input=sent.get("messages"), model_status=seen["status"] if seen else None,
                   model_reply=reply, model_seconds=seen["seconds"] if seen else None,
                   total_seconds=seconds)
            print("turn %d %s %s: exit %d, %s messages read, %.2f s\n  > %s\n  < %s" % (
                number, side, models[side], code, len(sent.get("messages") or []), seconds, text, answer.strip()))
            if code != 0:
                print(error)
                break
            history.append({"role": "assistant", "content": (reply.get("message") or {}).get("content", "")})

        code, shown, _ = ctl("show", "--session", session)
        if code != 0 or shown.count("[complete]") != 2 * len(TURNS):
            problems.append("show does not list six complete messages")
        record("conversation", exit_code=code, text=shown)
        mentions = "15" in answer and "12" not in answer
        record("result", passed=not problems, problems=problems, last_reply_names_the_15th=mentions)
    finally:
        # SIGTERM lets the bridge stop cleanly; on Windows this ends it.
        bridge.send_signal(signal.SIGTERM)
        try:
            bridge.wait(timeout=20)
        except subprocess.TimeoutExpired:
            bridge.kill()
        recorder.shutdown()
        out.close()

    print("observation: the last reply names the corrected date: %s" % ("yes" if mentions else "no"))
    for problem in problems:
        print("PROBLEM " + problem)
    print("P1 %s" % ("FAIL" if problems else "PASS"))
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main())
