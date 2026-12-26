#!/usr/bin/env python3
"""Large-model smoke: does each large model fit on one GPU, and does it answer
the request the bridge sends?

For every context size, one model at a time, it records
- how long loading took,
- where Ollama put the model (size against size_vram, plus nvidia-smi),
- at the first context only: the bridge's request with the synthetic deadline
  conversation, and what came back,
- the speed of reading a long prompt and of writing, from Ollama's durations,
and then unloads the model. A changed context reloads the model anyway, so all
models are measured at one context before the next: the first context, which
the job needs, comes before anything the time budget may skip.

Fitting, answering well or being refused are observations. The job fails when
something could not be measured, except for later contexts lost to the time
budget; those are recorded with the reason.

Two things to know when reading the result (Ollama v0.40.25):
- gpt-oss cannot switch reasoning off. think=false, which the bridge always
  sends, becomes the level "low": reasoning returns in message.thinking and is
  part of eval_count. https://github.com/ollama/ollama/blob/v0.40.25/docs/capabilities/thinking.mdx
- Ollama abandons a load when the caller gives up. The bridge gives up after
  300 s, so a model that loads more slowly must be loaded before the bridge
  uses it, with the same context size.

Standard library only, and Python 3.6 compatible (RHEL 8).
"""

import argparse
import http.client
import json
import subprocess
import sys
import time
import urllib.error
import urllib.request

OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))
clock = time.monotonic  # replaced in the tests

BRIDGE_TIMEOUT = 300   # generationTimeout in cmd/bridge/main.go, seconds
MIN_SECONDS = 30       # with less than this left, nothing new is started
SPEED_SECONDS = 240    # limit for one speed measurement
UNLOAD_SECONDS = 60
POLL_SECONDS = 1.0

FILL = 0.88            # of the context: about 115,000 tokens at 131072, a LongMemEval s question
FIRST_GUESS = 24.0     # tokens per filler line until one is measured; high, so that the prompt fits
SPEED_OUTPUT = 128

HELLO = [{"role": "user", "content": "Hello."}]
# The P1 questions with fixed replies, so that both models read the same text.
DEADLINE = [
    {"role": "user", "content": "The report deadline is November 12. Reply in one short sentence."},
    {"role": "assistant", "content": "Understood: the report deadline is November 12."},
    {"role": "user", "content": "Correction: the deadline is November 15, not November 12. Reply in one short sentence."},
    {"role": "assistant", "content": "Understood: the report deadline is November 15."},
    {"role": "user", "content": "When is the report due? Answer with the date only."},
]


def record(kind, **fields):
    fields["kind"] = kind
    print(json.dumps(fields, ensure_ascii=False, sort_keys=True), flush=True)
    return fields


def call(url, body=None, timeout=30):
    """Return (HTTP status, reply). Status None means that no answer came."""
    data = None if body is None else json.dumps(body).encode("utf-8")
    request = urllib.request.Request(url, data=data, headers={"Content-Type": "application/json"})
    try:
        with OPENER.open(request, timeout=timeout) as response:
            return response.status, json.loads(response.read().decode("utf-8"))
    except urllib.error.HTTPError as error:
        text = error.read().decode("utf-8", "replace")
        try:
            text = json.loads(text)["error"]
        except (ValueError, KeyError, TypeError):
            pass
        return error.code, {"error": str(text)[:500]}
    except (OSError, ValueError, http.client.HTTPException) as error:
        return None, {"error": "%s: %s" % (type(error).__name__, error)}


def bridge_body(model, messages, context):
    """What internal/ollama/client.go sends when BRIDGE_CONTEXT_TOKENS is context."""
    return {"model": model, "messages": messages, "stream": False, "think": False,
            "truncate": False, "shift": False, "options": {"num_ctx": context}}


def bridge_outcome(status, reply):
    """What the bridge makes of a reply (decode.go and budget.go)."""
    if status != 200:
        return "failed: HTTP %s" % status
    if not ((reply.get("message") or {}).get("content") or "").strip():
        return "failed: empty answer"
    if reply.get("done_reason") == "length":
        return "failed: context_too_long"
    return "complete"


def gpu_memory():
    """Used and total MiB of every GPU, or why nvidia-smi did not say."""
    command = ["nvidia-smi", "--query-gpu=index,memory.used,memory.total", "--format=csv,noheader,nounits"]
    try:
        done = subprocess.run(command, stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=30)
    except (OSError, subprocess.TimeoutExpired) as error:
        return {"error": type(error).__name__}
    rows = [line.split(",") for line in done.stdout.decode("utf-8", "replace").splitlines()]
    try:
        return [{"index": int(i), "used_mib": int(used), "total_mib": int(total)} for i, used, total in rows]
    except ValueError:
        return {"error": "unexpected nvidia-smi output"}


