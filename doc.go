// Package pytext answers questions about text the way CPython answers them, so that one port of an
// application can keep its answers while the code that asks them lives in several packages.
//
// Nothing here is Go's own behaviour wearing a Python name. Each function follows one rule of the
// reference interpreter - what str.isprintable() calls printable, how int() reads text, what
// base64.b64decode() accepts, how bytes become text under errors="replace", how a str counts its
// characters - and each of those rules was measured on the interpreter the application runs rather
// than read off a documentation page. The records of those measurements are in evidence/ and the
// tests read them, so this package can be checked by itself: no consumer is needed to say whether an
// answer moved.
//
// The application this exists for is github_backup-go. Its packages are named below as internal/<name>,
// which is where the callers live: the three repr() implementations (internal/catalog, internal/preview,
// internal/webhttp) ask Printable rather than unicode.IsPrint, its readers and decoders ask Characters,
// ScalarAt and ReplaceInvalidUTF8, and its settings and API paths ask the integer reading. A change
// here reaches all of them, so the gates of that repository are run when this one moves.
//
// Two duties belong to whoever maintains this package:
//
//   - Printable subtracts the Unicode release the reference uses (UCD 14.0.0) from the newer tables Go
//     embeds. pyprintable/README.md names both versions, the commands that compare them, and what to
//     re-run after a Go upgrade; skipping that comparison is how repr() starts spelling a character
//     the reference escapes.
//   - An answer here is only as good as the interpreter it was measured on. The reference is CPython
//     3.11.9 with unicodedata.unidata_version 14.0.0. A newer Python on the same host answers other
//     questions and is not the reference for any of these.

package pytext
