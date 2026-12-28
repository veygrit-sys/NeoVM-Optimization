# NeoVM structural validation and guarded optimization

A reproducible, context-safe structural validation harness for NeoVM, with guarded optimization and explicit fault, resource and gas boundaries.

## Review status
Private research package for internal review before any grant application. All existing results are preliminary and scoped to the specified inputs. No grant award, open-source release or production integration is represented. No paid CI, real funds, signing, deployment or external application. The applicant is an independent researcher based in Japan; sponsor eligibility, identity, terms and release rights require confirmation before submission.

## Evidence at a glance

| Evidence | Result | Scope |
|---|---|---|
| Archived witness scripts (R2) | 16 scripts, 9 distinct; 780,520 comparison observations, no discrepancy | pinned neo-go parser, repeated inputs; no consensus authentication |
| Adaptive bounded reuse (R3) | 1.41x on recorded batch; 5.36x with 16 synthetic repeats; 30% slowdown on misleading prefix | recorded microbenchmark, workload-dependent |
| Two-stage projection (Dec 28) | 62,174 comparisons, zero disagreement; 184 incorrect verdicts with script-only key | synthetic restricted parser; local rerun |
| Adaptive projection | 5.683x repeated, 0.953x unique, 1.005x mixed | original Python timings, RSS unchanged |
| Formal work | R2 exact pure batch-cache equivalence; R3 single-step soundness; method-context proof | prior Lean compilation logs, no full VM refinement |

## Start here

- [Five-minute reproduction](Resume.md)
- [Grant proposal](proposal/GRANT-PROPOSAL.md)
- [Research plan](ROADMAP.md)
- [Limits](LIMITATIONS.md)
- [Sources and provenance](SOURCES.md)
- [Migration validation](VERIFICATION.md)

- [Native Go parser tests and saved benchmarks](research/grant-readiness-r2/README.md)
- [Bounded reuse](research/grant-readiness-r3/README.md)
- [Method-context verification](research/grant-readiness-r3/verification/20261227-2050-method-context/README.md)
- [Paired projection](research/paired-projection-20261228/README.md)
- [English and Japanese paper v1.1, PDF, LaTeX, proof and replay archive](papers/v1.1-20261227/README.md)
