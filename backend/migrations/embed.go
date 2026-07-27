// Package migrations holds golang-migrate SQL files, embedded for the app and tests.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
