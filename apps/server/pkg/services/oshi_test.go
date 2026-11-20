package services_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"gorm.io/gorm"

	"saika-ranman/server/pkg/models"
	"saika-ranman/server/pkg/services"
	"saika-ranman/server/testutil"
)

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	return testutil.SetupDB(t)
}

// topCount は上位に載せる人数 (設定 oshi_top_count の既定と同じ)。
const topCount = 10

type fixture struct {
	db    *gorm.DB
	own   models.Team
	rival models.Team
}

func newFixture(t *testing.T) (fixture, *gorm.DB) {
	t.Helper()
	db := openTestDB(t)
	f := fixture{
		db:    db,
		own:   models.Team{Slug: "saika", Name: "彩華爛漫", Phrase: "彩華推し", IsOwn: true},
		rival: models.Team{Slug: "rival", Name: "ライバル", Phrase: "ライバル推し"},
	}
	for _, team := range []*models.Team{&f.own, &f.rival} {
		if err := db.Create(team).Error; err != nil {
			t.Fatal(err)
		}
	}
	return f, db
}

func addRound(t *testing.T, db *gorm.DB, season, number int) models.Round {
	t.Helper()
	round := models.Round{Season: season, Number: number}
	if err := db.Create(&round).Error; err != nil {
		t.Fatal(err)
	}
	return round
}

var matchStart = time.Date(2027, 1, 10, 20, 0, 0, 0, time.UTC)

func msg(channel, name, text string, minute int) services.ChatMessage {
	return services.ChatMessage{
		AuthorChannelID: channel,
		AuthorName:      name,
		Text:            text,
		At:              matchStart.Add(time.Duration(minute) * time.Minute),
	}
}

func mustImport(t *testing.T, db *gorm.DB, round models.Round, messages ...services.ChatMessage) services.ImportResult {
	t.Helper()
	result, err := services.ImportOshiComments(context.Background(), db, round.ID, messages)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func mustSummarize(t *testing.T, db *gorm.DB, season int) services.OshiSummary {
	t.Helper()
	summary, err := services.SummarizeOshi(context.Background(), db, season, topCount)
	if err != nil {
		t.Fatal(err)
	}
	return summary
}

func TestImportCountsOnlyOshiComments(t *testing.T) {
	f, db := newFixture(t)
	round := addRound(t, db, 1, 1)

	result := mustImport(t, f.db, round,
		msg("a", "アリス", "こんばんは", 1),
		msg("a", "アリス", "彩華推し！", 2),
		msg("b", "ボブ", "ライバル推し", 3),
		msg("c", "キャロル", "彩華爛漫推し", 4),
	)

	if want := (services.ImportResult{Total: 4, Matched: 2, Recorded: 2}); result != want {
		t.Errorf("result = %+v, want %+v", result, want)
	}
	got := mustSummarize(t, f.db, 1).Rounds
	want := []services.RoundSupporters{{Round: 1, Names: []string{"アリス"}}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("rounds = %+v, want %+v", got, want)
	}
}

func TestOnlyTheFirstOshiCommentPerPersonCounts(t *testing.T) {
	tests := []struct {
		name     string
		messages []services.ChatMessage
		wantOwn  bool
	}{
		{
			name:     "our team first, another team later",
			messages: []services.ChatMessage{msg("a", "アリス", "彩華推し", 1), msg("a", "アリス", "ライバル推し", 2)},
			wantOwn:  true,
		},
		{
			name:     "another team first, our team later",
			messages: []services.ChatMessage{msg("a", "アリス", "ライバル推し", 1), msg("a", "アリス", "彩華推し", 2)},
			wantOwn:  false,
		},
		{
			name:     "delivered out of order, the earlier comment still wins",
			messages: []services.ChatMessage{msg("a", "アリス", "ライバル推し", 2), msg("a", "アリス", "彩華推し", 1)},
			wantOwn:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, db := newFixture(t)
			round := addRound(t, db, 1, 1)

			mustImport(t, f.db, round, tt.messages...)

			var comments []models.OshiComment
			if err := db.Find(&comments).Error; err != nil {
				t.Fatal(err)
			}
			if len(comments) != 1 {
				t.Fatalf("stored %d comments, want 1", len(comments))
			}
			if gotOwn := comments[0].TeamID == f.own.ID; gotOwn != tt.wantOwn {
				t.Errorf("counted for our team = %v, want %v", gotOwn, tt.wantOwn)
			}
		})
	}
}

