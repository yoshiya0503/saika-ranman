// Package binding はリクエストの JSON をモデルへ復元するときの決まり。
package binding

import (
	"bytes"
	"encoding/json"

	"github.com/samber/lo"
)

// クライアントの JSON に入っていても捨てる鍵。サーバーが決める列 (id と時刻)、専用の API でだけ変わる画像列、
// Discord のログインで決まる管理者の列。GORM は非ゼロの値をそのまま INSERT / UPDATE するので、ここで落とす。
var serverManaged = []string{
	"id", "created_at", "updated_at",
	"image", "images", "hero_image",
	"discord_id", "avatar_url", "login_at",
}

// JSONDecoder は fiber.Config.JSONDecoder に渡す。トップレベルのオブジェクトから serverManaged の鍵を取り除いてから復元する。
func JSONDecoder(data []byte, v any) error {
	if trimmed := bytes.TrimLeft(data, " \t\r\n"); len(trimmed) == 0 || trimmed[0] != '{' {
		return json.Unmarshal(data, v)
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(data, &obj); err != nil {
		return json.Unmarshal(data, v)
	}
	stripped, err := json.Marshal(lo.OmitByKeys(obj, serverManaged))
	if err != nil {
		return err
	}
	return json.Unmarshal(stripped, v)
}
