# Go migration / Unit 17, parallel verification (2026-12-16 JST)
Local working base: 4511890 + in-progress Unit 17 changes. The active checkout was NOT edited. Source snapshot is only internal/pytext, copied before testing. No live backup, push, merge, or change to the active LLM.

## What is ready
- New isolated Go test file: pytext/unit17_oracle_test.go. One optional new file for internal/pytext; no imports outside the standard library. Existing local tests and all three additional tests passed on Windows/amd64, go1.27.4, 0.409s. See windows-test.log.
- Independent membership oracle for Printable: all 1,114,112 code points; 144,516 true. SHA-256 of one byte (0 or 1) per code point in ascending order: 8a3c3a3d69c6e08239dab306dcf53a58ec670792bac351388902bb0a4c818343. This is NOT the bit-packed generator format. Computed independently as (L/M/N/P/S in Perl UCD 16 intersected with In 14.0) + ASCII space, verified against the direct Go function on all code points. It is not a direct run on the app interpreter. Recheck on CPython 3.11 with:
  python -c "import hashlib,unicodedata; b=bytes(chr(i).isprintable() for i in range(0x110000)); print(unicodedata.unidata_version,sum(b),hashlib.sha256(b).hexdigest())"
- ScalarAt: 67,712 overlong spellings, each expected (-1,1) at nonzero offset, and all 2,048 encoded surrogate halves retained as (cp,3). Both pass.
- Scope: only the isolated pytext package was run by this reviewer. Separately, the existing local Linux log gb-go-tests-030b0f3a412c.log records 46 package PASS lines and FAILED []; check commit/snapshot before treating this as a fresh gate after any edits.
- Reproduction from this folder in a new PowerShell session: $env:GO111MODULE='off'; $env:GOWORK='off'; $env:GOPROXY='off'; go test -count=1 -v ./pytext
- Optional and independent of Unit 17: ../dot-gbrunner-4511890.patch and ../dot-gbrunner-4511890.md. Startup readiness test only. No merge or application. Windows 50/50 repetitions passed in isolation; original single failure not reproduced.

## Scope boundaries
The active session owns production code and review closure. Do not replace whole working directories or copy the snapshot back. If useful, review just unit17_oracle_test.go against current head. Nonfinite approval JSON and worker ownership/cleanup are composition obligations documented in controls.go, not proven here. This handoff is not a request to restart work or rerun gates unrelated to a new change.
