# Remaining specialist OSS — 2026-12-27 JST

Verified git remote reference inventory (12-character prefixes are observations, not full locked SHAs; resolve exact SHA before reproducibility runs). License column is upstream API metadata or indicated local LICENSE inspection, not full transitive compliance audit.

| OSS | Upstream | Observed commit | License evidence |
|---|---|---|---|
| NeoVM | https://github.com/neo-project/neo-vm.git | 14ac54c68fd9 | unverified |
| Neo compiler | https://github.com/neo-project/neo-devpack-dotnet.git | bcba05814bb9 | unverified |
| egg | https://github.com/egraphs-good/egg.git | c590048817a3 | unverified (crate 0.9.5 used) |

## Execution evidence and blockers
egg crate 0.9.5 compiled and ran using Rust 1.101.0. Symbolic expression (+ (+ x 0) 0), rewrite (+ ?a 0) -> ?a, result x and AST cost 1. This demonstrates e-graph extraction on integer-model algebra only, not consensus-safe NeoVM transformation. NeoVM C# source clone checked out at commit prefix 14ac54c68fd9 (2.9 MB), no dotnet runtime/compiler detected; no C# execution or gas-equivalence claim. Neo compiler and LLVM still pending.

TLS: git -c http.sslCAInfo="$SSL_CERT_FILE" ls-remote <official repository> HEAD succeeded with supplied CA. Never disable certificate verification. Remaining large source-stage operations were interrupted by offline environment / recovery timeout, so do not infer download completion. Initially workspace free space ~864 MB and /tmp ~190 MB, making full node builds impractical; provision sufficient free local storage, use isolated environments and pin commits. Confirm actual source and license and build/run before marking installed. Previous research tests were not rerun in offline workspace. No real funds, signing, issuance, deployment, external submission, paid service or publication. Preserve existing automation and private status.

## Recovery and follow-up
Full observed SHAs are now recorded in `research/oss-lock-20261227.json`; these are source references, not an installation manifest. NeoVM source checkout confirmed at `14ac54c68fd934a0cb41b1d888cb3e7b035e894d`; root LICENSE is MIT. C# execution remains pending. egg ELF binary rerun after recovery; exact Cargo manifest, lockfile and source saved under `research/oss-smoke/egg-test/`.
Workspace reported approximately 562 MB free after recovery. No paid service or new scheduled task used.
