// Package oshi は推しコメ(本配信のチャットでの「〇〇推し」という応援コメント)を扱う。
package oshi

import "strings"

// Team は推しコメの集計対象になるチーム。
type Team struct {
	ID string
	// Phrase はこのチームへの推しコメと判定する文言(例: 「彩華推し」)。
	// コメントのどこかにこの文言がそのまま含まれていれば、前後に何が付いていてもよい。
	Phrase string
}

// MatchTeam はコメントがどのチームへの推しコメかを返す。
//
// 複数のチームの文言を含むコメントは、文中で最初に出てくる文言のチームへの推しコメとする。
// 同じ位置から始まる文言が複数あるとき(一方が他方の前半と同じとき)は、長いほうを採る。
func MatchTeam(text string, teams []Team) (Team, bool) {
	var matched Team
	matchedAt := -1

	for _, team := range teams {
		if team.Phrase == "" {
			continue
		}
		at := strings.Index(text, team.Phrase)
		if at < 0 {
			continue
		}
		earlier := matchedAt < 0 || at < matchedAt
		sameStartButLonger := at == matchedAt && len(team.Phrase) > len(matched.Phrase)
		if earlier || sameStartButLonger {
			matched, matchedAt = team, at
		}
	}

	return matched, matchedAt >= 0
}
