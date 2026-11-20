// Package appctx はこのアプリ用の fiber.Ctx。ハンドラは appctx.From(c) から設定、DB、保存先、ログイン中の管理者を取る。
// stdlib の context と名前が衝突しないよう appctx と名付けている。
package appctx

import (
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"saika-ranman/server/pkg/config"
	"saika-ranman/server/pkg/models"
	"saika-ranman/server/pkg/services"
)

const (
	stateConfigKey  = "config"
	stateStorageKey = "storage"
	stateDBKey      = "db"
	stateDiscordKey = "discord"
	stateYouTubeKey = "youtube"

	localsTxKey    = "tx"
	localsAdminKey = "current_admin"
)

type AppCtx struct {
	*fiber.DefaultCtx
}

func New(app *fiber.App) fiber.CustomCtx {
	return &AppCtx{DefaultCtx: fiber.NewDefaultCtx(app)}
}

// Register はアプリ全体で 1 つの依存を登録する。
func Register(app *fiber.App, cfg *config.Config, db *gorm.DB, store services.Storage) {
	app.State().Set(stateConfigKey, cfg)
	app.State().Set(stateDBKey, db)
	app.State().Set(stateStorageKey, store)
}

// SetDiscord は Discord の接続先を替える (app.New のあと。テストが偽の Discord に差し替えるのにも使う)。
func SetDiscord(app *fiber.App, discord services.Discord) {
	app.State().Set(stateDiscordKey, discord)
}

// SetYouTube は YouTube の接続先を替える (app.New のあと。テストが偽の YouTube に差し替えるのにも使う)。
func SetYouTube(app *fiber.App, youtube services.YouTube) {
	app.State().Set(stateYouTubeKey, youtube)
}

func From(c fiber.Ctx) *AppCtx {
	return c.(*AppCtx)
}

func (c *AppCtx) Config() *config.Config {
	return fiber.MustGetState[*config.Config](c.App().State(), stateConfigKey)
}

func (c *AppCtx) Storage() services.Storage {
	return fiber.MustGetState[services.Storage](c.App().State(), stateStorageKey)
}

func (c *AppCtx) Discord() services.Discord {
	return fiber.MustGetState[services.Discord](c.App().State(), stateDiscordKey)
}

func (c *AppCtx) YouTube() services.YouTube {
	return fiber.MustGetState[services.YouTube](c.App().State(), stateYouTubeKey)
}

// DB はリクエストのトランザクション。トランザクションで包まないルートでは素の接続を返す。
func (c *AppCtx) DB() *gorm.DB {
	if tx, ok := c.Locals(localsTxKey).(*gorm.DB); ok {
		return tx
	}
	return fiber.MustGetState[*gorm.DB](c.App().State(), stateDBKey).WithContext(c.Context())
}

func (c *AppCtx) InTransaction() bool {
	_, ok := c.Locals(localsTxKey).(*gorm.DB)
	return ok
}

func (c *AppCtx) SetTx(tx *gorm.DB) {
	c.Locals(localsTxKey, tx)
}

// CurrentAdmin はログイン中の管理者。middleware.RequireAdmin を通ったルートでだけ入っている。
func (c *AppCtx) CurrentAdmin() *models.Admin {
	if a, ok := c.Locals(localsAdminKey).(*models.Admin); ok {
		return a
	}
	return nil
}

func (c *AppCtx) SetCurrentAdmin(a *models.Admin) {
	c.Locals(localsAdminKey, a)
}
