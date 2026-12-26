package main

import (
	"testing"
	"time"
)

func TestOpenLigaCacheTTL(t *testing.T) {
	for _, test := range []struct {
		status string
		want   time.Duration
	}{
		{status: "IN_PLAY", want: 30 * time.Second},
		{status: "PAUSED", want: 30 * time.Second},
		{status: "FINISHED", want: 8 * time.Hour},
		{status: "SCHEDULED", want: 8 * time.Hour},
	} {
		if got := openLigaCacheTTL(test.status); got != test.want {
			t.Errorf("openLigaCacheTTL(%q) = %s, want %s", test.status, got, test.want)
		}
	}
}

func TestOpenLigaShortcutForCompetition(t *testing.T) {
	for _, test := range []struct {
		code string
		year int
		want string
		ok   bool
	}{
		{code: "BL2", year: 2026, want: "bl2", ok: true},
		{code: "BL3", year: 2026, want: "bl3", ok: true},
		{code: "DFB", year: 2026, want: "dfb", ok: true},
		{code: "WC", year: 2026, want: "wm26", ok: true},
		{code: "EL", year: 2026, want: "uel2026", ok: true},
		{code: "ECL", year: 2026, want: "uecl2026", ok: true},
		{code: "ECL", year: 2025, ok: false},
		{code: "PD", year: 2026, ok: false},
	} {
		got, ok := openLigaShortcut(test.code, test.year)
		if got != test.want || ok != test.ok {
			t.Errorf("openLigaShortcut(%q, %d) = (%q, %t), want (%q, %t)", test.code, test.year, got, ok, test.want, test.ok)
		}
	}
}

func TestAvailableOpenLigaSeasonFallsBackToAvailableNextSeason(t *testing.T) {
	available := map[int]map[string]struct{}{
		2026: {"uecl2026": {}},
	}
	got, ok := availableOpenLigaSeason("ECL", 2025, available)
	if !ok || got.Year != 2026 || got.Shortcut != "uecl2026" {
		t.Fatalf("available season = %+v, %t; want Conference League 2026", got, ok)
	}
}

func TestDecodeOpenLigaLastChangedAt(t *testing.T) {
	got, err := decodeOpenLigaLastChangedAt([]byte(`"2026-12-26T14:22:56.9"`))
	if err != nil {
		t.Fatalf("decode last-change date: %v", err)
	}
	if got != "2026-12-26T14:22:56.9" {
		t.Fatalf("last-change date = %q, want original timestamp", got)
	}
	if _, err := decodeOpenLigaLastChangedAt([]byte(`null`)); err == nil {
		t.Fatal("accepted an empty last-change date")
	}
}

func TestDecodeOpenLigaMatchesIgnoresLocalDateWithoutTimezone(t *testing.T) {
	payload := []byte(`[{
		"matchDateTime": "2026-08-21T21:00:00",
		"matchDateTimeUTC": "2026-08-21T19:00:00Z",
		"team1": {"teamId": 1, "teamName": "Team One"},
		"team2": {"teamId": 2, "teamName": "Team Two"}
	}]`)
	matches, err := decodeOpenLigaMatches(payload)
	if err != nil {
		t.Fatalf("decode OpenLigaDB match with local date: %v", err)
	}
	if got, want := matches[0].MatchDateTimeUTC, time.Date(2026, time.August, 21, 19, 0, 0, 0, time.UTC); !got.Equal(want) {
		t.Fatalf("UTC kickoff = %s, want %s", got, want)
	}
}

func TestDecodeOpenLigaMatchReadsTeamIconURLs(t *testing.T) {
	payload := []byte(`[{
		"matchDateTimeUTC": "2026-08-21T19:00:00Z",
		"team1": {"teamId": 1, "teamName": "Team One", "teamIconUrl": "https://example.com/team-one.png"},
		"team2": {"teamId": 2, "teamName": "Team Two", "teamIconUrl": "https://example.com/team-two.png"}
	}]`)

	matches, err := decodeOpenLigaMatches(payload)
	if err != nil {
		t.Fatalf("decode OpenLigaDB team logos: %v", err)
	}
	if matches[0].Team1.BadgeURL != "https://example.com/team-one.png" ||
		matches[0].Team2.BadgeURL != "https://example.com/team-two.png" {
		t.Fatalf("team logos were not decoded: home=%q away=%q", matches[0].Team1.BadgeURL, matches[0].Team2.BadgeURL)
	}
}

