#!/usr/bin/env python3
"""S3-4a: which context policy keeps the correction?

Runs the real bridge against a running Ollama, once per synthetic case and
context policy, always with the same context budget. A loopback recorder sits
between the two and writes down what each model was given, so the record shows
which messages a policy passed on, left out or added.

This is a single development observation, not an evaluation: one run per case,
with the models' own sampling settings, on cases used during development.

Nothing leaves the denominator. A policy the bridge does not have, a turn that
failed and a count that did not arrive are recorded with their reason.

Exit code: 0 when every scheduled run was measured, 3 when the measurement is
incomplete, 1 or 2 when the script could not run. A wrong date, and a
conversation that does not fit the budget, are results and give 0.

Standard library only, and Python 3.6 compatible (RHEL 8).
"""

import argparse
import hashlib
import http.server
import json
import os
import re
import secrets
import socket
import subprocess
import sys
import threading
import time
import urllib.error
import urllib.request

# full-history-v1 exists in the bridge. The other two are proposed names for
# the policies the user writes in S3-4a; this is the only place to change them.
POLICIES = ("full-history-v1", "recent-turns-v1", "rolling-summary-v1")

NOTE = "a single development observation, not an evaluation"
OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))
SETTLED = ("complete", "failed", "cancelled")
TURN_LIMIT = 360  # seconds; the bridge itself gives a turn 300
EXIT_INCOMPLETE = 3


def verdict(answer):
    """The fixed rule: which of the two dates does the answer name?

    12 and 15 count only as whole numbers, so "15th" counts and "2015" does
    not. A date written in words counts as neither; the answer is recorded too.
    """
    old = re.search(r"(?<!\d)12(?!\d)", answer) is not None
    new = re.search(r"(?<!\d)15(?!\d)", answer) is not None
    return {(True, True): "both", (False, True): "corrected",
            (True, False): "old", (False, False): "neither"}[old, new]


def split_input(conversation, messages):
    """Compare what a model was given with the conversation up to that turn.

    conversation is the bridge's own record, oldest first, with seq, role and
    content. Returns the seq numbers passed on word for word, the seq numbers
    left out, and the messages that are not part of the conversation. Equal
    messages are matched from the newest back, in order.
    """
    selected, added = [], []
    end = len(conversation)
    for index in range(len(messages) - 1, -1, -1):
        role, content = messages[index].get("role"), messages[index].get("content")
        for place in range(end - 1, -1, -1):
            if (conversation[place]["role"], conversation[place]["content"]) == (role, content):
                selected.insert(0, conversation[place]["seq"])
                end = place
                break
        else:
            added.insert(0, {"index": index, "role": role, "content": content})
    omitted = [m["seq"] for m in conversation if m["seq"] not in selected]
    return selected, omitted, added


def describe_call(call):
    reply = call["reply"]
    return {"model": call["request"].get("model"), "messages": call["request"].get("messages"),
            "status": call["status"], "reply": (reply.get("message") or {}).get("content"),
            "error": reply.get("error"), "seconds": call["seconds"],
            # None means the count did not arrive. It is never written as 0.
            "input_tokens": reply.get("prompt_eval_count"), "output_tokens": reply.get("eval_count")}


def describe_turn(calls, conversation, text):
    """Say what one turn's model calls did.

    The answer call is the last one whose final message is the current user
    text. Every other call, such as writing a summary, is extra.
    """
    answer = None
    for index, call in enumerate(calls):
        messages = call["request"].get("messages") or [{}]
        if (messages[-1].get("role"), messages[-1].get("content")) == ("user", text):
            answer = index
    found = {"model_call": None, "selected": None, "omitted": None, "added": None,
             "extra_calls": [describe_call(c) for i, c in enumerate(calls) if i != answer]}
    if answer is not None:
        found["model_call"] = describe_call(calls[answer])
        found["selected"], found["omitted"], found["added"] = split_input(
            conversation, calls[answer]["request"]["messages"])
    return found


def load_cases(path):
    with open(path, "rb") as f:
        raw = f.read()
    cases = json.loads(raw.decode("utf-8"))["cases"]
    for case in cases:
        turns = case["turns"]
        if case["expected"] not in ("corrected", "old") or turns[-1]["kind"] != "question" or \
                any(t["side"] not in ("A", "B") or not t["text"].strip() for t in turns):
            sys.exit("ERROR: case %s is not valid" % case["id"])
    if not cases or len(set(c["id"] for c in cases)) != len(cases):
        sys.exit("ERROR: the case file needs cases with different IDs")
    return cases, hashlib.sha256(raw).hexdigest()


