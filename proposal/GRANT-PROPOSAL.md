# Draft grant proposal

## Project
NeoVM structural validation and guarded optimization

Target program: [Neo Foundation Research Grants / NeoVM optimization](https://neo.org/eco)

Proposed request: **USD 30,000**. One independent researcher in Japan. All amounts are tentative labor estimates at 100 USD/hour; no grant terms, expenses or approval are implied.

## Problem and public benefit
A reproducible, context-safe structural validation harness for NeoVM, with guarded optimization and explicit fault, resource and gas boundaries. Intended deliverables are reusable reproducible research tools, comparative evidence and documentation for the ecosystem. Public release under compatible terms is a future approval-dependent deliverable.

## Prior evidence
| Evidence | Result | Scope |
|---|---|---|
| Archived witness scripts (R2) | 16 scripts, 9 distinct; 780,520 comparison observations, no discrepancy | pinned neo-go parser, repeated inputs; no consensus authentication |
| Adaptive bounded reuse (R3) | 1.41x on recorded batch; 5.36x with 16 synthetic repeats; 30% slowdown on misleading prefix | recorded microbenchmark, workload-dependent |
| Two-stage projection (Dec 28) | 62,174 comparisons, zero disagreement; 184 incorrect verdicts with script-only key | synthetic restricted parser; local rerun |
| Adaptive projection | 5.683x repeated, 0.953x unique, 1.005x mixed | original Python timings, RSS unchanged |
| Formal work | R2 exact pure batch-cache equivalence; R3 single-step soundness; method-context proof | prior Lean compilation logs, no full VM refinement |

## Milestones and budget
| Milestone | Hours | Amount | Acceptance deliverable |
|---|---:|---:|---|
| M1: Baseline and corpus | 75 | 7,500 | Pin C# and Go implementations; collect held-out public script fixtures; document oracle and gas/fault contract. |
| M2: Safe guarded implementation | 90 | 9,000 | Implement the guarded parser path and exact context handling; compare all observable outcomes on held-out and adverse cohorts. |
| M3: Formal verification and performance | 90 | 9,000 | Run Lean for supported obligations; compare equivalent I/O with both baselines, p50/p95 and RSS, document regressions. |
| M4: Documentation and handoff | 45 | 4,500 | Deliver independent reproduction, bilingual technical report, integration recommendations and license review. |
| **Total** | **300** | **30,000** | |

## Risks and controls
- Structural parser checks cover specific code paths and contexts. VM execution equivalence, official C# baseline, fork/gas behavior, exception and state semantics remain future work.
- Original experiments use small recorded witness cohorts and synthetic repetition. Unique and misleading-prefix cases did regress. End-to-end RSS reduction is unestablished.
- Lean covers explicit model-level claims; the Go/C# implementations and protocol semantics require a refinement proof. No novelty assertion.

No overlapping funded hours across proposals. Scope, rate, applicant eligibility, rights, sponsor review and application visibility must be resolved before any submission. Internal funding target only. See ROADMAP.md for work sequencing.
