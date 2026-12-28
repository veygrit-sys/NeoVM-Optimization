# R3 | Neo Foundation | 2026-12-27 | internal research

**Decision.** Evaluate bounded reuse for repeated witness structure; do not enable globally. https://neo.org/eco lists NeoVM optimization. This prototype addresses repeated structural validation only, with pinned neo-go v0.125.0 (MIT). It is not a C# VM execution result.

## Reproduce
Verify ../grant-readiness-r2 at 773a3270b30e40b793e23ac8b45a8851e9857dcf with sha256sum -c SHA256SUMS. In a disposable copy add reuse_test.go. Go 1.26.6, GOMAXPROCS=1 GOPROXY=off. Run go test -v -count=1, then go test -run '^$' -bench '^BenchmarkReuse$' -benchmem -benchtime=100ms -count=5 > run.log and repeat with '^BenchmarkMisleadingPrefix$' > stress.log. Python3 summary.py reports run.log medians. Lean 4.30.0 Std: lean -DwarningAsError=true Reuse.lean. Proof.log reruns R2. first.log is exploratory, prior to selection. No new chain traffic.

## Method
Compare full bytes at offsets 2 and 16 before reusing an earlier verdict in output order. The selector checks for a lag-2 match in the first eight items, otherwise calling the direct baseline. Offsets were chosen after inspecting the archived 16 scripts, so external validation is required. Input must stay immutable. Lean proves single-step soundness for any two sound candidates; the loop invariant follows informally by induction since prior outputs are already correct. Index bounds, Go mapping and the C# VM remain unproved. Exact ordered verdict comparison on 66,559 observations including 1,000 seeded random batches passed for both paths. R2 tests also passed; do not add overlapping cases as independent samples.

## Results
Median ns per batch across five runs, including choice and output creation for selected path. Last column is baseline / selected allocated bytes, not peak RSS.

|Input|Direct|R2 dictionary|Bounded|Selected|B/op|
|---|---:|---:|---:|---:|---:|
|16 recorded scripts once|1214|2272|860|863.2|1024 / 1024|
|4 synthetic repetitions|4662|3542|1386|1420|4224 / 1920|
|16 synthetic repetitions|18475|8750|3472|3450|17152 / 5632|
|256 unique synthetic|4374|31299|5631|4268|4864 / 4864|
|One early repeat then unique|4361|unmeasured|unmeasured|5669|4864 / 4864|

The selector avoids the R2 single-pass regression on this sample. The separate misleading-prefix stress run shows 30.0% slower time. Small differences for unique inputs are inconclusive. Fixed execution order, small cohorts and timing noise prevent general claims. No transaction scripts or dynamic gas.

## Daily integration and acceptance
JA: 公開記録16件の単回処理で直接検査比1.41倍、16回合成反復で5.36倍。冒頭のみ重複する入力では約30%遅くなった。方式選択を含む構造検査に限る。
EN: Structural checking including selection reached 1.41× on one recorded batch and 5.36× on synthetic 16-repeat replay, but regressed by about 30% on an early-only repeat.
NEO-P1 stays open. Next test blockwise switching on held-out historical transaction scripts across periods with native C# pinned, equivalent fork/gas, state and fault outcomes. Require independent reproduction and no material slowdown across predeclared adverse cohorts. No submission.