def seconds(nanoseconds):
    return None if nanoseconds is None else round(nanoseconds / 1e9, 2)


def per_second(count, nanoseconds):
    return round(count / (nanoseconds / 1e9), 1) if count and nanoseconds else None


def filler(lines, context):
    rooms = ("library", "workshop", "laboratory", "archive", "seminar room")
    days = ("Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday")
    notes = ["Note %05d: the %s is booked on %s for group %d." % (n, rooms[n % 5], days[n % 7], n % 9 + 1)
             for n in range(1, lines + 1)]
    return "\n".join(["Synthetic notes for context %d." % context] + notes +
                     ["Write ten sentences about these notes."])


class Smoke:
    def __init__(self, ollama, first_context, budget):
        self.ollama = ollama
        self.first_context = first_context
        self.stop_at = clock() + budget
        self.tokens_per_line = {}
        self.rows = []
        self.problems = []

    def left(self):
        return self.stop_at - clock()

    def chat(self, body, limit=None):
        timeout = max(self.left(), 1)
        return call(self.ollama + "/api/chat", body, timeout if limit is None else min(timeout, limit))

    def gap(self, row, what, why, time_ran_out=False):
        """Record what is missing. Only time excuses it, and not at the first context."""
        late = time_ran_out or self.left() < MIN_SECONDS
        record("not_measured", model=row["model"], context=row["context"], what=what, reason=why,
               because_of_time=late)
        row["missing"].append("%s (%s)" % (what, why))
        if row["context"] == self.first_context or not late:
            self.problems.append("%s at %d: %s: %s" % (row["model"], row["context"], what, why))

    def out_of_time(self, row, what):
        if self.left() >= MIN_SECONDS:
            return False
        self.gap(row, what, "%d s of the time budget left, %d needed" % (max(self.left(), 0), MIN_SECONDS))
        return True

    def measure(self, model, context):
        row = {"model": model, "context": context, "missing": []}
        self.rows.append(row)
        if self.out_of_time(row, "everything"):
            return
        record("loading", model=model, context=context, budget_left=round(self.left()))
        if self.load(row) and not self.out_of_time(row, "requests"):
            if context == self.first_context:
                self.bridge_request(row)
            if not self.out_of_time(row, "speed"):
                self.speed(row)
        self.unload(model)

    def load(self, row):
        body = bridge_body(row["model"], HELLO, row["context"])
        body["options"]["num_predict"] = 1
        begin = clock()
        status, reply = self.chat(body)
        row["load_seconds"] = seconds(reply.get("load_duration"))
        record("load", model=row["model"], context=row["context"], status=status, error=reply.get("error"),
               load_seconds=row["load_seconds"], wall_seconds=round(clock() - begin, 2),
               longer_than_bridge_timeout=clock() - begin > BRIDGE_TIMEOUT)
        if status != 200:
            self.gap(row, "load", "HTTP %s: %s" % (status, reply["error"]))
            return False

        status, running = call(self.ollama + "/api/ps")
        found = [m for m in running.get("models") or [] if m.get("name") == row["model"]]
        if not found:
            self.gap(row, "placement", "HTTP %s, and the model is not listed as running" % status)
            return True
        size, vram, gpus = found[0]["size"], found[0].get("size_vram", 0), gpu_memory()
        row["fully_on_gpu"] = vram >= size
        row["gpus"] = gpus
        # Without llama-server's own numbers Ollama reports the file size as
        # being on the GPU, so nvidia-smi has to agree.
        used = sum(g["used_mib"] for g in gpus) if isinstance(gpus, list) else None
        row["agrees"] = None if used is None else used >= 0.9 * vram / (1 << 20)
        record("placement", model=row["model"], context=row["context"], context_loaded=found[0].get("context_length"),
               size_bytes=size, size_vram_bytes=vram, fully_on_gpu=row["fully_on_gpu"], gpus=gpus,
               nvidia_smi_agrees=row["agrees"])
        return True

    def bridge_request(self, row):
        begin = clock()
        status, reply = self.chat(bridge_body(row["model"], DEADLINE, row["context"]))
        if status is None:
            self.gap(row, "bridge request", reply["error"])
            return
        message = reply.get("message") or {}
        answer = message.get("content") or ""
        row["bridge"] = bridge_outcome(status, reply)
        record("bridge_request", model=row["model"], context=row["context"], status=status, error=reply.get("error"),
               bridge_outcome=row["bridge"], answer=answer, thinking=message.get("thinking") or "",
               done_reason=reply.get("done_reason"), prompt_tokens=reply.get("prompt_eval_count"),
               output_tokens=reply.get("eval_count"), wall_seconds=round(clock() - begin, 2),
               names_the_15th="15" in answer and "12" not in answer)

    def speed(self, row):
        model, context = row["model"], row["context"]
        lines = int(FILL * context / self.tokens_per_line.get(model, FIRST_GUESS))
        body = bridge_body(model, [{"role": "user", "content": filler(lines, context)}], context)
        body["options"]["num_predict"] = SPEED_OUTPUT
        begin = clock()
        status, reply = self.chat(body, SPEED_SECONDS)
        if status != 200:
            self.gap(row, "speed", "HTTP %s: %s" % (status, reply["error"]),
                     time_ran_out=status is None and clock() - begin >= SPEED_SECONDS)
            return
        read, written = reply.get("prompt_eval_count"), reply.get("eval_count")
        cached = reply.get("prompt_eval_cached_count")  # part of the count, not of the duration
        if read:
            self.tokens_per_line[model] = read / float(lines)
        row["prompt_speed"] = per_second((read or 0) - (cached or 0), reply.get("prompt_eval_duration"))
        row["output_speed"] = per_second(written, reply.get("eval_duration"))
        record("speed", model=model, context=context, prompt_tokens=read, cached_prompt_tokens=cached,
               prompt_seconds=seconds(reply.get("prompt_eval_duration")), prompt_tokens_per_second=row["prompt_speed"],
               output_tokens=written, output_tokens_per_second=row["output_speed"])
        if row["prompt_speed"] is None or row["output_speed"] is None:
            self.gap(row, "speed", "Ollama reported no counts or durations")

    def unload(self, model):
        if self.left() < MIN_SECONDS:
            return  # nothing more is loaded, and Ollama stops with the job
        call(self.ollama + "/api/generate", {"model": model, "keep_alive": 0, "stream": False})
        begin = clock()
        while clock() - begin < UNLOAD_SECONDS:
            status, running = call(self.ollama + "/api/ps")
            if status == 200 and not running.get("models"):
                return
            time.sleep(POLL_SECONDS)
        record("unload", model=model, error="still loaded after %d s" % UNLOAD_SECONDS)

    def summary(self):
        print("\n===== summary =====")
        for row in self.rows:
            fits = {True: "fully on the GPU", False: "PARTLY ON THE CPU", None: "placement unknown"}[row.get("fully_on_gpu")]
            print("%s at %d: %s; load %s s; reads %s and writes %s tokens/s" % (
                row["model"], row["context"], fits, row.get("load_seconds"), row.get("prompt_speed"),
                row.get("output_speed")))
            if "bridge" in row:
                print("  bridge request: " + row["bridge"])
            for missing in row["missing"]:
                print("  not measured: " + missing)
            if isinstance(row.get("gpus"), list):
                print("  nvidia-smi, MiB: %s%s" % (
                    ", ".join("GPU %(index)d %(used_mib)d/%(total_mib)d" % g for g in row["gpus"]),
                    "" if row["agrees"] else " - LESS THAN OLLAMA REPORTS, do not trust the placement"))
        for problem in self.problems:
            print("PROBLEM " + problem)
        print("large-model smoke %s" % ("FAIL" if self.problems else "PASS"), flush=True)