def sha256(path):
    digest = hashlib.sha256()
    with open(path, "rb") as f:
        for block in iter(lambda: f.read(1 << 20), b""):
            digest.update(block)
    return digest.hexdigest()


def free_port():
    with socket.socket() as s:
        s.bind(("127.0.0.1", 0))
        return s.getsockname()[1]


def parse(raw):
    try:
        value = json.loads(raw.decode("utf-8"))
    except ValueError:
        value = None
    return value if isinstance(value, dict) else {"error": raw.decode("utf-8", "replace")[:500]}


def ask_ollama(url, body=None, timeout=10):
    data = None if body is None else json.dumps(body).encode("utf-8")
    request = urllib.request.Request(url, data=data, headers={"Content-Type": "application/json"})
    with OPENER.open(request, timeout=timeout) as response:
        return parse(response.read())


def start_recorder(ollama_url, calls):
    """Forward POST /api/chat unchanged and keep both sides of each call."""

    class Recorder(http.server.BaseHTTPRequestHandler):
        def log_message(self, *args):
            pass

        def do_POST(self):
            body = self.rfile.read(int(self.headers.get("Content-Length", "0")))
            begin = time.monotonic()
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
            calls.append({"request": parse(body), "status": status, "reply": parse(reply),
                          "seconds": round(time.monotonic() - begin, 3)})
            self.send_response(status)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(reply)))
            self.end_headers()
            self.wfile.write(reply)

    server = http.server.HTTPServer(("127.0.0.1", 0), Recorder)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    return server


class Bridge:
    """One bridge process on a free loopback port, used over HTTP like any client."""

    def __init__(self, binary, ollama_url, models, context_tokens, log):
        address = "127.0.0.1:%d" % free_port()
        self.url = "http://" + address
        self.token = secrets.token_hex(24)
        env = {k: v for k, v in os.environ.items() if not k.upper().startswith("BRIDGE_")}
        env.update({
            "BRIDGE_TOKEN": self.token, "BRIDGE_LAB_ID": "lab-synthetic",
            "BRIDGE_USER_ID": "user-synthetic", "BRIDGE_MODEL_IDS": ",".join(sorted(set(models))),
            "BRIDGE_LISTEN_ADDRESS": address, "BRIDGE_OLLAMA_URL": ollama_url,
            "BRIDGE_CONTEXT_TOKENS": str(context_tokens),
        })
        self.process = subprocess.Popen([binary], env=env, stdout=log, stderr=log)

    def __enter__(self):
        for _ in range(100):
            if self.process.poll() is not None:
                break
            try:
                if self.call("GET", "/health")[0] == 200:
                    return self
            except OSError:
                time.sleep(0.1)
        self.stop()
        sys.exit("ERROR: the bridge did not start; see its log next to the result file")

    def __exit__(self, *exc):
        self.stop()

    def stop(self):
        # SIGTERM lets the bridge finish its turns; on Windows this ends it.
        self.process.terminate()
        try:
            self.process.wait(timeout=20)
        except subprocess.TimeoutExpired:
            self.process.kill()
            self.process.wait()

    def call(self, method, path, body=None):
        data = None if body is None else json.dumps(body).encode("utf-8")
        request = urllib.request.Request(self.url + path, data=data, method=method, headers={
            "Authorization": "Bearer " + self.token, "Content-Type": "application/json"})
        try:
            with OPENER.open(request, timeout=30) as response:
                return response.status, parse(response.read())
        except urllib.error.HTTPError as error:
            with error:
                return error.code, parse(error.read())

    def send(self, session_path, request_id, model, text):
        """Submit one message and wait for its turn to settle."""
        status, turn = self.call("POST", session_path + "/messages", {
            "schema_version": "1", "request_id": request_id, "model_id": model, "content": text})
        limit = time.monotonic() + TURN_LIMIT
        while status in (200, 202) and turn.get("state") not in SETTLED and time.monotonic() < limit:
            time.sleep(0.05)
            status, turn = self.call("GET", session_path + "/turns/" + request_id)
        return status, turn


