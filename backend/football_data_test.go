package main

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestNormalizeMatch(t *testing.T) {
	homeScore, awayScore, minute := 1, 0, 68
	var item providerMatch
	err := json.Unmarshal([]byte(`{
		"id": 12345,
		"utcDate": "2026-03-14T17:30:00Z",
		"competition": {"code": "PL"},
		"homeTeam": {"name": "Arsenal FC", "tla": "ARS", "crest": "https://example.com/arsenal.png", "formation": "4-3-3"},
		"awayTeam": {"name": "Liverpool FC", "tla": "LIV", "crest": "https://example.com/liverpool.png", "formation": "4-4-2"},
		"venue": "Emirates Stadium",
		"status": "IN_PLAY",
		"minute": 68,
		"score": {"fullTime": {"home": 1, "away": 0}},
		"goals": [{
			"minute": 42,
			"team": {"name": "Arsenal FC"},
			"scorer": {"name": "Bukayo Saka"},
			"assist": {"name": "Martin Ødegaard"},
			"score": {"home": 1, "away": 0}
		}]
	}`), &item)
	if err != nil {
		t.Fatalf("decode provider match: %v", err)
	}

	got, err := normalizeMatch(item, leagueConfig{ID: "PL", Name: "Premier League"})
	if err != nil {
		t.Fatalf("normalize match: %v", err)
	}
	if got.ID != "12345" || got.League != "Premier League" || got.HomeTeam != "Arsenal FC" || got.AwayTeam != "Liverpool FC" {
		t.Fatalf("unexpected normalized teams or league: %+v", got)
	}
	if got.HomeCode != "ARS" || got.AwayCode != "LIV" || got.Venue != "Emirates Stadium" {
		t.Fatalf("unexpected normalized details: %+v", got)
	}
	if got.HomeFormation != "4-3-3" || got.AwayFormation != "4-4-2" {
		t.Fatalf("unexpected team formations: %s, %s", got.HomeFormation, got.AwayFormation)
	}
	if !got.KickoffAt.Equal(time.Date(2026, time.March, 14, 17, 30, 0, 0, time.UTC)) {
		t.Fatalf("unexpected kickoff time: %s", got.KickoffAt)
	}
	if got.HomeBadgeURL != "https://example.com/arsenal.png" || got.AwayBadgeURL != "https://example.com/liverpool.png" {
		t.Fatalf("unexpected badge URLs: %+v", got)
	}
	if got.Status != "IN_PLAY" || got.Minute == nil || *got.Minute != minute ||
		got.HomeScore == nil || *got.HomeScore != homeScore || got.AwayScore == nil || *got.AwayScore != awayScore {
		t.Fatalf("unexpected live match details: %+v", got)
	}
	if !got.DetailsAvailable {
		t.Fatal("football-data.org match should expose match details")
	}
	if len(got.Goals) != 1 || got.Goals[0].Scorer == nil || got.Goals[0].Scorer.Name != "Bukayo Saka" {
		t.Fatalf("live match goals were not normalized: %+v", got.Goals)
	}
}

func TestNormalizeResultIncludesFullTimeScore(t *testing.T) {
	homeScore, awayScore := 2, 1
	item := providerMatch{
		ID:          9876,
		UTCDate:     time.Date(2026, time.December, 25, 20, 0, 0, 0, time.UTC),
		Competition: providerCompetition{Code: "CL"},
		HomeTeam:    providerTeam{Name: "Paris SG", TLA: "PSG"},
		AwayTeam:    providerTeam{Name: "Arsenal", TLA: "ARS"},
		Status:      "FINISHED",
		Score:       providerMatchScore{FullTime: providerScore{Home: &homeScore, Away: &awayScore}},
	}

	got, err := normalizeResult(item, leagueConfig{ID: "CL", Name: "Ligue des champions"})
	if err != nil {
		t.Fatalf("normalize result: %v", err)
	}
	if got.HomeScore == nil || *got.HomeScore != 2 || got.AwayScore == nil || *got.AwayScore != 1 {
		t.Fatalf("unexpected full-time score: %+v", got)
	}
}

func TestNormalizeResultRejectsUnfinishedMatch(t *testing.T) {
	_, err := normalizeResult(providerMatch{ID: 123, Status: "TIMED"}, leagueConfig{ID: "PL", Name: "Premier League"})
	if err == nil {
		t.Fatal("normalizeResult accepted a match that is not finished")
	}
}

