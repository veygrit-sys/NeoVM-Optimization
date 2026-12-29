# Five-minute offline reproduction

## Research paper — 29 December 2026

**[Context-Safe Structural Validation and Adaptive Reuse for NeoVM (PDF, English / Japanese, 6 pages)](papers/NeoVM_Research_Preprint_Bilingual_20261229.pdf)**

Technical preprint summarizing the existing reproducible research, measured results, formal-model scope, and unresolved limitations. English first, Japanese second. Not peer-reviewed; no grant award or production integration is claimed. SHA-256: `d5ced714416413d674d62aaced8f7312c1911ffa8ef356841941ebc816e3c8db`.

From the repository root with Python 3.12 and standard library:

```sh
python3 -B research/paired-projection-20261228/model.py
```

Expected: 14,686 input observations, 62,174 comparisons, zero mismatches.

## Additional reproduction

Run `python3 -B bench.py` from the paired-projection folder on a disposable checkout to generate fresh timing evidence. The archived result.json is the original measurement. For native Go, use Go 1.26.6 and prefetch the exact go.mod/go.sum dependencies via an authorized free source. Then from research/grant-readiness-r2 run `sha256sum -c SHA256SUMS`, `GOTOOLCHAIN=local GOPROXY=off go test -v -count=1` and the benchmark commands in its README. R3 requires copying reuse_test.go into a disposable R2 copy; method-context uses context_test.go in the same manner. Lean 4.30.0 Std: run Proof.lean, Reuse.lean and Context.lean separately with `lean -DwarningAsError=true`. For the bilingual manuscript, verify paper SHA256SUMS and extract the included v1.1 ZIP into a private temporary directory for its replay/ and build.sh. The ZIP contains ancillary historical material referenced by the original manuscript.

Original benchmark logs and proof compiler logs remain historical. Compare only matched semantics; avoid overwriting preserved result files. Toolchain availability is recorded in VERIFICATION.md.
