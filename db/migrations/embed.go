package migrations

import "embed"

// Files embeds the SQL migration files shipped with the service runtime.
//
//go:embed *.sql
var Files embed.FS