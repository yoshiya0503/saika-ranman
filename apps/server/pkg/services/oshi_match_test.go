package services_test

import (
	"testing"

	"saika-ranman/server/pkg/models"
	"saika-ranman/server/pkg/services"
)

func TestMatchTeam(t *testing.T) {
	teams := []models.Team{
		{Slug: "saika", Phrase: "彩華推し"},
		{Slug: "dolphin", Phrase: "ドルパラ推し"},
		{Slug: "unset", Phrase: ""},
	}

	tests := []struct {
		name     string
		text     string
		wantSlug string
		wantOK   bool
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
			got, ok := services.MatchTeam(tt.text, teams)
			if ok != tt.wantOK || got.Slug != tt.wantSlug {
				t.Errorf("services.MatchTeam(%q) = (%q, %v), want (%q, %v)", tt.text, got.Slug, ok, tt.wantSlug, tt.wantOK)
			}
		})
	}
}

func TestMatchTeamPrefersLongerPhraseAtSamePosition(t *testing.T) {
	teams := []models.Team{
		{Slug: "short", Phrase: "彩華"},
		{Slug: "long", Phrase: "彩華推し"},
	}

	got, ok := services.MatchTeam("彩華推し", teams)
	if !ok || got.Slug != "long" {
		t.Errorf("MatchTeam = (%q, %v), want (%q, true)", got.Slug, ok, "long")
	}
}