func TestFindOpenLigaMatchByTeamsAndKickoff(t *testing.T) {
	kickoff := time.Date(2026, time.December, 26, 12, 30, 0, 0, time.UTC)
	provider := providerMatch{
		UTCDate:  kickoff,
		HomeTeam: providerTeam{Name: "Aston Villa FC"},
		AwayTeam: providerTeam{Name: "Leeds United FC"},
	}
	openLiga := []openLigaMatch{{
		MatchDateTimeUTC: kickoff.Add(time.Minute),
		Team1:            openLigaTeam{ID: 438, Name: "Aston Villa"},
		Team2:            openLigaTeam{ID: 341, Name: "Leeds United"},
	}}

	got, ok := findOpenLigaMatch(provider, openLiga)
	if !ok || got.Team1.ID != 438 {
		t.Fatalf("did not match equivalent teams and kickoff: got=%+v ok=%t", got, ok)
	}
}

func TestFindOpenLigaMatchRejectsDifferentTeams(t *testing.T) {
	kickoff := time.Date(2026, time.December, 26, 12, 30, 0, 0, time.UTC)
	provider := providerMatch{
		UTCDate:  kickoff,
		HomeTeam: providerTeam{Name: "Aston Villa FC"},
		AwayTeam: providerTeam{Name: "Leeds United FC"},
	}
	openLiga := []openLigaMatch{{
		MatchDateTimeUTC: kickoff,
		Team1:            openLigaTeam{ID: 1, Name: "Aston Villa"},
		Team2:            openLigaTeam{ID: 2, Name: "Arsenal"},
	}}

	if _, ok := findOpenLigaMatch(provider, openLiga); ok {
		t.Fatal("matched a different away team")
	}
}

func TestNormalizeOpenLigaGoals(t *testing.T) {
	minute1, minute2 := 16, 26
	homeScore1, awayScore1 := 1, 0
	homeScore2, awayScore2 := 2, 0
	homeTeamID := int64(438)
	match := openLigaMatch{
		Team1: openLigaTeam{ID: homeTeamID, Name: "Aston Villa"},
		Team2: openLigaTeam{ID: 341, Name: "Leeds United"},
		Goals: []openLigaGoal{
			{
				Minute:        &minute1,
				Scorer:        "N. Jackson",
				ScoringTeamID: &homeTeamID,
				ScoreTeam1:    &homeScore1,
				ScoreTeam2:    &awayScore1,
			},
			{
				Minute:        &minute2,
				Scorer:        "I. Gruev",
				ScoringTeamID: &homeTeamID,
				ScoreTeam1:    &homeScore2,
				ScoreTeam2:    &awayScore2,
				IsOwnGoal:     true,
			},
		},
	}

	got := normalizeOpenLigaGoals(match)
	if len(got) != 2 {
		t.Fatalf("normalized %d goals, want 2", len(got))
	}
	if got[0].Scorer == nil || got[0].Scorer.Name != "N. Jackson" || got[0].Minute == nil || *got[0].Minute != 16 {
		t.Fatalf("first scorer was not normalized: %+v", got[0])
	}
	if got[1].Type != "OWN_GOAL" || got[1].Team.Name != "Aston Villa" {
		t.Fatalf("own goal was not normalized: %+v", got[1])
	}
}

