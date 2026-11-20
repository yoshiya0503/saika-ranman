package services

import (
	"encoding/csv"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/samber/lo"

	"saika-ranman/server/pkg/fiberx/validation"
)

// 本配信のチャットを取り込む CSV の列。1 行目は見出しで、列の順番は問わない。
//
//	author_channel_id  書いた人の YouTube チャンネル ID
//	author_name        書いた人の表示名
//	text               コメントの本文
//	commented_at       書かれた時刻 (2027-01-10T20:15:00+09:00 か、日本時間の 2027-01-10 20:15:00)
var chatCSVColumns = []string{"author_channel_id", "author_name", "text", "commented_at"}

var chatTimeLayouts = []string{time.RFC3339, "2006-01-02 15:04:05", "2006/01/02 15:04:05"}

// ParseChatCSV は CSV をコメントの一覧にする。1 行でも読めない行があれば、どの行かを添えて全体を失敗にする
// (一部だけ取り込まれた状態を作らない)。
func ParseChatCSV(r io.Reader, loc *time.Location) ([]ChatMessage, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1

	header, err := reader.Read()
	if errors.Is(err, io.EOF) {
		return nil, validation.Errorf("csv is empty")
	}
	if err != nil {
		return nil, validation.Errorf("csv line 1: cannot be read")
	}
	// Excel で保存した CSV の先頭に付く BOM を落とす
	header[0] = strings.TrimPrefix(header[0], "\xef\xbb\xbf")
	index := lo.SliceToMap(header, func(name string) (string, int) { return strings.TrimSpace(name), lo.IndexOf(header, name) })
	if missing, _ := lo.Difference(chatCSVColumns, lo.Keys(index)); len(missing) > 0 {
		return nil, validation.Errorf("csv is missing columns: %s", strings.Join(missing, ", "))
	}

	var messages []ChatMessage
	for line := 2; ; line++ {
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return messages, nil
		}
		if err != nil || len(record) < len(header) {
			return nil, validation.Errorf("csv line %d: cannot be read", line)
		}
		field := func(name string) string { return strings.TrimSpace(record[index[name]]) }

		at, ok := parseChatTime(field("commented_at"), loc)
		if !ok {
			return nil, validation.Errorf("csv line %d: commented_at is not a time", line)
		}
		if field("author_channel_id") == "" {
			return nil, validation.Errorf("csv line %d: author_channel_id is empty", line)
		}
		messages = append(messages, ChatMessage{
			AuthorChannelID: field("author_channel_id"),
			AuthorName:      field("author_name"),
			Text:            field("text"),
			At:              at,
		})
	}
}

func parseChatTime(value string, loc *time.Location) (time.Time, bool) {
	for _, layout := range chatTimeLayouts {
		if at, err := time.ParseInLocation(layout, value, loc); err == nil {
			return at, true
		}
	}
	return time.Time{}, false
}
