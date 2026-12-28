from statistics import median
from collections import defaultdict
from pathlib import Path
g=defaultdict(list)
s=Path("run.log").read_text()
assert s.endswith("\n") and "\nPASS\n" in s and "FAIL" not in s
for l in s.splitlines():
 if l.startswith("Benchmark") and "ns/op" in l:
  a=l.split(); g[a[0]].append((float(a[2]),int(a[4])))
for k,v in g.items():
 assert len(v)==5
 print(k,median(x for x,y in v),median(y for x,y in v))
