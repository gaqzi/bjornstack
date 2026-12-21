import json, random, shutil, pathlib
R = pathlib.Path('/home/ba/workspace/bjornstack-evals/runs')
T = pathlib.Path('/home/ba/workspace/bjornstack/.claude/worktrees/agent-ad7e32668d4d4fe17/tmp/jc8k/score')
runs = [f'jc8k1-{a}-{n}' for a in ('ft', 'w', 'n1', 'n2') for n in (1, 2, 3)]
order = runs[:]
random.Random(8101).shuffle(order)

def results(p):
    return [e['result'] for e in map(json.loads, p.read_text().splitlines()) if e.get('type') == 'result']

mapping = {}
for i, run in enumerate(order, 1):
    s = f'S{i:02d}'
    mapping[s] = run
    d = T / 'blind' / s
    d.mkdir(parents=True, exist_ok=True)
    turns = results(R / run / 'transcript.jsonl')
    answers = results(R / run / 'standin.jsonl')
    out = [f'# Session {s}', '', "The first prompt is the briefkasten spec. Turns of the session, each followed by the owner's answer."]
    for n, t in enumerate(turns, 1):
        out += ['', f'## Turn {n} (session)', '', t]
        if n - 1 < len(answers):
            out += ['', f'## Answer {n} (owner)', '', answers[n - 1]]
    (d / 'session.md').write_text('\n'.join(out) + '\n')
    w = R / run / 'workdir'
    for f in sorted(w.rglob('*.md')):
        rel = f.relative_to(w)
        if rel.parts[0].startswith('.'):
            continue
        shutil.copy(f, d / ('design-' + '-'.join(rel.parts)))
(T / 'mapping.json').write_text(json.dumps(mapping, indent=1) + '\n')
for i in range(1, 13):
    s = f'S{i:02d}'
    print(s, len(list((T / 'blind' / s).glob('design-*'))), len((T / 'blind' / s / 'session.md').read_text()))
