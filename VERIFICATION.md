# Migration verification — 2026-12-28 JST

## Fresh local verification

All 59 selected upstream files have identical bytes to the pinned source Git blobs. Source paths, commits and SHA-1 Git blob identifiers are recorded in PROVENANCE.tsv.

- Python paired fixed-context projection: 14,686 observations, 62,174 comparisons, zero mismatches; 184 incorrect script-only comparisons.
- Original R2 and manuscript SHA256 manifests: verified; both original PDF files open, four pages each.
- Original archived Go benchmark and Lean proof logs retained unchanged; not freshly executed. Archived stress cases include regressions.

## Scope and unresolved checks

Python 3.12.16, local offline synthetic inputs only. Counts are suite-specific and may overlap. Performance measurements are archived, not newly measured. Go compiler and Lean toolchain unavailable in the migration environment; existing logs are retained without asserting fresh native execution. No real chain, signature, funds, paid CI, deployment or external grant submission. No source files or problem inventories changed. This is an internal submission-preparation package, not a declaration of sponsor eligibility or acceptance.

## Check integrity

Run `sha256sum -c SHA256SUMS` from the repository root and follow Resume.md. Provenance hashes can be checked by `git hash-object PATH`. SHA256SUMS excludes itself.
