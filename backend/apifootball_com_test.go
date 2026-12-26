package main

import (
	"testing"
	"time"
)

func TestDecodeAPIFootballComMatches(t *testing.T) {
	payload := []byte(`[{
		"match_id": "123",
		"match_date": "2026-12-20",
		"match_time": "20:00",
		"match_hometeam_name": "Deportivo La Coruna",
		"match_awayteam_name": "Real Madrid",
		"goalscorer": [{"time": "12", "home_scorer": "", "away_scorer": "Player One"}]
	}]`)
	matches, err := decodeAPIFootballComMatches(payload)
	if err != nil {
		t.Fatalf("decode APIfootball.com matches: %v", err)
	}
	if len(matches) != 1 || matches[0].MatchID != "123" || len(matches[0].Goalscorer) != 1 {
		t.Fatalf("unexpected decoded matches: %+v", matches)
	}
}

func TestDecodeAPIFootballComProviderError(t *testing.T) {
	if _, err := decodeAPIFootballComMatches([]byte(`{"error":"Invalid API key"}`)); err == nil {
		t.Fatal("accepted an APIfootball.com error response")
	}
}

func TestFindAPIFootballComLeagueID(t *testing.T) {
	leagues := []apiFootballComLeague{
		{LeagueID: "302", LeagueName: "La Liga", CountryName: "Spain"},
		{LeagueID: "152", LeagueName: "Primeira Liga", CountryName: "Portugal"},
		{LeagueID: "123", LeagueName: "Premier League", CountryName: "England"},
		{LeagueID: "456", LeagueName: "Premier League", CountryName: "South Africa"},
		{LeagueID: "207", LeagueName: "Serie A", CountryName: "Italy"},
		{LeagueID: "71", LeagueName: "Serie A", CountryName: "Brazil"},
	}
	for _, test := range []struct {
		code string
		want string
	}{
		{code: "PD", want: "302"},
		{code: "PPL", want: "152"},
		{code: "PL", want: "123"},
		{code: "SA", want: "207"},
		{code: "BSA", want: "71"},
		{code: "BL1", want: ""},
		{code: "UNKNOWN", want: ""},
	} {
		if got := findAPIFootballComLeagueID(test.code, leagues); got != test.want {
			t.Errorf("findAPIFootballComLeagueID(%q) = %q, want %q", test.code, got, test.want)
		}
	}
}

func TestFindAPIFootballComLeagueIDRejectsAmbiguousMatches(t *testing.T) {
	leagues := []apiFootballComLeague{
		{LeagueID: "301", LeagueName: "La Liga", CountryName: "Spain"},
		{LeagueID: "302", LeagueName: "La Liga", CountryName: "Spain"},
	}
	if got := findAPIFootballComLeagueID("PD", leagues); got != "" {
		t.Fatalf("ambiguous league mapped to ID %q", got)
	}
}

func TestFindAPIFootballComMatchByTeamsAndKickoff(t *testing.T) {
	kickoff := time.Date(2026, time.December, 20, 20, 0, 0, 0, time.UTC)
	item := providerMatch{
		UTCDate:  kickoff,
		HomeTeam: providerTeam{Name: "RC Deportivo La Coruña"},
		AwayTeam: providerTeam{Name: "Real Madrid CF"},
	}
	event := apiFootballComMatch{
		MatchDate: "2026-12-20",
		MatchTime: "20:30",
		HomeTeam:  "Dep. A Coruna",
		AwayTeam:  "Real Madrid",
	}

	got, ok := findAPIFootballComMatch(item, []apiFootballComMatch{event})
	if !ok || got.MatchDate != event.MatchDate {
		t.Fatalf("did not match equivalent teams and kickoff: match=%+v ok=%t", got, ok)
	}
}

func TestNormalizeAPIFootballComTeamAliases(t *testing.T) {
	for _, test := range []struct {
		name string
		want string
	}{
		{name: "Dep. A Coruna", want: "deportivo la coruna"},
		{name: "RC Deportivo La Coruña", want: "deportivo la coruna"},
		{name: "Atl. Madrid", want: "atletico madrid"},
		{name: "Atlético Madrid", want: "atletico madrid"},
	} {
		if got := normalizeAPIFootballTeam(test.name); got != test.want {
			t.Errorf("normalizeAPIFootballTeam(%q) = %q, want %q", test.name, got, test.want)
		}
	}
}

func TestNormalizeAPIFootballComGoals(t *testing.T) {
	item := providerMatch{
		HomeTeam: providerTeam{Name: "Home FC"},
		AwayTeam: providerTeam{Name: "Away CF"},
	}
	got := normalizeAPIFootballComGoals([]apiFootballComGoalscorer{
		{Time: "45+2", AwayScorer: "Player One", AwayAssist: "Player Two", Score: "0 - 1"},
		{Time: "67", HomeScorer: "Player Three", Score: "1 - 1", Info: "Penalty"},
		{Time: "80", AwayScorer: "Player Four", Score: "1 - 2", Info: "Own Goal"},
		{Time: "90", HomeScorer: "Player Five", Info: "Missed Penalty"},
	}, item)
	if len(got) != 3 {
		t.Fatalf("normalized %d goals, want 3", len(got))
	}
	if got[0].Team.Name != "Away CF" || got[0].Scorer == nil || got[0].Scorer.Name != "Player One" ||
		got[0].Assist == nil || got[0].Assist.Name != "Player Two" ||
		got[0].Minute == nil || *got[0].Minute != 45 || got[0].InjuryTime == nil || *got[0].InjuryTime != 2 ||
		got[0].Score.Home == nil || *got[0].Score.Home != 0 || got[0].Score.Away == nil || *got[0].Score.Away != 1 {
		t.Fatalf("regular goal not normalized: %+v", got[0])
	}
	if got[1].Type != "PENALTY" || got[1].Team.Name != "Home FC" {
		t.Fatalf("penalty not normalized: %+v", got[1])
	}
	if got[2].Type != "OWN_GOAL" {
		t.Fatalf("own goal not normalized: %+v", got[2])
	}
}

func TestAPIFootballComKickoffAndMinuteParsing(t *testing.T) {
	kickoff, ok := apiFootballComKickoff(apiFootballComMatch{
		MatchDate: "2026-12-20",
		MatchTime: "20:00:30",
	})
	if !ok || !kickoff.Equal(time.Date(2026, time.December, 20, 20, 0, 30, 0, time.UTC)) {
		t.Fatalf("kickoff = %s, %t", kickoff, ok)
	}
	minute, extra := parseAPIFootballComMinute("90+4")
	if minute == nil || *minute != 90 || extra == nil || *extra != 4 {
		t.Fatalf("parsed time = %v+%v, want 90+4", minute, extra)
	}
}
