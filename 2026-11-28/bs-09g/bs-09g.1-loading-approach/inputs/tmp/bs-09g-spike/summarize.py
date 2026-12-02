#!/usr/bin/python3 -I
"""Summarize one run. Usage: summarize.py <run-dir> <materials-dir>
Writes result.md (the final answer), reads.txt (files read, bytes) and
summary.json (model, cost, duration, turns, tokens, files read, bytes read)."""
import json, os, sys
run, mat = sys.argv[1:3]
model, result, reads, res = None, "", [], {}
for line in open(f"{run}/transcript.jsonl"):
    try:
        e = json.loads(line)
    except ValueError:
        continue
    if e.get("type") == "system" and e.get("subtype") == "init":
        model = e.get("model")
    if e.get("type") == "assistant":
        for c in e["message"].get("content", []):
            if c.get("type") == "tool_use" and c.get("name") == "Read":
                reads.append(c["input"].get("file_path", ""))
    if e.get("type") == "result":
        res = e
        result = e.get("result") or ""
size = lambda p: os.path.getsize(p) if os.path.isfile(p) else 0
open(f"{run}/result.md", "w").write(result.rstrip() + "\n")
open(f"{run}/reads.txt", "w").write("".join(f"{size(p)}\t{os.path.relpath(p, mat)}\n" for p in reads))
u = res.get("usage") or {}
s = {"model": model, "cost_usd": res.get("total_cost_usd"), "duration_s": round((res.get("duration_ms") or 0) / 1000),
     "turns": res.get("num_turns"), "is_error": res.get("is_error"),
     "input_tokens": u.get("input_tokens"), "cache_creation_input_tokens": u.get("cache_creation_input_tokens"),
     "cache_read_input_tokens": u.get("cache_read_input_tokens"), "output_tokens": u.get("output_tokens"),
     "prompt_bytes": size(f"{run}/prompt.txt"), "files_read": len(reads), "bytes_read": sum(size(p) for p in reads)}
json.dump(s, open(f"{run}/summary.json", "w"), indent=2)
print(json.dumps(s))