func TestNormalizeOpenLigaMatchIncludesScoreGoalsAndNoDetailsLink(t *testing.T) {
	minute := 71
	homeAtGoal, awayAtGoal := 2, 1
	homeTeamID := int64(1)
	item := openLigaMatch{
		ID:               42,
		MatchDateTimeUTC: time.Date(2026, time.March, 14, 17, 30, 0, 0, time.UTC),
		MatchIsFinished:  true,
		Team1:            openLigaTeam{ID: 1, Name: "Team One", ShortName: "One", BadgeURL: "https://example.com/team-one.png"},
		Team2:            openLigaTeam{ID: 2, Name: "Team Two", ShortName: "Two", BadgeURL: "https://example.com/team-two.png"},
		Goals: []openLigaGoal{{
			Minute:        &minute,
			Scorer:        "Player One",
			ScoringTeamID: &homeTeamID,
			ScoreTeam1:    &homeAtGoal,
			ScoreTeam2:    &awayAtGoal,
		}},
		Results: []openLigaResult{
			{PointsTeam1: 2, PointsTeam2: 1, ResultOrderID: 2},
		},
		Location: openLigaLocation{City: "City", Stadium: "Stadium"},
	}

	got, err := normalizeOpenLigaMatch(item, leagueConfig{ID: "BL2", Name: "2. Bundesliga"}, time.Now().UTC())
	if err != nil {
		t.Fatalf("normalize OpenLigaDB match: %v", err)
	}
	if got.ID != "openligadb-42" || got.Status != "FINISHED" || got.League != "2. Bundesliga" {
		t.Fatalf("unexpected normalized match identity/status: %+v", got)
	}
	if got.HomeScore == nil || *got.HomeScore != 2 || got.AwayScore == nil || *got.AwayScore != 1 {
		t.Fatalf("unexpected normalized score: %+v", got)
	}
	if got.Venue != "Stadium" || got.DetailsAvailable {
		t.Fatalf("unexpected venue/details availability: %+v", got)
	}
	if got.HomeBadgeURL != "https://example.com/team-one.png" || got.AwayBadgeURL != "https://example.com/team-two.png" {
		t.Fatalf("team badges were not normalized: home=%q away=%q", got.HomeBadgeURL, got.AwayBadgeURL)
	}
	if len(got.Goals) != 1 || got.Goals[0].Scorer == nil || got.Goals[0].Scorer.Name != "Player One" {
		t.Fatalf("OpenLigaDB scorer was not normalized: %+v", got.Goals)
	}
}

func TestNormalizeLiveOpenLigaMatchShowsZeroZero(t *testing.T) {
	now := time.Date(2026, time.March, 14, 18, 0, 0, 0, time.UTC)
	got, err := normalizeOpenLigaMatch(openLigaMatch{
		ID:               43,
		MatchDateTimeUTC: now.Add(-30 * time.Minute),
		Team1:            openLigaTeam{Name: "Team One"},
		Team2:            openLigaTeam{Name: "Team Two"},
	}, leagueConfig{ID: "BL2", Name: "2. Bundesliga"}, now)
	if err != nil {
		t.Fatalf("normalize live OpenLigaDB match: %v", err)
	}
	if got.Status != "IN_PLAY" || got.HomeScore == nil || *got.HomeScore != 0 || got.AwayScore == nil || *got.AwayScore != 0 {
		t.Fatalf("live 0-0 score was not normalized: %+v", got)
	}
}

func TestOpenLigaSeasonYear(t *testing.T) {
	for _, test := range []struct {
		date time.Time
		want int
	}{
		{date: time.Date(2026, time.December, 26, 0, 0, 0, 0, time.UTC), want: 2026},
		{date: time.Date(2027, time.March, 1, 0, 0, 0, 0, time.UTC), want: 2026},
		{date: time.Date(2027, time.July, 1, 0, 0, 0, 0, time.UTC), want: 2027},
	} {
		if got := openLigaSeasonYear(test.date); got != test.want {
			t.Errorf("openLigaSeasonYear(%s) = %d, want %d", test.date.Format(time.DateOnly), got, test.want)
		}
	}
}

func TestOpenLigaCompetitionSeasonYear(t *testing.T) {
	juneDate := time.Date(2026, time.June, 11, 19, 0, 0, 0, time.UTC)
	if got := openLigaCompetitionSeasonYear(juneDate, "WC"); got != 2026 {
		t.Fatalf("World Cup season year = %d, want 2026", got)
	}
	if got := openLigaCompetitionSeasonYear(juneDate, "BL1"); got != 2025 {
		t.Fatalf("Bundesliga season year = %d, want 2025", got)
	}
}
