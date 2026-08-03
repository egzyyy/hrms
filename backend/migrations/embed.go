// Package migrations holds golang-migrate SQL files, embedded for the app and tests.
package migrations

import "embed"

// FS is the set of migration .sql files baked directly into the compiled binary.
// The //go:embed directive below tells the Go compiler to read every *.sql file
// in this folder at build time and store it here. That way the running server
// carries its migrations with it and never has to find them on disk.
//
//go:embed *.sql
var FS embed.FS