func TestNormalizeMatchDetailsIncludesAvailableData(t *testing.T) {
	var item providerMatch
	err := json.Unmarshal([]byte(`{
		"id": 9876,
		"utcDate": "2026-12-25T20:00:00Z",
		"competition": {"code": "CL"},
		"status": "FINISHED",
		"attendance": 42000,
		"matchday": 3,
		"stage": "GROUP_STAGE",
		"group": "GROUP_A",
		"venue": "Parc des Princes",
		"homeTeam": {
			"name": "Paris SG",
			"formation": "4-3-3",
			"coach": {"name": "Coach One", "nationality": "France"},
			"lineup": [{"name": "Player One", "position": "Goalkeeper", "shirtNumber": 1}],
			"bench": [{"name": "Player Two", "position": "Forward", "shirtNumber": 9}],
			"statistics": {"ball_possession": 61, "shots": 12}
		},
		"awayTeam": {"name": "Arsenal", "formation": "4-2-3-1"},
		"score": {
			"winner": "HOME_TEAM",
			"duration": "REGULAR",
			"fullTime": {"home": 2, "away": 1},
			"halfTime": {"home": 1, "away": 0}
		},
		"goals": [{
			"minute": 54,
			"injuryTime": 2,
			"type": "REGULAR",
			"team": {"name": "Paris SG"},
			"scorer": {"name": "Player One"},
			"assist": {"name": "Player Two"},
			"score": {"home": 2, "away": 0}
		}],
		"penalties": [{"player": {"name": "Player Three"}, "team": {"name": "Arsenal"}, "scored": false}],
		"bookings": [{"minute": 68, "team": {"name": "Arsenal"}, "player": {"name": "Player Four"}, "card": "YELLOW"}],
		"substitutions": [{
			"minute": 75,
			"team": {"name": "Paris SG"},
			"playerOut": {"name": "Player Five"},
			"playerIn": {"name": "Player Six"}
		}],
		"referees": [{"name": "Referee One", "type": "REFEREE", "nationality": "France"}]
	}`), &item)
	if err != nil {
		t.Fatalf("decode provider match details: %v", err)
	}

	details, err := normalizeMatchDetails(item, leagueConfig{ID: "CL", Name: "Ligue des champions"})
	if err != nil {
		t.Fatalf("normalize match details: %v", err)
	}
	if details.Match.HomeFormation != "4-3-3" || details.Match.AwayFormation != "4-2-3-1" {
		t.Fatalf("unexpected normalized formations: %+v", details.Match)
	}
	if details.Attendance == nil || *details.Attendance != 42000 || details.Matchday == nil || *details.Matchday != 3 {
		t.Fatalf("match metadata not normalized: %+v", details)
	}
	if details.Score.HalfTime == nil || details.Score.HalfTime.Home == nil || *details.Score.HalfTime.Home != 1 {
		t.Fatalf("half-time score not normalized: %+v", details.Score)
	}
	if len(details.Goals) != 1 || details.Goals[0].Scorer == nil || details.Goals[0].Scorer.Name != "Player One" {
		t.Fatalf("goal details not normalized: %+v", details.Goals)
	}
	if len(details.Bookings) != 1 || details.Bookings[0].Player != "Player Four" {
		t.Fatalf("booking details not normalized: %+v", details.Bookings)
	}
	if len(details.Substitutions) != 1 || details.Substitutions[0].PlayerIn != "Player Six" {
		t.Fatalf("substitution details not normalized: %+v", details.Substitutions)
	}
	if len(details.HomeTeam.Lineup) != 1 || details.HomeTeam.Lineup[0].ShirtNumber == nil || *details.HomeTeam.Lineup[0].ShirtNumber != 1 {
		t.Fatalf("lineup not normalized: %+v", details.HomeTeam)
	}
	if details.HomeTeam.Statistics == nil || details.HomeTeam.Statistics.BallPossession == nil || *details.HomeTeam.Statistics.BallPossession != 61 {
		t.Fatalf("team statistics not normalized: %+v", details.HomeTeam.Statistics)
	}
	if len(details.Referees) != 1 || details.Referees[0].Role != "REFEREE" {
		t.Fatalf("referee details not normalized: %+v", details.Referees)
	}
}

func TestNormalizeMatchDetailsAllowsUpcomingMatchFormations(t *testing.T) {
	item := providerMatch{
		ID:          7654,
		UTCDate:     time.Date(2026, time.December, 27, 17, 0, 0, 0, time.UTC),
		Competition: providerCompetition{Code: "PL"},
		HomeTeam:    providerTeam{Name: "Arsenal", Formation: "4-3-3"},
		AwayTeam:    providerTeam{Name: "Liverpool", Formation: "4-2-3-1"},
		Status:      "TIMED",
	}

	details, err := normalizeMatchDetails(item, leagueConfig{ID: "PL", Name: "Premier League"})
	if err != nil {
		t.Fatalf("normalize upcoming match details: %v", err)
	}
	if details.Match.HomeFormation != "4-3-3" || details.Match.AwayFormation != "4-2-3-1" {
		t.Fatalf("upcoming formations were not normalized: %+v", details.Match)
	}
}

