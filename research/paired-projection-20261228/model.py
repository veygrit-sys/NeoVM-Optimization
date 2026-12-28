"""Restricted structural model, NOT a complete NeoVM parser or VM."""
from itertools import product
import random
from projection import direct, bounded, adaptive

PUSH, RET = 0x0c, 0x40

def intrinsic(script):
    i, starts = 0, set()
    while i < len(script):
        starts.add(i)
        op = script[i]
        if op == RET:
            i += 1
        elif op == PUSH:
            if i+1 >= len(script) or i+2+script[i+1] > len(script):
                return ("truncated", frozenset())
            i += 2+script[i+1]
        else:
            return ("unsupported", frozenset())
    return ("ok", frozenset(starts))

def project(fact, methods):
    status, starts = fact
    return status if status != "ok" else ("ok" if methods <= starts else "bad-boundary")

def reference(script, methods):
    # Independently consume prefix slices; check boundaries as they are encountered.
    rest, pending = script, set(methods)
    while rest:
        pending.discard(len(script)-len(rest))
        if rest[0] == RET:
            rest = rest[1:]
        elif rest[0] == PUSH:
            if len(rest) < 2:
                return "truncated"
            width = rest[1]+2
            if len(rest) < width:
                return "truncated"
            rest = rest[width:]
        else:
            return "unsupported"
    return "ok" if not pending else "bad-boundary"

def verify():
    scripts = [bytes(xs) for n in range(5) for xs in product((PUSH, RET, 0, 1, 2), repeat=n)]
    rows = [(s, frozenset(m)) for s in scripts for m in ((), (0,), (1,), (2,), (len(s),), (0, 3))]
    want = [reference(s, m) for s, m in rows]
    assert direct(rows, intrinsic, project) == want
    checks = len(rows)
    for cap in (0, 1, 2, 64):
        assert bounded(rows, intrinsic, project, cap) == want
        checks += len(rows)
    for block in (1, 7, 128, 257):
        assert adaptive(rows, intrinsic, project, block) == want
        checks += len(rows)
    rng = random.Random(4728)
    rand = rng.choices(rows, k=10000)
    want2 = [reference(s,m) for s,m in rand]
    assert bounded(rand,intrinsic,project) == want2
    assert adaptive(rand,intrinsic,project) == want2
    checks += len(rand)
    # Final verdict is not function solely of script bytes.
    weak = {}
    incorrect = 0
    for (s,m), expected in zip(rows,want):
        if s not in weak:
            weak[s] = reference(s,m)
        incorrect += weak[s] != expected
    assert incorrect > 0
    # Same script, different method offsets; operand must not pass.
    s = bytes([PUSH, 2, 0, 1, RET])
    assert bounded([(s,frozenset({4})),(s,frozenset({1}))],intrinsic,project)==["ok","bad-boundary"]
    return dict(distinct_script_inputs=len(scripts),case_inputs=len(rows)+len(rand), comparisons=checks+len(rand), incorrect_script_only=incorrect,mismatches=0)

def fixture(kind,n=2048):
    rng=random.Random(8811)
    out=[]
    for i in range(n):
        j = i if kind=="unique" or (kind=="early-only" and i>=128) else rng.randrange(8)
        # Eight PUSHDATA1 instructions, plus RET; every j represented uniquely.
        s = (bytes([PUSH, 2, j&255, (j>>8)&255])*8)+bytes([RET])
        m = frozenset({32 if i%3 else 1})
        out.append((s,m))
    rng.shuffle(out) if kind=="skew" else None
    return out

if __name__=="__main__":
    import json
    print(json.dumps(verify(),sort_keys=True))
