// Package migrations は DB のテーブル定義の変更履歴。
// ファイル名は golang-migrate の形式(連番_名前.up.sql / .down.sql)。
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
