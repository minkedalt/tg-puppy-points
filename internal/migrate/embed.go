package migrate

import "embed"

//go:embed *.sql
var migrationFs embed.FS
