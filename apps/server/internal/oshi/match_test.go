package oshi

import "testing"

func TestMatchTeam(t *testing.T) {
	teams := []Team{
		{ID: "saika", Phrase: "彩華推し"},
		{ID: "dolphin", Phrase: "ドルパラ推し"},
		{ID: "unset", Phrase: ""},
	}

	tests := []struct {
		name   string
		text   string
		wantID string
		wantOK bool
	}{
		{"phrase only", "彩華推し", "saika", true},
		{"text before and after the phrase", "今日も彩華推しです！🌸", "saika", true},
		{"another team", "ドルパラ推し", "dolphin", true},
		{"full team name is not the phrase", "彩華爛漫推し", "", false},
		{"characters inserted inside the phrase", "彩華 推し", "", false},
		{"unrelated comment", "こんばんは", "", false},
		{"empty comment", "", "", false},
		{"two teams in one comment counts the first one", "ドルパラ推し…じゃなくて彩華推し", "dolphin", true},
		{"a team with no phrase never matches", "推し", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := MatchTeam(tt.text, teams)
			if ok != tt.wantOK || got.ID != tt.wantID {
				t.Errorf("MatchTeam(%q) = (%q, %v), want (%q, %v)", tt.text, got.ID, ok, tt.wantID, tt.wantOK)
			}
		})
	}
}

func TestMatchTeamPrefersLongerPhraseAtSamePosition(t *testing.T) {
	teams := []Team{
		{ID: "short", Phrase: "彩華"},
		{ID: "long", Phrase: "彩華推し"},
	}

	got, ok := MatchTeam("彩華推し", teams)
	if !ok || got.ID != "long" {
		t.Errorf("MatchTeam = (%q, %v), want (%q, true)", got.ID, ok, "long")
	}
}