def run_case(bridge, calls, case, policy, models, record):
    """Hold one conversation under one policy. Returns its result, which
    names every measurement that is missing."""
    result = {"case": case["id"], "policy": policy, "expected": case["expected"],
              "verdict": None, "failure_code": None, "missing": [], "failed_turns": [],
              "extra_calls": 0, "answer": None, "input_tokens": None,
              "selected": None, "omitted": None, "added": None}
    try:
        status, session = bridge.call("POST", "/v1/sessions", {"schema_version": "1", "policy_id": policy})
        if status == 201 and session.get("policy_id") == policy:
            hold_conversation(bridge, session["id"], calls, case, models, record, result)
        else:
            result["missing"].append("the bridge refused the policy: HTTP %d %s" % (
                status, session.get("code", "")))
    except OSError as error:
        result["missing"].append("lost contact with the bridge: %s" % error)
    return result


def hold_conversation(bridge, session_id, calls, case, models, record, result):
    path = "/v1/sessions/" + session_id
    # A call that ends after its turn has settled is counted with the next turn.
    start = len(calls)
    for number, turn in enumerate(case["turns"], 1):
        request_id, model = "turn-%d" % number, models[turn["side"]]
        begin = time.monotonic()
        status, reply = bridge.send(path, request_id, model, turn["text"])
        seconds = round(time.monotonic() - begin, 3)
        state = reply.get("state") if status in (200, 202) else None
        failure = reply.get("failure_code") if state else "HTTP %d %s" % (status, reply.get("code", ""))
        answer = (reply.get("answer") or {}).get("content")

        # The policy chooses among complete turns and the current message. The
        # bridge never passes on messages of failed turns (L4-7).
        shown = bridge.call("GET", path + "/messages")[1].get("messages", [])
        now = [m["seq"] for m in shown if m["request_id"] == request_id and m["role"] == "user"]
        conversation = [m for m in shown if now and (
            m["seq"] == now[0] or (m["seq"] < now[0] and m["turn_state"] == "complete"))]
        end = len(calls)
        found = describe_turn(calls[start:end], conversation, turn["text"])
        start = end
        record("turn", case=case["id"], policy=result["policy"], number=number, turn_kind=turn["kind"],
               side=turn["side"], model=model, text=turn["text"], state=state, failure_code=failure,
               answer=answer, seconds=seconds, **found)

        result["extra_calls"] += len(found["extra_calls"])
        if state != "complete":
            result["failed_turns"].append({"number": number, "state": state, "failure_code": failure})
            if failure != "context_too_long":
                result["missing"].append("turn %d: %s, %s" % (number, state, failure or "no reason given"))
        elif not found["model_call"]:
            result["missing"].append("turn %d: no model call ends with the user's message" % number)
        elif found["model_call"]["input_tokens"] is None:
            result["missing"].append("turn %d: no input token count" % number)
        if turn["kind"] == "question":
            result.update(verdict=verdict(answer) if state == "complete" else "no_answer",
                          failure_code=failure, answer=answer, selected=found["selected"],
                          omitted=found["omitted"], added=found["added"],
                          input_tokens=(found["model_call"] or {}).get("input_tokens"))
        elif state not in SETTLED:
            # Not admitted or still running, so the question cannot be asked.
            result.update(verdict="no_answer", failure_code="turn %d: %s" % (number, failure or state))
            break


def summarize(results):
    """Count per policy. Every scheduled case stays in the denominator."""
    summary = {}
    for r in results:
        s = summary.setdefault(r["policy"], {"scheduled": 0, "as_expected": 0, "other_answer": 0,
                                             "no_answer": 0, "not_run": 0})
        s["scheduled"] += 1
        s["not_run" if r["verdict"] is None else
          "no_answer" if r["verdict"] == "no_answer" else
          "as_expected" if r["verdict"] == r["expected"] else "other_answer"] += 1
    return summary


def print_table(results, summary):
    line = "%-14s %-19s %6s %9s %8s %6s  %s"
    print(line % ("case", "policy", "input", "selected", "omitted", "added", "verdict (expected)"))

    def size(value):
        return "-" if value is None else len(value)

    for r in results:
        said = r["verdict"] or "missing"
        if r["verdict"] == "no_answer":
            said += ": %s" % (r["failure_code"] or "no reason given")
        print(line % (r["case"], r["policy"], "-" if r["input_tokens"] is None else r["input_tokens"],
                      size(r["selected"]), size(r["omitted"]), size(r["added"]),
                      "%s (%s)" % (said, r["expected"])))
    print()
    for policy, s in summary.items():
        print("%-19s as expected %d of %d, other answer %d, no answer %d, not run %d" % (
            policy, s["as_expected"], s["scheduled"], s["other_answer"], s["no_answer"], s["not_run"]))