func TestNormalizeStanding(t *testing.T) {
	row := providerStanding{
		Position:       1,
		Team:           providerTeam{Name: "Bayern Munich", TLA: "FCB", Crest: "https://example.com/bayern.png"},
		Played:         32,
		Won:            24,
		Drawn:          5,
		Lost:           3,
		GoalDifference: 55,
		Points:         77,
	}

	got, err := normalizeStanding(row, "GROUP_A")
	if err != nil {
		t.Fatalf("normalize standing: %v", err)
	}
	want := standing{
		Position:       1,
		Group:          "GROUP_A",
		Team:           "Bayern Munich",
		TeamCode:       "FCB",
		Played:         32,
		Won:            24,
		Drawn:          5,
		Lost:           3,
		GoalDifference: 55,
		Points:         77,
		BadgeURL:       "https://example.com/bayern.png",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("normalized standing = %+v, want %+v", got, want)
	}
}

func TestTotalStandingsPrefersOverallTable(t *testing.T) {
	home := []providerStanding{{Position: 1, Team: providerTeam{Name: "Home leader"}}}
	totalA := []providerStanding{{Position: 1, Team: providerTeam{Name: "Group A leader"}}}
	totalB := []providerStanding{{Position: 1, Team: providerTeam{Name: "Group B leader"}}}
	got, err := totalStandings([]providerTable{
		{Group: "GROUP_A", Type: "HOME", Table: home},
		{Group: "GROUP_A", Type: "TOTAL", Table: totalA},
		{Group: "GROUP_B", Type: "TOTAL", Table: totalB},
	})
	if err != nil {
		t.Fatalf("select total standings: %v", err)
	}
	want := []groupedStanding{
		{Group: "GROUP_A", Row: totalA[0]},
		{Group: "GROUP_B", Row: totalB[0]},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("selected standings = %+v, want total tables %+v", got, want)
	}
}

func TestNormalizeCompetitionsIncludesEveryAccessibleCompetition(t *testing.T) {
	var response []providerCompetition
	err := json.Unmarshal([]byte(`[
		{"id": 2000, "code": "WC", "name": "FIFA World Cup", "area": {"name": "World"}},
		{"id": 2001, "code": "CL", "name": "UEFA Champions League", "emblem": "https://example.com/cl.png", "area": {"name": "Europe"}},
		{"id": 2021, "code": "PL", "name": "Premier League", "area": {"name": "England"}},
		{"id": 2152, "code": "CLI", "name": "Copa Libertadores", "area": {"name": "South America"}}
	]`), &response)
	if err != nil {
		t.Fatalf("decode competitions: %v", err)
	}
	leagues, err := normalizeCompetitions(response)
	if err != nil {
		t.Fatalf("normalize competitions: %v", err)
	}
	if len(leagues) != 4 {
		t.Fatalf("got %d competitions, want all 4 from provider", len(leagues))
	}
	league, ok := findLeague("CL", leagues)
	if !ok || league.Name != "Ligue des champions" || league.ProviderID != 2001 || league.Badge == "" {
		t.Fatalf("findLeague(CL) = %+v, %t", league, ok)
	}
	if got, ok := findLeague("Premier League", leagues); !ok || got.ID != "PL" {
		t.Fatalf("findLeague(Premier League) = %+v, %t", got, ok)
	}
	if got, ok := findLeague("CLI", leagues); !ok || got.Name != "Copa Libertadores" || got.Country != "Amérique du Sud" {
		t.Fatalf("findLeague(CLI) = %+v, %t", got, ok)
	}
	if !league.HasStandings || league.Source != footballDataSource {
		t.Fatalf("football-data.org competition is missing source/standings metadata: %+v", league)
	}
}

func TestMergeLeagueConfigsPrefersPrimaryCompetition(t *testing.T) {
	primary := []leagueConfig{{ID: "PL", Name: "Premier League", Source: footballDataSource, HasStandings: true}}
	supplemental := []leagueConfig{
		{ID: "PL", Name: "Premier League from OpenLigaDB", Source: openLigaDataSource},
		{ID: "BL2", Name: "2. Bundesliga", Source: openLigaDataSource},
	}

	got := mergeLeagueConfigs(primary, supplemental)
	if len(got) != 2 || got[0].Source != footballDataSource || got[1].ID != "BL2" {
		t.Fatalf("merged competitions = %+v, want primary PL and supplemental BL2", got)
	}
}