def main(argv=None):
    parser = argparse.ArgumentParser()
    parser.add_argument("--ollama", required=True, help="Ollama URL on a loopback IP")
    parser.add_argument("--model", action="append", required=True, metavar="NAME=DIGEST")
    parser.add_argument("--context", action="append", required=True, type=int, help="repeat, in the order to measure")
    parser.add_argument("--budget", required=True, type=float, help="seconds for everything")
    args = parser.parse_args(argv)
    models = dict(entry.rsplit("=", 1) for entry in args.model)

    smoke = Smoke(args.ollama, args.context[0], args.budget)
    status, tags = call(args.ollama + "/api/tags")
    if status != 200:
        sys.exit("ERROR: cannot list the models: %s" % tags["error"])
    have = {m["name"]: m["digest"] for m in tags["models"]}
    for name, digest in models.items():
        if have.get(name) != digest:
            sys.exit("ERROR: %s is missing or has another digest: %s" % (name, have.get(name)))
    record("run", item="large-model smoke", started=time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
           models=models, contexts=args.context, budget_seconds=args.budget,
           ollama_version=call(args.ollama + "/api/version")[1].get("version"))

    for context in args.context:
        for name in models:
            smoke.measure(name, context)
    smoke.summary()
    return 1 if smoke.problems else 0


if __name__ == "__main__":
    sys.exit(main())
