# NeoVM research — R2, 2026-12-27 JST
## Reproduce offline
Go 1.26.6, go.mod/go.sum pin NeoSPCC neo-go v0.125.0 (MIT). The official C# NeoVM source is separately recorded in research/remaining-oss-20261227.md; C# execution not performed. In this directory after downloading pinned modules:
```sh
GOMAXPROCS=2 GOPROXY=off go test -v -count=1
GOMAXPROCS=1 GOPROXY=off go test -run '^$' -bench 'Benchmark(Analyze|Reset)$' -benchmem -benchtime=100ms -count=5
lean -DwarningAsError=true Proof.lean
```
Inputs: live.json is read-only public JSON-RPC evidence from COZ mainnet at https://mainnet1.neo.coz.io:443, method getblock [height,1]. Each entry records the response hash, block hash, height and extracted public script hex. No transaction execution, private key, signature generation or deployment. Eight returned blocks had zero transaction entries, and provided 16 block-witness scripts, 9 distinct. We did not independently authenticate block consensus or verify witness signatures; structural analysis only. Two alternate endpoint attempts failed before response; not used as evidence. Source protocol: https://docs.neo.org/docs/n3/reference/rpc/getblock.html.

## New implementation and results
Exact-byte batch memoization calls the pinned upstream scparser.IsScriptCorrect(script,nil), preserves order and exact error text. No context/contract-state result is cached. Final version avoids copying string keys on map hits. Upstream verdict compared on 780,520 observations (includes repeats of 30,004 synthetic scripts and 16 witness scripts), 0 disagreements; all 16 witness scripts structurally accepted. The original naive implementation lost on every cohort; see bench-initial.log. Five serial 100ms samples on the same CPU, medians, setup/output included:
| cohort | baseline ns/batch | improved ns/batch | ratio | allocation B/op before→after |
|---|---:|---:|---:|---:|
| observed 16 scripts once | 1173 | 2187 | 0.54x | 1024→4712 |
| repeated four times (synthetic replay) | 4566 | 3441 | 1.33x | 4224→5608 |
| repeated 16 times (synthetic replay) | 18150 | 8793 | 2.06x | 17152→9320 |
Never enable memoization by default for unknown/mostly unique cohorts. Allocations are B/op, not peak RSS. Repeated samples do not increase unique chain records. No new consensus rule.
Separately use official VM.Reset rather than new VM: 500 fresh/reused executions agree on state, gas, stack and error under synthetic constant price and budget, with fault cases. Median k0 883.3→666.6ns, k8 2496→2350ns, k64 13717→13393ns. Upstream reuse capability, not claimed as novel. Prior 50 original/shortened-script cases rerun. The gas budget for shortening remains an open separate issue.

Lean 4.30.0 compiled Proof.lean: sound lookup, exact all-list batch equivalence for an arbitrary pure verdict with correct initial cache, and empty-cache corollary. Only standard axioms propext/Quot.sound for final theorem. Full theorem within model. Go string/map semantics, upstream parser and runtime whole-program refinement are not formally certified. No full VM or consensus claim.
## Internal grant proposal / research gates
Official topic NeoVM upgrades and optimization: https://neo.org/eco. Propose an offline replay and validation harness with gas-sensitive equivalence checks, read-only protocol fixtures, performance-safe exact script analysis and verified optimization. Milestones: (1) independent C# VM baseline using pinned source and actual historical transaction scripts, (2) explicit fork/gas/error/state equivalence and guarded transforms, (3) Lean refinement of each supported operation and independent adversarial tests, (4) reproducible results, open-source deliverable proposal and specification. Technical report to accompany existing code; no new application sent. Scope out production rollout, stateful VM result caching, and new consensus rules. Applicants must provide plan, prior work, milestones and applicable rights/eligibility. Internal gate remains PARTIAL; budget, OSS release rights and approval, representative mainnet transaction logs and complete implementation proof pending. Keep private until separately authorized.
