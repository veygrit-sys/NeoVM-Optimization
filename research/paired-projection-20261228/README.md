# NEO-P1 · Context projection and adaptive bounded reuse (2026-12-28)

Internal candidate for the next bilingual manuscript. Reuse intrinsic instruction boundaries once per immutable script, then check each requested method-offset set independently. This extends (does not replace) the existing 20261227-2050-method-context experiment: that earlier native Go test cached the full script+method verdict. The new restricted model handles PUSHDATA1 and RET, truncation, method offsets and an explicit unsupported-opcode result. It neither executes AVM/NeoVM nor treats unsupported opcodes as official faults. No changes to gas, programs, consensus or VM source.

## Reproduce

Python 3.12.16, standard library, offline. From this directory run `python3 -B model.py` and `python3 -B bench.py`. Verify the baseline regressions in regression.log. The same independently runnable projection.py, bench.py and PROOF.md are used for a paired Solana synthetic study; no private repository runtime dependency.

With 781 exhaustive short scripts and six method sets each, plus 10,000 seeded rows, 14,686 synthetic input observations, 62,174 comparisons across configurations, zero mismatches against an independently written prefix-consuming reference. 184 wrong final verdicts if only the script is keyed. The finite comparisons are repeated on the same inputs and are not independent statistical samples. Explicit method-offset counterexample: offset 4 is valid and offset 1 is an operand in the same 5-byte script.

## Local performance

2,048 rows per cohort, 3 fresh subprocesses per algorithm, 21 timed runs each after warmup, rotated order, identical input and full ordered output. Predeclared 64-entry FIFO cache and 128-row blocks; selector uses reuse only if at most half of a block's keys are distinct. No artificial sleep. Inputs constructed outside timed region. Median and p95, peak process RSS and output digests in result.json. The baseline reevaluates the same intrinsic model, not an optimized native VM.

|Synthetic cohort|Fixed cache|Adaptive|Adaptive intrinsic evaluations|
|---|---:|---:|---:|
|8 frequently repeated keys|10.817x|5.683x|128 / 2,048|
|Unique keys|0.879x|0.953x|2,048 / 2,048|
|First 128 repeated, rest unique|0.930x|1.005x|1,928 / 2,048|

Ratios are baseline median / new median. Sparse workloads regress even with the selector; 1.005x is inconclusive. Peak RSS 14,336 KiB across the measured worker cases, including interpreter and verification; no demonstrated memory reduction. initial-bounded.json records the earlier exploratory run before adaptive selection (two modes); do not combine its measurements with the final run.

## Source and proof scope

Read-only pinned neo-go 59efa19786ff6d7cb78a4b398aa0ff4e46e5446b. `pkg/smartcontract/scparser/contract_checks.go` blob b7f60b3f8b980c179867f91b6f2c3ea8acf48971 computes structural instruction boundaries before method checks; `pkg/vm/opcode/opcode.go` blob 3cb5c466434fa880e734204fdbb685a57a9a6b1f confirms the selected opcodes. MIT LICENSE.md blob bcc0de602afd5afef758d6c907806ae9bd469d35. The source is used for semantic comparison, no upstream code vendored. The invariant in PROOF.md applies to these models under explicit purity and immutable inputs. Lean, Go / C# native refinement, error-text equivalence for all opcodes, fee and state equality are unverified in this environment. The approved local scope is only a structural experiment; no submission, network execution or deployment.

Next: use pinned actual Go and C# parsers with the two-phase interface and held-out scripts across periods. Measure arbitrary method sets and unsupported instructions, all-error cohorts, and end-to-end RSS; verify exact contracted observations and formal refinement. Retain existing NEO357/NEO007 native backlog, do not add new candidate IDs or count this as a fully solved NEO-P1.
