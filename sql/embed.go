package sqlmigrations

import "embed"

// UpMigrations хранит встроенные SQL-миграции (*.up.sql) для автоприменения при старте
//
//go:embed *.up.sql
var UpMigrations embed.FS