func TestImportingTheSameChatTwiceDoesNotDoubleCount(t *testing.T) {
	f, db := newFixture(t)
	round := addRound(t, db, 1, 1)
	messages := []services.ChatMessage{msg("a", "アリス", "彩華推し", 1), msg("b", "ボブ", "彩華推し", 2)}

	mustImport(t, f.db, round, messages...)
	second := mustImport(t, f.db, round, messages...)

	if second.Recorded != 0 {
		t.Errorf("second import recorded %d, want 0", second.Recorded)
	}
	if got := len(mustSummarize(t, f.db, 1).Rounds[0].Names); got != 2 {
		t.Errorf("supporters = %d, want 2", got)
	}
}

func TestSamePersonCountsOncePerRound(t *testing.T) {
	f, db := newFixture(t)
	first, second := addRound(t, db, 1, 1), addRound(t, db, 1, 2)

	mustImport(t, f.db, first, msg("a", "アリス", "彩華推し", 1), msg("b", "ボブ", "彩華推し", 2))
	mustImport(t, f.db, second, msg("a", "アリス", "彩華推し", 1))

	got := mustSummarize(t, f.db, 1)
	wantRounds := []services.RoundSupporters{
		{Round: 2, Names: []string{"アリス"}},
		{Round: 1, Names: []string{"アリス", "ボブ"}},
	}
	if !reflect.DeepEqual(got.Rounds, wantRounds) {
		t.Errorf("rounds = %+v, want %+v", got.Rounds, wantRounds)
	}
	wantTop := []services.Supporter{{Name: "アリス", Count: 2}, {Name: "ボブ", Count: 1}}
	if !reflect.DeepEqual(got.Top, wantTop) {
		t.Errorf("top = %+v, want %+v", got.Top, wantTop)
	}
}

func TestSummaryUsesTheLatestDisplayName(t *testing.T) {
	f, db := newFixture(t)
	first, second := addRound(t, db, 1, 1), addRound(t, db, 1, 2)

	mustImport(t, f.db, first, msg("a", "旧アリス", "彩華推し", 1))
	mustImport(t, f.db, second, msg("a", "新アリス", "彩華推し", 1))

	got := mustSummarize(t, f.db, 1)
	for _, round := range got.Rounds {
		if !reflect.DeepEqual(round.Names, []string{"新アリス"}) {
			t.Errorf("round %d names = %v, want [新アリス]", round.Round, round.Names)
		}
	}
	if want := []services.Supporter{{Name: "新アリス", Count: 2}}; !reflect.DeepEqual(got.Top, want) {
		t.Errorf("top = %+v, want %+v", got.Top, want)
	}
}

func TestTopIsLimitedAndTiesGoToEarlierSupporters(t *testing.T) {
	f, db := newFixture(t)
	round := addRound(t, db, 1, 1)

	var messages []services.ChatMessage
	for i := 0; i < topCount+2; i++ {
		id := string(rune('a' + i))
		messages = append(messages, msg(id, "リスナー"+id, "彩華推し", i))
	}
	mustImport(t, f.db, round, messages...)

	top := mustSummarize(t, f.db, 1).Top
	if len(top) != topCount {
		t.Fatalf("top has %d supporters, want %d", len(top), topCount)
	}
	if top[0].Name != "リスナーa" || top[topCount-1].Name != "リスナーj" {
		t.Errorf("top = %+v, want the earliest %d supporters in order", top, topCount)
	}
}

func TestSummaryIsLimitedToTheSeason(t *testing.T) {
	f, db := newFixture(t)
	old, current := addRound(t, db, 1, 1), addRound(t, db, 2, 1)

	mustImport(t, f.db, old, msg("a", "アリス", "彩華推し", 1))
	mustImport(t, f.db, current, msg("b", "ボブ", "彩華推し", 1))

	got := mustSummarize(t, f.db, 2)
	want := []services.RoundSupporters{{Round: 1, Names: []string{"ボブ"}}}
	if !reflect.DeepEqual(got.Rounds, want) {
		t.Errorf("rounds = %+v, want %+v", got.Rounds, want)
	}

	latest, err := services.LatestOshiSeason(context.Background(), f.db)
	if err != nil {
		t.Fatal(err)
	}
	if latest != 2 {
		t.Errorf("latest season = %d, want 2", latest)
	}
}

func TestSummarizeWithoutOwnTeam(t *testing.T) {
	db := openTestDB(t)

	if _, err := services.SummarizeOshi(context.Background(), db, 1, topCount); err != services.ErrNoOwnTeam {
		t.Errorf("err = %v, want services.ErrNoOwnTeam", err)
	}
}
