module github.com/hglasswater-boop/pytext

// The printability table is a subtraction against one release of the Unicode tables (see
// pyprintable/compare and version_pairing_test.go), so this names the toolchain whose data the shipped
// spans were computed from - the same one github_backup-go builds with. A newer toolchain that still
// carries Unicode 17.0.0 answers the same questions; anything else must regenerate before its tests are
// read.
go 1.27.4
