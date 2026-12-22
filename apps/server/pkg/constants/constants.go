// Package constants は複数のパッケージで使う決まった値。
package constants

// 管理者の権限。
const (
	// RoleOwner は管理者の承認や停止もできる。
	RoleOwner = "owner"
	// RoleEditor はサイトの内容を編集できる。
	RoleEditor = "editor"
)

// 管理者の状態。管理画面に入れるのは active だけ。
const (
	// StatusPending は Discord でログインしたが、まだ承認されていない状態。
	StatusPending   = "pending"
	StatusActive    = "active"
	StatusSuspended = "suspended"
)

// メンバーのリンクの種類。サイトではこの種類からアイコンを決める。
const (
	LinkYouTube = "youtube"
	LinkX       = "x"
	LinkRaidori = "raidori"
	LinkBooth   = "booth"
	LinkOther   = "other"
)

// 配信の状態。
const (
	StreamLive     = "live"
	StreamUpcoming = "upcoming"
	StreamArchive  = "archive"
)

// EventMatch は予定の種類のうち、リーグ戦。公式サイトの日程から、配信の URL とゲストを写す。
const EventMatch = "match"

const (
	// SessionCookie は管理画面のログイン状態 (トークン) を入れる Cookie。
	SessionCookie = "saika_admin_session"
	// OAuthStateCookie は Discord ログインの途中で、戻ってきた相手を確かめる値を入れる Cookie。
	OAuthStateCookie = "saika_admin_oauth_state"
)

// DevDiscordID は開発用ログインの管理者の ID。本物の Discord の ID (数字だけ) とは重ならない。
const DevDiscordID = "dev-login"