func TestFillMissingCompetitionBadgesUsesFallbackOnlyWhenNeeded(t *testing.T) {
	leagues := []leagueConfig{
		{ID: "BL2"},
		{ID: "CL", Badge: "https://provider.example/champions-league.png"},
		{ID: "UNKNOWN"},
	}

	fillMissingCompetitionBadges(leagues)

	if got, want := leagues[0].Badge, "https://media.api-sports.io/football/leagues/79.png"; got != want {
		t.Errorf("2. Bundesliga badge = %q, want %q", got, want)
	}
	if got, want := leagues[1].Badge, "https://provider.example/champions-league.png"; got != want {
		t.Errorf("provider badge = %q, want it to be preserved", got)
	}
	if leagues[2].Badge != "" {
		t.Errorf("unknown competition received unexpected badge %q", leagues[2].Badge)
	}
}

func TestUpcomingMatchDateWindowsRespectProviderLimit(t *testing.T) {
	windows := upcomingMatchDateWindows(time.Date(2026, time.December, 26, 15, 0, 0, 0, time.FixedZone("EAT", 3*60*60)))
	if len(windows) != 4 {
		t.Fatalf("got %d date windows, want 4", len(windows))
	}

	start, err := time.Parse("2006-01-02", windows[0].From)
	if err != nil {
		t.Fatalf("parse first date: %v", err)
	}
	for index, window := range windows {
		from, err := time.Parse("2006-01-02", window.From)
		if err != nil {
			t.Fatalf("parse window %d start: %v", index, err)
		}
		to, err := time.Parse("2006-01-02", window.To)
		if err != nil {
			t.Fatalf("parse window %d end: %v", index, err)
		}
		if days := int(to.Sub(from).Hours() / 24); days > 10 || days < 1 {
			t.Errorf("window %d spans %d days, expected 1 through 10", index, days)
		}
		if index > 0 && from.Format("2006-01-02") != windows[index-1].To {
			t.Errorf("window %d does not continue at the previous window's exclusive end", index)
		}
	}
	lastEnd, err := time.Parse("2006-01-02", windows[len(windows)-1].To)
	if err != nil {
		t.Fatalf("parse final date: %v", err)
	}
	if days := int(lastEnd.Sub(start).Hours() / 24); days != 31 {
		t.Fatalf("date windows cover %d days, want 31", days)
	}
}

func TestRecentMatchDateWindowsCoverPastMonthAndToday(t *testing.T) {
	windows := recentMatchDateWindows(time.Date(2026, time.December, 26, 15, 0, 0, 0, time.FixedZone("EAT", 3*60*60)))
	if len(windows) != 4 {
		t.Fatalf("got %d date windows, want 4", len(windows))
	}
	first, err := time.Parse("2006-01-02", windows[0].From)
	if err != nil {
		t.Fatalf("parse first date: %v", err)
	}
	last, err := time.Parse("2006-01-02", windows[len(windows)-1].To)
	if err != nil {
		t.Fatalf("parse final date: %v", err)
	}
	if days := int(last.Sub(first).Hours() / 24); days != 31 {
		t.Fatalf("date windows cover %d days, want 31", days)
	}
}

func TestLiveMatchDateWindowIncludesYesterdayAndToday(t *testing.T) {
	window := liveMatchDateWindow(time.Date(2026, time.January, 1, 0, 30, 0, 0, time.FixedZone("EAT", 3*60*60)))
	if window.From != "2025-12-30" || window.To != "2026-01-01" {
		t.Fatalf("live match window = %+v, want 2025-12-30 through exclusive 2026-01-01", window)
	}
}

func TestIsUpcomingMatchIncludesScheduledAndTimedOnly(t *testing.T) {
	for _, status := range []string{"SCHEDULED", "TIMED", "timed"} {
		if !isUpcomingMatch(status) {
			t.Errorf("isUpcomingMatch(%q) = false, want true", status)
		}
	}

	for _, status := range []string{"IN_PLAY", "FINISHED", "POSTPONED"} {
		if isUpcomingMatch(status) {
			t.Errorf("isUpcomingMatch(%q) = true, want false", status)
		}
	}
}

func TestIsLiveMatchIncludesPlayingAndPausedStatusesOnly(t *testing.T) {
	for _, status := range []string{"LIVE", "IN_PLAY", "PAUSED", "in_play"} {
		if !isLiveMatch(status) {
			t.Errorf("isLiveMatch(%q) = false, want true", status)
		}
	}
	for _, status := range []string{"SCHEDULED", "FINISHED", "POSTPONED"} {
		if isLiveMatch(status) {
			t.Errorf("isLiveMatch(%q) = true, want false", status)
		}
	}
}
