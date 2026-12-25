#!/usr/bin/env python3
"""S2-2: how many tokens is this sentence?

For each synthetic text it asks Ollama for prompt_eval_count three ways: as one
chat message with think=false (what the bridge sends), as one chat message with
think not set, and as raw text without the chat template. The differences are
what the template adds (raw text may still include a begin-of-text token).
Everything is measured in two passes, the second in reverse order; any
disagreement fails. The first run, job 7910950, had only the last two ways.

Standard library only, and Python 3.6 compatible (RHEL 8).
"""

import argparse
import json
import os
import sys
import time
import urllib.request

OPENER = urllib.request.build_opener(urllib.request.ProxyHandler({}))
ENGLISH = "The report deadline is November 15."
WAYS = ("bridge", "think_unset", "text_only")
TEXTS = [
    ("known", "The report deadline is November 12. Reply in one short sentence."),
    ("hello", "Hello."),
    ("english", ENGLISH),
    ("japanese", "締切は11月15日です。"),
    ("chinese", "截止日是11月15日。"),
    ("english_x10", " ".join([ENGLISH] * 10)),
]


def call(url, body=None, timeout=600):
    data = None if body is None else json.dumps(body).encode("utf-8")
    request = urllib.request.Request(url, data=data, headers={"Content-Type": "application/json"})
    with OPENER.open(request, timeout=timeout) as response:
        return json.loads(response.read().decode("utf-8"))


def count(base, model, text, way):
    body = {"model": model, "stream": False, "options": {"num_predict": 1}}
    if way == "text_only":
        body.update(prompt=text, raw=True)
    else:
        body["messages"] = [{"role": "user", "content": text}]
        if way == "bridge":
            body["think"] = False
    return call(base + ("/api/generate" if way == "text_only" else "/api/chat"), body).get("prompt_eval_count")


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--ollama", required=True, help="Ollama URL on a loopback IP")
    parser.add_argument("--model", action="append", required=True, metavar="NAME=DIGEST")
    args = parser.parse_args()

    have = {m["name"]: m["digest"] for m in call(args.ollama + "/api/tags")["models"]}
    print(json.dumps({"kind": "run", "item": "S2-2",
                      "started": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
                      "ollama_version": call(args.ollama + "/api/version")["version"],
                      "context_length": os.environ.get("OLLAMA_CONTEXT_LENGTH"),
                      "num_predict": 1}))
    failed = False
    for entry in args.model:
        model, digest = entry.rsplit("=", 1)
        if have.get(model) != digest:
            sys.exit("ERROR: %s is missing or has another digest: %s" % (model, have.get(model)))
        jobs = [(name, text, way) for name, text in TEXTS for way in WAYS]
        seen = {}
        for name, text, way in jobs + jobs[::-1]:
            seen.setdefault((name, way), []).append(count(args.ollama, model, text, way))
        for name, text in TEXTS:
            counts = {way: seen[name, way] for way in WAYS}
            ok = all(len(set(c)) == 1 and isinstance(c[0], int) and c[0] > 0 for c in counts.values())
            failed = failed or not ok
            line = {"kind": "count", "model": model, "digest": digest, "text_id": name, "ok": ok,
                    "characters": len(text), "text": text}
            line.update(counts)
            print(json.dumps(line, ensure_ascii=False))
    print("S2-2 %s" % ("FAIL" if failed else "PASS"))
    return 1 if failed else 0


if __name__ == "__main__":
    sys.exit(main())