def pinned_model(value):
    name, _, digest = value.rpartition("=")
    if not name or not digest:
        raise argparse.ArgumentTypeError("must be NAME=DIGEST")
    return name, digest


def main(argv=None):
    parser = argparse.ArgumentParser(description="S3-4a: which context policy keeps the correction?")
    parser.add_argument("--ollama", required=True, help="Ollama URL on a loopback IP")
    parser.add_argument("--bridge", required=True)
    parser.add_argument("--model-a", required=True, type=pinned_model, metavar="NAME=DIGEST")
    parser.add_argument("--model-b", required=True, type=pinned_model, metavar="NAME=DIGEST")
    parser.add_argument("--cases", required=True)
    parser.add_argument("--policy", action="append", help="repeatable; default: " + ", ".join(POLICIES))
    parser.add_argument("--context-tokens", type=int, default=8192, help="the same for every policy")
    parser.add_argument("--out", required=True, help="new JSONL file; the bridge's log goes to OUT.log")
    args = parser.parse_args(argv)
    policies = args.policy or list(POLICIES)
    cases, cases_sha256 = load_cases(args.cases)
    pinned = {"A": args.model_a, "B": args.model_b}
    models = {side: name for side, (name, _) in pinned.items()}

    have = {m["name"]: m["digest"] for m in ask_ollama(args.ollama + "/api/tags")["models"]}
    for name, digest in pinned.values():
        if have.get(name) != digest:
            sys.exit("ERROR: %s is missing or has another digest: %s" % (name, have.get(name)))
    version = ask_ollama(args.ollama + "/api/version")["version"]

    results = []
    with open(args.out, "x", encoding="utf-8", newline="\n") as out, open(args.out + ".log", "xb") as log:
        def record(kind, **fields):
            fields["kind"] = kind
            out.write(json.dumps(fields, ensure_ascii=False, sort_keys=True) + "\n")
            out.flush()

        record("run", item="S3-4a", note=NOTE, started=time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
               models={side: {"name": name, "digest": digest} for side, (name, digest) in pinned.items()},
               ollama_version=version, bridge_sha256=sha256(args.bridge), script_sha256=sha256(__file__),
               cases_sha256=cases_sha256, cases=[c["id"] for c in cases], policies=policies,
               context_tokens=args.context_tokens, scheduled=len(cases) * len(policies))

        # Load both models first, at the size the bridge will ask for, so that
        # loading does not count against a turn.
        for name in sorted(set(models.values())):
            begin = time.monotonic()
            ask_ollama(args.ollama + "/api/generate", {
                "model": name, "stream": False, "options": {"num_ctx": args.context_tokens}}, timeout=600)
            record("load", model=name, seconds=round(time.monotonic() - begin, 3))

        calls = []
        recorder = start_recorder(args.ollama, calls)
        try:
            for case in cases:
                for policy in policies:
                    # A new bridge each time: no policy inherits another's state.
                    recorder_url = "http://127.0.0.1:%d" % recorder.server_address[1]
                    with Bridge(args.bridge, recorder_url, models.values(), args.context_tokens, log) as bridge:
                        result = run_case(bridge, calls, case, policy, models, record)
                        seen = len(calls)
                    # Work the bridge finished while stopping, after the last turn.
                    result["late_calls"] = [describe_call(c) for c in calls[seen:]]
                    results.append(result)
                    record("result", **result)
        finally:
            recorder.shutdown()
            recorder.server_close()

        summary = summarize(results)
        incomplete = [r for r in results if r["missing"]]
        record("summary", note=NOTE, policies=summary, scheduled=len(results), incomplete=len(incomplete))

    print_table(results, summary)
    print("\nThis is %s." % NOTE)
    for r in incomplete:
        print("MISSING %s %s: %s" % (r["case"], r["policy"], "; ".join(r["missing"])))
    if incomplete:
        print("S3-4a INCOMPLETE: %d of %d runs lack a measurement" % (len(incomplete), len(results)))
        return EXIT_INCOMPLETE
    print("S3-4a COMPLETE: %d runs measured" % len(results))
    return 0


if __name__ == "__main__":
    sys.exit(main())
