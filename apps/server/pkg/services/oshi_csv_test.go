package services_test

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"saika-ranman/server/pkg/fiberx/validation"
	"saika-ranman/server/pkg/services"
)

var tokyo = time.FixedZone("JST", 9*60*60)

func TestParseChatCSV(t *testing.T) {
	// 列の順番が違い、余分な列があり、先頭に BOM が付いていても読める
	csv := "\xef\xbb\xbftext,author_name,memo,author_channel_id,commented_at\n" +
		"彩華推し！,アリス,x,UC-a,2027-01-10T20:15:00+09:00\n" +
		"\"こんにちは, みんな\",ボブ,,UC-b,2027-01-10 20:16:30\n" +
		"彩華推し,キャロル,,UC-c,2027/01/10 20:17:00\n"

	messages, err := services.ParseChatCSV(strings.NewReader(csv), tokyo)
	require.NoError(t, err)
	require.Len(t, messages, 3)
	assert.Equal(t, services.ChatMessage{AuthorChannelID: "UC-a", AuthorName: "アリス", Text: "彩華推し！", At: time.Date(2027, 1, 10, 20, 15, 0, 0, tokyo)}.At.Unix(), messages[0].At.Unix())
	assert.Equal(t, "UC-a", messages[0].AuthorChannelID)
	assert.Equal(t, "こんにちは, みんな", messages[1].Text, "引用符の中のカンマは区切りにしない")
	assert.Equal(t, time.Date(2027, 1, 10, 20, 16, 30, 0, tokyo).Unix(), messages[1].At.Unix(), "時差のない時刻は日本時間として読む")
	assert.Equal(t, time.Date(2027, 1, 10, 20, 17, 0, 0, tokyo).Unix(), messages[2].At.Unix())
}

func TestParseChatCSVFailsAsAWholeAndNamesTheLine(t *testing.T) {
	const header = "author_channel_id,author_name,text,commented_at\n"
	tests := map[string]struct{ csv, want string }{
		"empty file":      {"", "csv is empty"},
		"missing column":  {"author_channel_id,author_name,text\nUC-a,アリス,彩華推し\n", "missing columns: commented_at"},
		"bad time":        {header + "UC-a,アリス,彩華推し,2027-01-10 20:15:00\nUC-b,ボブ,彩華推し,きのう\n", "line 3: commented_at"},
		"no channel id":   {header + ",アリス,彩華推し,2027-01-10 20:15:00\n", "line 2: author_channel_id"},
		"too few columns": {header + "UC-a,アリス\n", "line 2: cannot be read"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			messages, err := services.ParseChatCSV(strings.NewReader(tt.csv), tokyo)
			var valErr *validation.Error
			require.ErrorAs(t, err, &valErr, "入力の問題として扱う (→ 400)")
			assert.Contains(t, valErr.Message, tt.want)
			assert.Nil(t, messages, "読めた行だけを返すことはしない")
		})
	}
}

func TestParseChatCSVWithOnlyAHeaderIsEmpty(t *testing.T) {
	messages, err := services.ParseChatCSV(strings.NewReader("author_channel_id,author_name,text,commented_at\n"), tokyo)
	require.NoError(t, err)
	assert.Empty(t, messages)
}
