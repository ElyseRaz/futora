package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var errMissingFootballDataToken = errors.New("FOOTBALL_DATA_API_TOKEN is not configured")

const (
	footballDataSource = "football-data.org"
	openLigaDataSource = "OpenLigaDB"
)

type leagueConfig struct {
	ID                 string `json:"id"`
	Name               string `json:"name"`
	Country            string `json:"country"`
	Badge              string `json:"badge_url"`
	Source             string `json:"source"`
	HasStandings       bool   `json:"has_standings"`
	ProviderID         int    `json:"-"`
	OpenLigaShortcut   string `json:"-"`
	OpenLigaSeasonYear int    `json:"-"`
}

var competitionNames = map[string]string{
	"WC":  "Coupe du monde",
	"CL":  "Ligue des champions",
	"BL1": "Bundesliga",
	"DED": "Eredivisie",
	"BSA": "Brasileirão Série A",
	"CLI": "Copa Libertadores",
	"PD":  "La Liga",
	"FL1": "Ligue 1",
	"ELC": "Championship",
	"PPL": "Primeira Liga",
	"EC":  "Euro",
	"SA":  "Serie A",
	"PL":  "Premier League",
}

var countryNames = map[string]string{
	"Brazil":        "Brésil",
	"England":       "Angleterre",
	"France":        "France",
	"Germany":       "Allemagne",
	"Italy":         "Italie",
	"Netherlands":   "Pays-Bas",
	"Portugal":      "Portugal",
	"South America": "Amérique du Sud",
	"Spain":         "Espagne",
	"World":         "Monde",
	"Europe":        "Europe",
}

var fallbackCompetitionLogoIDs = map[string]int{
	"WC": 1, "CL": 2, "BL1": 78, "DED": 88, "BSA": 71, "CLI": 13,
	"PD": 140, "FL1": 61, "ELC": 40, "PPL": 94, "EC": 4, "SA": 135,
	"PL": 39, "BL2": 79, "BL3": 80, "DFB": 81, "EL": 3, "ECL": 848,
}

func fillMissingCompetitionBadges(leagues []leagueConfig) {
	for index := range leagues {
		if strings.TrimSpace(leagues[index].Badge) != "" {
			continue
		}
		if logoID, ok := fallbackCompetitionLogoIDs[leagues[index].ID]; ok {
			leagues[index].Badge = fmt.Sprintf("https://media.api-sports.io/football/leagues/%d.png", logoID)
		}
	}
}

type footballData struct {
	db      *sql.DB
	token   string
	client  *http.Client
	baseURL string
}

type match struct {
	ID               string      `json:"id"`
	League           string      `json:"league"`
	HomeTeam         string      `json:"home_team"`
	AwayTeam         string      `json:"away_team"`
	HomeCode         string      `json:"home_code"`
	AwayCode         string      `json:"away_code"`
	HomeFormation    string      `json:"home_formation,omitempty"`
	AwayFormation    string      `json:"away_formation,omitempty"`
	KickoffAt        time.Time   `json:"kickoff_at"`
	Venue            string      `json:"venue"`
	Status           string      `json:"status,omitempty"`
	Minute           *int        `json:"minute,omitempty"`
	HomeScore        *int        `json:"home_score,omitempty"`
	AwayScore        *int        `json:"away_score,omitempty"`
	Goals            []matchGoal `json:"goals,omitempty"`
	HomeBadgeURL     string      `json:"home_badge_url,omitempty"`
	AwayBadgeURL     string      `json:"away_badge_url,omitempty"`
	DetailsAvailable bool        `json:"details_available"`
}

type standing struct {
	Position       int    `json:"position"`
	Group          string `json:"group,omitempty"`
	Team           string `json:"team"`
	TeamCode       string `json:"team_code"`
	Played         int    `json:"played"`
	Won            int    `json:"won"`
	Drawn          int    `json:"drawn"`
	Lost           int    `json:"lost"`
	GoalDifference int    `json:"goal_difference"`
	Points         int    `json:"points"`
	BadgeURL       string `json:"badge_url,omitempty"`
}

type matchesResponse struct {
	Matches json.RawMessage `json:"matches"`
}

type providerMatch struct {
	ID            int64                  `json:"id"`
	UTCDate       time.Time              `json:"utcDate"`
	Competition   providerCompetition    `json:"competition"`
	HomeTeam      providerTeam           `json:"homeTeam"`
	AwayTeam      providerTeam           `json:"awayTeam"`
	Status        string                 `json:"status"`
	Minute        *int                   `json:"minute"`
	Attendance    *int                   `json:"attendance"`
	Matchday      *int                   `json:"matchday"`
	Stage         string                 `json:"stage"`
	Group         string                 `json:"group"`
	Score         providerMatchScore     `json:"score"`
	Venue         string                 `json:"venue"`
	Goals         []providerGoal         `json:"goals"`
	Penalties     []providerPenalty      `json:"penalties"`
	Bookings      []providerBooking      `json:"bookings"`
	Substitutions []providerSubstitution `json:"substitutions"`
	Referees      []providerReferee      `json:"referees"`
}

type providerMatchScore struct {
	Winner      string         `json:"winner"`
	Duration    string         `json:"duration"`
	FullTime    providerScore  `json:"fullTime"`
	HalfTime    *providerScore `json:"halfTime"`
	RegularTime *providerScore `json:"regularTime"`
	ExtraTime   *providerScore `json:"extraTime"`
	Penalties   *providerScore `json:"penalties"`
}

type providerScore struct {
	Home *int `json:"home"`
	Away *int `json:"away"`
}

type standingsResponse struct {
	Standings []providerTable `json:"standings"`
}

type providerTable struct {
	Group string             `json:"group"`
	Type  string             `json:"type"`
	Table []providerStanding `json:"table"`
}

type groupedStanding struct {
	Group string
	Row   providerStanding
}

type providerStanding struct {
	Position       int          `json:"position"`
	Team           providerTeam `json:"team"`
	Played         int          `json:"playedGames"`
	Won            int          `json:"won"`
	Drawn          int          `json:"draw"`
	Lost           int          `json:"lost"`
	GoalDifference int          `json:"goalDifference"`
	Points         int          `json:"points"`
}

type providerTeam struct {
	Name       string              `json:"name"`
	TLA        string              `json:"tla"`
	ShortName  string              `json:"shortName"`
	Crest      string              `json:"crest"`
	Formation  string              `json:"formation"`
	Coach      *providerCoach      `json:"coach"`
	Lineup     []providerPlayer    `json:"lineup"`
	Bench      []providerPlayer    `json:"bench"`
	Statistics *providerStatistics `json:"statistics"`
}

type providerCoach struct {
	Name        string `json:"name"`
	Nationality string `json:"nationality"`
}

type providerPlayer struct {
	Name        string  `json:"name"`
	Position    *string `json:"position"`
	ShirtNumber *int    `json:"shirtNumber"`
}

type providerPerson struct {
	Name string `json:"name"`
}

type providerGoal struct {
	Minute     *int            `json:"minute"`
	InjuryTime *int            `json:"injuryTime"`
	Type       string          `json:"type"`
	Team       providerTeam    `json:"team"`
	Scorer     *providerPerson `json:"scorer"`
	Assist     *providerPerson `json:"assist"`
	Score      providerScore   `json:"score"`
}

type providerPenalty struct {
	Player *providerPerson `json:"player"`
	Team   providerTeam    `json:"team"`
	Scored *bool           `json:"scored"`
}

type providerBooking struct {
	Minute *int           `json:"minute"`
	Team   providerTeam   `json:"team"`
	Player providerPerson `json:"player"`
	Card   string         `json:"card"`
}

type providerSubstitution struct {
	Minute    *int           `json:"minute"`
	Team      providerTeam   `json:"team"`
	PlayerOut providerPerson `json:"playerOut"`
	PlayerIn  providerPerson `json:"playerIn"`
}

type providerReferee struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Nationality string `json:"nationality"`
}

type providerStatistics struct {
	CornerKicks    *int     `json:"corner_kicks"`
	FreeKicks      *int     `json:"free_kicks"`
	GoalKicks      *int     `json:"goal_kicks"`
	Offsides       *int     `json:"offsides"`
	Fouls          *int     `json:"fouls"`
	BallPossession *float64 `json:"ball_possession"`
	Saves          *int     `json:"saves"`
	ThrowIns       *int     `json:"throw_ins"`
	Shots          *int     `json:"shots"`
	ShotsOnGoal    *int     `json:"shots_on_goal"`
	ShotsOffGoal   *int     `json:"shots_off_goal"`
	YellowCards    *int     `json:"yellow_cards"`
	YellowRedCards *int     `json:"yellow_red_cards"`
	RedCards       *int     `json:"red_cards"`
}

type matchDetail struct {
	Match         match               `json:"match"`
	Stage         string              `json:"stage,omitempty"`
	Group         string              `json:"group,omitempty"`
	Matchday      *int                `json:"matchday,omitempty"`
	Attendance    *int                `json:"attendance,omitempty"`
	Score         matchScore          `json:"score"`
	HomeTeam      matchTeamDetails    `json:"home_team"`
	AwayTeam      matchTeamDetails    `json:"away_team"`
	Goals         []matchGoal         `json:"goals"`
	Penalties     []matchPenalty      `json:"penalties"`
	Bookings      []matchBooking      `json:"bookings"`
	Substitutions []matchSubstitution `json:"substitutions"`
	Referees      []matchReferee      `json:"referees"`
}

type matchScore struct {
	Winner      string     `json:"winner,omitempty"`
	Duration    string     `json:"duration,omitempty"`
	FullTime    scorePair  `json:"full_time"`
	HalfTime    *scorePair `json:"half_time,omitempty"`
	RegularTime *scorePair `json:"regular_time,omitempty"`
	ExtraTime   *scorePair `json:"extra_time,omitempty"`
	Penalties   *scorePair `json:"penalties,omitempty"`
}

type scorePair struct {
	Home *int `json:"home"`
	Away *int `json:"away"`
}

type matchTeamDetails struct {
	Formation  string           `json:"formation,omitempty"`
	Coach      *matchCoach      `json:"coach,omitempty"`
	Lineup     []matchPlayer    `json:"lineup"`
	Bench      []matchPlayer    `json:"bench"`
	Statistics *matchStatistics `json:"statistics,omitempty"`
}

type matchCoach struct {
	Name        string `json:"name"`
	Nationality string `json:"nationality,omitempty"`
}

type matchPlayer struct {
	Name        string  `json:"name"`
	Position    *string `json:"position,omitempty"`
	ShirtNumber *int    `json:"shirt_number,omitempty"`
}

type matchGoal struct {
	Minute     *int         `json:"minute,omitempty"`
	InjuryTime *int         `json:"injury_time,omitempty"`
	Type       string       `json:"type,omitempty"`
	Team       string       `json:"team"`
	Scorer     *matchPerson `json:"scorer,omitempty"`
	Assist     *matchPerson `json:"assist,omitempty"`
	Score      scorePair    `json:"score"`
}

type matchPenalty struct {
	Player *matchPerson `json:"player,omitempty"`
	Team   string       `json:"team,omitempty"`
	Scored *bool        `json:"scored,omitempty"`
}

type matchBooking struct {
	Minute *int   `json:"minute,omitempty"`
	Team   string `json:"team"`
	Player string `json:"player"`
	Card   string `json:"card"`
}

type matchSubstitution struct {
	Minute    *int   `json:"minute,omitempty"`
	Team      string `json:"team"`
	PlayerOut string `json:"player_out"`
	PlayerIn  string `json:"player_in"`
}

type matchPerson struct {
	Name string `json:"name"`
}

type matchReferee struct {
	Name        string `json:"name"`
	Role        string `json:"role,omitempty"`
	Nationality string `json:"nationality,omitempty"`
}

type matchStatistics struct {
	CornerKicks    *int     `json:"corner_kicks,omitempty"`
	FreeKicks      *int     `json:"free_kicks,omitempty"`
	GoalKicks      *int     `json:"goal_kicks,omitempty"`
	Offsides       *int     `json:"offsides,omitempty"`
	Fouls          *int     `json:"fouls,omitempty"`
	BallPossession *float64 `json:"ball_possession,omitempty"`
	Saves          *int     `json:"saves,omitempty"`
	ThrowIns       *int     `json:"throw_ins,omitempty"`
	Shots          *int     `json:"shots,omitempty"`
	ShotsOnGoal    *int     `json:"shots_on_goal,omitempty"`
	ShotsOffGoal   *int     `json:"shots_off_goal,omitempty"`
	YellowCards    *int     `json:"yellow_cards,omitempty"`
	YellowRedCards *int     `json:"yellow_red_cards,omitempty"`
	RedCards       *int     `json:"red_cards,omitempty"`
}

type competitionsResponse struct {
	Competitions json.RawMessage `json:"competitions"`
}

type providerCompetition struct {
	ID     int          `json:"id"`
	Name   string       `json:"name"`
	Code   string       `json:"code"`
	Emblem string       `json:"emblem"`
	Area   providerArea `json:"area"`
}

type providerArea struct {
	Name string `json:"name"`
}

type matchDateWindow struct {
	From string
	To   string
}

func newFootballData(db *sql.DB, token string) *footballData {
	return &footballData{
		db:      db,
		token:   token,
		client:  &http.Client{Timeout: 12 * time.Second},
		baseURL: "https://api.football-data.org/v4",
	}
}

func (s *server) listLeagues(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	leagues, stale, err := s.provider.leagues(ctx)
	if err != nil {
		log.Printf("load competitions: %v", err)
		writeProviderError(w, err)
		return
	}

	openLigaLeagues, staleOpenLiga := s.supplementalOpenLigaLeagues(ctx, leagues)
	leagues = mergeLeagueConfigs(leagues, openLigaLeagues)
	fillMissingCompetitionBadges(leagues)
	setStaleHeader(w, stale || staleOpenLiga)
	writeJSON(w, http.StatusOK, leagues)
}

func (s *server) listMatches(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 18*time.Second)
	defer cancel()

	leagues, staleLeagues, err := s.provider.leagues(ctx)
	if err != nil {
		log.Printf("load competitions for upcoming matches: %v", err)
		writeProviderError(w, err)
		return
	}
	now := time.Now().UTC()
	openLigaLeagues, staleOpenLigaLeagues := s.supplementalOpenLigaLeagues(ctx, leagues)
	allLeagues := mergeLeagueConfigs(leagues, openLigaLeagues)
	if len(allLeagues) == 0 {
		setStaleHeader(w, staleLeagues || staleOpenLigaLeagues)
		writeJSON(w, http.StatusOK, []match{})
		return
	}

	leagueByCode := make(map[string]leagueConfig, len(allLeagues))
	for _, league := range allLeagues {
		leagueByCode[league.ID] = league
	}
	var providerMatches []providerMatch
	var staleMatches bool
	if len(leagues) > 0 {
		providerMatches, staleMatches, err = s.provider.fetchMatches(ctx, leagues, upcomingMatchDateWindows(now), "")
		if err != nil {
			log.Printf("load upcoming matches: %v", err)
			writeProviderError(w, err)
			return
		}
	}

	matches := make([]match, 0, len(providerMatches))
	for _, item := range providerMatches {
		if !isUpcomingMatch(item.Status) {
			continue
		}
		league, ok := leagueByCode[item.Competition.Code]
		if !ok {
			log.Printf("normalize upcoming matches: unknown competition code %q", item.Competition.Code)
			writeError(w, http.StatusBadGateway, "invalid matches response from provider")
			return
		}
		normalized, err := normalizeMatch(item, league)
		if err != nil {
			log.Printf("normalize upcoming matches: %v", err)
			writeError(w, http.StatusBadGateway, "invalid matches response from provider")
			return
		}
		matches = append(matches, normalized)
	}
	openLigaMatches, staleOpenLigaMatches, openLigaErr := s.supplementalOpenLigaMatches(ctx, openLigaLeagues, openLigaUpcoming, now)
	if openLigaErr != nil {
		log.Printf("load upcoming OpenLigaDB matches: %v", openLigaErr)
	}
	matches = append(matches, openLigaMatches...)
	sort.Slice(matches, func(i, j int) bool {
		return matches[i].KickoffAt.Before(matches[j].KickoffAt)
	})
	setStaleHeader(w, staleLeagues || staleMatches || staleOpenLigaLeagues || staleOpenLigaMatches)
	writeJSON(w, http.StatusOK, matches)
}

func (s *server) listResults(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 18*time.Second)
	defer cancel()

	leagues, staleLeagues, err := s.provider.leagues(ctx)
	if err != nil {
		log.Printf("load competitions for results: %v", err)
		writeProviderError(w, err)
		return
	}
	now := time.Now().UTC()
	openLigaLeagues, staleOpenLigaLeagues := s.supplementalOpenLigaLeagues(ctx, leagues)
	allLeagues := mergeLeagueConfigs(leagues, openLigaLeagues)
	if len(allLeagues) == 0 {
		setStaleHeader(w, staleLeagues || staleOpenLigaLeagues)
		writeJSON(w, http.StatusOK, []match{})
		return
	}

	leagueByCode := make(map[string]leagueConfig, len(allLeagues))
	for _, league := range allLeagues {
		leagueByCode[league.ID] = league
	}
	var providerMatches []providerMatch
	var staleMatches bool
	if len(leagues) > 0 {
		providerMatches, staleMatches, err = s.provider.fetchMatches(ctx, leagues, recentMatchDateWindows(now), "FINISHED")
		if err != nil {
			log.Printf("load recent match results: %v", err)
			writeProviderError(w, err)
			return
		}
	}
	staleGoals := s.supplementGoalScorers(ctx, providerMatches)

	results := make([]match, 0, len(providerMatches))
	for _, item := range providerMatches {
		if !isFinishedMatch(item.Status) {
			continue
		}
		league, ok := leagueByCode[item.Competition.Code]
		if !ok {
			log.Printf("normalize match results: unknown competition code %q", item.Competition.Code)
			writeError(w, http.StatusBadGateway, "invalid match results response from provider")
			return
		}
		normalized, err := normalizeResult(item, league)
		if err != nil {
			log.Printf("normalize match results: %v", err)
			writeError(w, http.StatusBadGateway, "invalid match results response from provider")
			return
		}
		results = append(results, normalized)
	}
	openLigaMatches, staleOpenLigaMatches, openLigaErr := s.supplementalOpenLigaMatches(ctx, openLigaLeagues, openLigaResults, now)
	if openLigaErr != nil {
		log.Printf("load OpenLigaDB results: %v", openLigaErr)
	}
	results = append(results, openLigaMatches...)
	sort.Slice(results, func(i, j int) bool {
		return results[i].KickoffAt.After(results[j].KickoffAt)
	})
	setStaleHeader(w, staleLeagues || staleMatches || staleGoals || staleOpenLigaLeagues || staleOpenLigaMatches)
	writeJSON(w, http.StatusOK, results)
}

func (s *server) listLiveMatches(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 18*time.Second)
	defer cancel()

	leagues, staleLeagues, err := s.provider.leagues(ctx)
	if err != nil {
		log.Printf("load competitions for live matches: %v", err)
		writeProviderError(w, err)
		return
	}
	now := time.Now().UTC()
	openLigaLeagues, staleOpenLigaLeagues := s.supplementalOpenLigaLeagues(ctx, leagues)
	allLeagues := mergeLeagueConfigs(leagues, openLigaLeagues)
	if len(allLeagues) == 0 {
		setStaleHeader(w, staleLeagues || staleOpenLigaLeagues)
		writeJSON(w, http.StatusOK, []match{})
		return
	}

	leagueByCode := make(map[string]leagueConfig, len(allLeagues))
	for _, league := range allLeagues {
		leagueByCode[league.ID] = league
	}
	var providerMatches []providerMatch
	var staleMatches bool
	if len(leagues) > 0 {
		providerMatches, staleMatches, err = s.provider.fetchMatchesWithCacheTTL(
			ctx,
			leagues,
			[]matchDateWindow{liveMatchDateWindow(now)},
			"",
			30*time.Second,
		)
		if err != nil {
			log.Printf("load live matches: %v", err)
			writeProviderError(w, err)
			return
		}
	}
	liveProviderMatches := make([]providerMatch, 0, len(providerMatches))
	for _, item := range providerMatches {
		if isLiveMatch(item.Status) {
			liveProviderMatches = append(liveProviderMatches, item)
		}
	}
	staleGoals := s.supplementGoalScorers(ctx, liveProviderMatches)

	liveMatches := make([]match, 0, len(liveProviderMatches))
	for _, item := range liveProviderMatches {
		league, ok := leagueByCode[item.Competition.Code]
		if !ok {
			log.Printf("normalize live matches: unknown competition code %q", item.Competition.Code)
			writeError(w, http.StatusBadGateway, "invalid live matches response from provider")
			return
		}
		normalized, err := normalizeMatch(item, league)
		if err != nil {
			log.Printf("normalize live matches: %v", err)
			writeError(w, http.StatusBadGateway, "invalid live matches response from provider")
			return
		}
		liveMatches = append(liveMatches, normalized)
	}
	openLigaMatches, staleOpenLigaMatches, openLigaErr := s.supplementalOpenLigaMatches(ctx, openLigaLeagues, openLigaLive, now)
	if openLigaErr != nil {
		log.Printf("load live OpenLigaDB matches: %v", openLigaErr)
	}
	liveMatches = append(liveMatches, openLigaMatches...)
	sort.Slice(liveMatches, func(i, j int) bool {
		return liveMatches[i].KickoffAt.Before(liveMatches[j].KickoffAt)
	})
	setStaleHeader(w, staleLeagues || staleMatches || staleGoals || staleOpenLigaLeagues || staleOpenLigaMatches)
	writeJSON(w, http.StatusOK, liveMatches)
}

func (s *server) getMatchDetails(w http.ResponseWriter, r *http.Request) {
	matchID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || matchID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid match id")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	leagues, staleLeagues, err := s.provider.leagues(ctx)
	if err != nil {
		log.Printf("load competitions for match details: %v", err)
		writeProviderError(w, err)
		return
	}

	payload, staleMatch, err := s.provider.getWithCacheTTL(ctx, fmt.Sprintf("/matches?ids=%d", matchID), 30*time.Second)
	if err != nil {
		log.Printf("load match details for %d: %v", matchID, err)
		writeProviderError(w, err)
		return
	}
	providerMatches, err := decodeMatches(payload)
	if err != nil {
		log.Printf("decode match details for %d: %v", matchID, err)
		writeError(w, http.StatusBadGateway, "invalid match details response from provider")
		return
	}
	if len(providerMatches) == 0 {
		writeError(w, http.StatusNotFound, "match not found")
		return
	}
	item := providerMatches[0]
	if item.ID != matchID {
		log.Printf("decode match details: requested match %d but provider returned %d", matchID, item.ID)
		writeError(w, http.StatusBadGateway, "invalid match details response from provider")
		return
	}
	staleGoals := s.supplementGoalScorers(ctx, providerMatches[:1])
	item = providerMatches[0]
	league, ok := findLeague(item.Competition.Code, leagues)
	if !ok {
		log.Printf("normalize match details: unknown competition code %q", item.Competition.Code)
		writeError(w, http.StatusBadGateway, "invalid match details response from provider")
		return
	}
	details, err := normalizeMatchDetails(item, league)
	if err != nil {
		log.Printf("normalize match details for %d: %v", matchID, err)
		writeError(w, http.StatusBadGateway, "invalid match details response from provider")
		return
	}
	setStaleHeader(w, staleLeagues || staleMatch || staleGoals)
	writeJSON(w, http.StatusOK, details)
}

func (s *server) supplementGoalScorers(ctx context.Context, matches []providerMatch) bool {
	if len(matches) == 0 {
		return false
	}
	var stale bool
	if s.apiFootball != nil {
		apiFootballStale, err := s.apiFootball.enrichGoals(ctx, matches)
		stale = stale || apiFootballStale
		if err != nil {
			log.Printf("supplement goal scorers from APIfootball.com: %v", err)
		}
	}
	if s.openLiga != nil {
		openLigaStale, err := s.openLiga.enrichGoals(ctx, matches)
		stale = stale || openLigaStale
		if err != nil {
			log.Printf("supplement goal scorers from OpenLigaDB: %v", err)
		}
	}
	return stale
}

func (s *server) supplementalOpenLigaLeagues(ctx context.Context, primary []leagueConfig) ([]leagueConfig, bool) {
	if s.openLiga == nil {
		return nil, false
	}
	openLigaCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	leagues, stale, err := s.openLiga.availableCompetitions(openLigaCtx, time.Now().UTC())
	if err != nil {
		log.Printf("load OpenLigaDB competitions: %v", err)
	}
	return missingLeagueConfigs(primary, leagues), stale
}

func (s *server) supplementalOpenLigaMatches(ctx context.Context, leagues []leagueConfig, mode openLigaMatchMode, now time.Time) ([]match, bool, error) {
	if s.openLiga == nil || len(leagues) == 0 {
		return nil, false, nil
	}
	openLigaCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	return s.openLiga.matches(openLigaCtx, leagues, mode, now)
}

func mergeLeagueConfigs(primary, supplemental []leagueConfig) []leagueConfig {
	merged := append([]leagueConfig(nil), primary...)
	seen := make(map[string]struct{}, len(primary))
	for _, league := range primary {
		seen[league.ID] = struct{}{}
	}
	for _, league := range supplemental {
		if _, exists := seen[league.ID]; exists {
			continue
		}
		seen[league.ID] = struct{}{}
		merged = append(merged, league)
	}
	return merged
}

func missingLeagueConfigs(primary, candidates []leagueConfig) []leagueConfig {
	seen := make(map[string]struct{}, len(primary))
	for _, league := range primary {
		seen[league.ID] = struct{}{}
	}
	missing := make([]leagueConfig, 0, len(candidates))
	for _, league := range candidates {
		if _, exists := seen[league.ID]; exists {
			continue
		}
		seen[league.ID] = struct{}{}
		missing = append(missing, league)
	}
	return missing
}

func (s *server) listStandings(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	leagues, staleLeagues, err := s.provider.leagues(ctx)
	if err != nil {
		log.Printf("load competitions for standings: %v", err)
		writeProviderError(w, err)
		return
	}
	league, ok := findLeague(r.URL.Query().Get("league"), leagues)
	if !ok {
		writeError(w, http.StatusBadRequest, "unsupported competition")
		return
	}
	payload, stale, err := s.provider.get(ctx, "/competitions/"+league.ID+"/standings")
	if err != nil {
		log.Printf("load standings for %s: %v", league.Name, err)
		writeProviderError(w, err)
		return
	}

	var response standingsResponse
	if err := json.Unmarshal(payload, &response); err != nil {
		log.Printf("decode standings for %s: %v", league.Name, err)
		writeError(w, http.StatusBadGateway, "invalid standings response from provider")
		return
	}
	table, err := totalStandings(response.Standings)
	if err != nil {
		log.Printf("select standings table for %s: %v", league.Name, err)
		writeError(w, http.StatusBadGateway, "invalid standings response from provider")
		return
	}

	items := make([]standing, 0, len(table))
	for _, row := range table {
		item, err := normalizeStanding(row.Row, row.Group)
		if err != nil {
			log.Printf("normalize standings for %s: %v", league.Name, err)
			writeError(w, http.StatusBadGateway, "invalid standings response from provider")
			return
		}
		items = append(items, item)
	}
	setStaleHeader(w, staleLeagues || stale)
	writeJSON(w, http.StatusOK, items)
}

func (f *footballData) leagues(ctx context.Context) ([]leagueConfig, bool, error) {
	payload, stale, err := f.get(ctx, "/competitions")
	if err != nil {
		return nil, false, err
	}
	var response competitionsResponse
	if err := json.Unmarshal(payload, &response); err != nil {
		return nil, false, fmt.Errorf("decode football-data.org competitions: %w", err)
	}
	if len(response.Competitions) == 0 {
		return nil, false, errors.New("football-data.org response is missing competitions")
	}
	var competitions []providerCompetition
	if !bytes.Equal(response.Competitions, []byte("null")) {
		if err := json.Unmarshal(response.Competitions, &competitions); err != nil {
			return nil, false, fmt.Errorf("decode football-data.org competitions list: %w", err)
		}
	}
	leagues, err := normalizeCompetitions(competitions)
	if err != nil {
		return nil, false, err
	}
	return leagues, stale, nil
}

func (f *footballData) get(ctx context.Context, endpoint string) ([]byte, bool, error) {
	return f.getWithCacheTTL(ctx, endpoint, 5*time.Minute)
}

func (f *footballData) getWithCacheTTL(ctx context.Context, endpoint string, ttl time.Duration) ([]byte, bool, error) {
	cacheKey := "football-data.org:" + endpoint
	var cached []byte
	var fresh bool
	err := f.db.QueryRowContext(ctx, `
		SELECT payload, fetched_at > NOW() - ($2::double precision * INTERVAL '1 second')
		FROM provider_cache
		WHERE cache_key = $1`, cacheKey, int64(ttl.Seconds())).Scan(&cached, &fresh)
	if err == nil && fresh {
		return cached, false, nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, false, fmt.Errorf("read provider cache: %w", err)
	}
	if f.token == "" {
		return cachedOnError(cached, errMissingFootballDataToken)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.baseURL+endpoint, nil)
	if err != nil {
		return cachedOnError(cached, fmt.Errorf("create football-data.org request: %w", err))
	}
	req.Header.Set("X-Auth-Token", f.token)
	req.Header.Set("Accept", "application/json")

	response, err := f.client.Do(req)
	if err != nil {
		return cachedOnError(cached, fmt.Errorf("request football-data.org: %w", err))
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return cachedOnError(cached, fmt.Errorf("football-data.org returned HTTP %d", response.StatusCode))
	}

	body, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	if err != nil {
		return cachedOnError(cached, fmt.Errorf("read football-data.org response: %w", err))
	}
	if !json.Valid(body) {
		return cachedOnError(cached, errors.New("football-data.org returned invalid JSON"))
	}
	if _, err := f.db.ExecContext(ctx, `
		INSERT INTO provider_cache (cache_key, payload, fetched_at)
		VALUES ($1, $2::jsonb, NOW())
		ON CONFLICT (cache_key) DO UPDATE
		SET payload = EXCLUDED.payload, fetched_at = EXCLUDED.fetched_at`, cacheKey, string(body)); err != nil {
		return nil, false, fmt.Errorf("write provider cache: %w", err)
	}
	return body, false, nil
}

func (f *footballData) fetchMatches(ctx context.Context, leagues []leagueConfig, windows []matchDateWindow, status string) ([]providerMatch, bool, error) {
	return f.fetchMatchesWithCacheTTL(ctx, leagues, windows, status, 5*time.Minute)
}

func (f *footballData) fetchMatchesWithCacheTTL(ctx context.Context, leagues []leagueConfig, windows []matchDateWindow, status string, ttl time.Duration) ([]providerMatch, bool, error) {
	providerIDs := make([]string, 0, len(leagues))
	for _, league := range leagues {
		providerIDs = append(providerIDs, fmt.Sprintf("%d", league.ProviderID))
	}

	type result struct {
		matches []providerMatch
		stale   bool
		err     error
	}
	results := make(chan result, len(windows))
	for _, window := range windows {
		go func(window matchDateWindow) {
			filters := url.Values{
				"competitions": {strings.Join(providerIDs, ",")},
				"dateFrom":     {window.From},
				"dateTo":       {window.To},
			}
			if status != "" {
				filters.Set("status", status)
			}
			payload, stale, err := f.getWithCacheTTL(ctx, "/matches?"+filters.Encode(), ttl)
			if err != nil {
				results <- result{err: fmt.Errorf("load matches from %s to %s: %w", window.From, window.To, err)}
				return
			}
			matches, err := decodeMatches(payload)
			results <- result{matches: matches, stale: stale, err: err}
		}(window)
	}

	matches := make([]providerMatch, 0)
	var stale bool
	var firstErr error
	for range windows {
		item := <-results
		if item.err != nil {
			if firstErr == nil {
				firstErr = item.err
			}
			continue
		}
		matches = append(matches, item.matches...)
		stale = stale || item.stale
	}
	if firstErr != nil {
		return nil, false, firstErr
	}
	return matches, stale, nil
}

func normalizeMatch(item providerMatch, league leagueConfig) (match, error) {
	if item.ID <= 0 || item.UTCDate.IsZero() || item.Competition.Code != league.ID || item.HomeTeam.Name == "" || item.AwayTeam.Name == "" {
		return match{}, fmt.Errorf("match %d is missing an id, kickoff, or team name", item.ID)
	}
	return match{
		ID:               fmt.Sprintf("%d", item.ID),
		League:           league.Name,
		HomeTeam:         item.HomeTeam.Name,
		AwayTeam:         item.AwayTeam.Name,
		HomeCode:         teamCode(item.HomeTeam.TLA, item.HomeTeam.Name),
		AwayCode:         teamCode(item.AwayTeam.TLA, item.AwayTeam.Name),
		HomeFormation:    item.HomeTeam.Formation,
		AwayFormation:    item.AwayTeam.Formation,
		KickoffAt:        item.UTCDate.UTC(),
		Venue:            item.Venue,
		Status:           item.Status,
		Minute:           item.Minute,
		HomeScore:        item.Score.FullTime.Home,
		AwayScore:        item.Score.FullTime.Away,
		Goals:            normalizeGoals(item.Goals),
		HomeBadgeURL:     item.HomeTeam.Crest,
		AwayBadgeURL:     item.AwayTeam.Crest,
		DetailsAvailable: true,
	}, nil
}

func normalizeResult(item providerMatch, league leagueConfig) (match, error) {
	if !isFinishedMatch(item.Status) {
		return match{}, fmt.Errorf("match %d is not finished", item.ID)
	}
	normalized, err := normalizeMatch(item, league)
	if err != nil {
		return match{}, err
	}
	normalized.HomeScore = item.Score.FullTime.Home
	normalized.AwayScore = item.Score.FullTime.Away
	return normalized, nil
}

func normalizeMatchDetails(item providerMatch, league leagueConfig) (matchDetail, error) {
	normalized, err := normalizeMatch(item, league)
	if err != nil {
		return matchDetail{}, err
	}

	details := matchDetail{
		Match:         normalized,
		Stage:         item.Stage,
		Group:         item.Group,
		Matchday:      item.Matchday,
		Attendance:    item.Attendance,
		Score:         normalizeMatchScore(item.Score),
		HomeTeam:      normalizeMatchTeam(item.HomeTeam),
		AwayTeam:      normalizeMatchTeam(item.AwayTeam),
		Goals:         normalizeGoals(item.Goals),
		Penalties:     make([]matchPenalty, 0, len(item.Penalties)),
		Bookings:      make([]matchBooking, 0, len(item.Bookings)),
		Substitutions: make([]matchSubstitution, 0, len(item.Substitutions)),
		Referees:      make([]matchReferee, 0, len(item.Referees)),
	}
	for _, penalty := range item.Penalties {
		details.Penalties = append(details.Penalties, matchPenalty{
			Player: normalizePerson(penalty.Player),
			Team:   penalty.Team.Name,
			Scored: penalty.Scored,
		})
	}
	for _, booking := range item.Bookings {
		details.Bookings = append(details.Bookings, matchBooking{
			Minute: booking.Minute,
			Team:   booking.Team.Name,
			Player: booking.Player.Name,
			Card:   booking.Card,
		})
	}
	for _, substitution := range item.Substitutions {
		details.Substitutions = append(details.Substitutions, matchSubstitution{
			Minute:    substitution.Minute,
			Team:      substitution.Team.Name,
			PlayerOut: substitution.PlayerOut.Name,
			PlayerIn:  substitution.PlayerIn.Name,
		})
	}
	for _, referee := range item.Referees {
		details.Referees = append(details.Referees, matchReferee{
			Name:        referee.Name,
			Role:        referee.Type,
			Nationality: referee.Nationality,
		})
	}
	return details, nil
}

func normalizeGoals(goals []providerGoal) []matchGoal {
	normalized := make([]matchGoal, 0, len(goals))
	for _, goal := range goals {
		normalized = append(normalized, matchGoal{
			Minute:     goal.Minute,
			InjuryTime: goal.InjuryTime,
			Type:       goal.Type,
			Team:       goal.Team.Name,
			Scorer:     normalizePerson(goal.Scorer),
			Assist:     normalizePerson(goal.Assist),
			Score:      normalizeScorePair(goal.Score),
		})
	}
	return normalized
}

func normalizeMatchScore(score providerMatchScore) matchScore {
	return matchScore{
		Winner:      score.Winner,
		Duration:    score.Duration,
		FullTime:    normalizeScorePair(score.FullTime),
		HalfTime:    optionalScorePair(score.HalfTime),
		RegularTime: optionalScorePair(score.RegularTime),
		ExtraTime:   optionalScorePair(score.ExtraTime),
		Penalties:   optionalScorePair(score.Penalties),
	}
}

func normalizeScorePair(score providerScore) scorePair {
	return scorePair{Home: score.Home, Away: score.Away}
}

func optionalScorePair(score *providerScore) *scorePair {
	if score == nil {
		return nil
	}
	normalized := normalizeScorePair(*score)
	return &normalized
}

func normalizeMatchTeam(team providerTeam) matchTeamDetails {
	lineup := make([]matchPlayer, 0, len(team.Lineup))
	for _, player := range team.Lineup {
		lineup = append(lineup, normalizePlayer(player))
	}
	bench := make([]matchPlayer, 0, len(team.Bench))
	for _, player := range team.Bench {
		bench = append(bench, normalizePlayer(player))
	}
	var coach *matchCoach
	if team.Coach != nil {
		coach = &matchCoach{Name: team.Coach.Name, Nationality: team.Coach.Nationality}
	}
	return matchTeamDetails{
		Formation:  team.Formation,
		Coach:      coach,
		Lineup:     lineup,
		Bench:      bench,
		Statistics: normalizeStatistics(team.Statistics),
	}
}

func normalizePlayer(player providerPlayer) matchPlayer {
	return matchPlayer{Name: player.Name, Position: player.Position, ShirtNumber: player.ShirtNumber}
}

func normalizeStatistics(statistics *providerStatistics) *matchStatistics {
	if statistics == nil {
		return nil
	}
	return &matchStatistics{
		CornerKicks:    statistics.CornerKicks,
		FreeKicks:      statistics.FreeKicks,
		GoalKicks:      statistics.GoalKicks,
		Offsides:       statistics.Offsides,
		Fouls:          statistics.Fouls,
		BallPossession: statistics.BallPossession,
		Saves:          statistics.Saves,
		ThrowIns:       statistics.ThrowIns,
		Shots:          statistics.Shots,
		ShotsOnGoal:    statistics.ShotsOnGoal,
		ShotsOffGoal:   statistics.ShotsOffGoal,
		YellowCards:    statistics.YellowCards,
		YellowRedCards: statistics.YellowRedCards,
		RedCards:       statistics.RedCards,
	}
}

func normalizePerson(person *providerPerson) *matchPerson {
	if person == nil {
		return nil
	}
	return &matchPerson{Name: person.Name}
}

func decodeMatches(payload []byte) ([]providerMatch, error) {
	var response matchesResponse
	if err := json.Unmarshal(payload, &response); err != nil {
		return nil, fmt.Errorf("decode upcoming matches: %w", err)
	}
	if len(response.Matches) == 0 {
		return nil, errors.New("football-data.org response is missing matches")
	}
	if bytes.Equal(bytes.TrimSpace(response.Matches), []byte("null")) {
		return []providerMatch{}, nil
	}
	var matches []providerMatch
	if err := json.Unmarshal(response.Matches, &matches); err != nil {
		return nil, fmt.Errorf("decode upcoming matches list: %w", err)
	}
	return matches, nil
}

func isUpcomingMatch(status string) bool {
	return strings.EqualFold(status, "SCHEDULED") || strings.EqualFold(status, "TIMED")
}

func isFinishedMatch(status string) bool {
	return strings.EqualFold(status, "FINISHED")
}

func isLiveMatch(status string) bool {
	return strings.EqualFold(status, "LIVE") || strings.EqualFold(status, "IN_PLAY") || strings.EqualFold(status, "PAUSED")
}

func upcomingMatchDateWindows(now time.Time) []matchDateWindow {
	start := utcDate(now)
	end := start.AddDate(0, 0, 31)
	return matchDateWindows(start, end)
}

func recentMatchDateWindows(now time.Time) []matchDateWindow {
	today := utcDate(now)
	return matchDateWindows(today.AddDate(0, 0, -30), today.AddDate(0, 0, 1))
}

func liveMatchDateWindow(now time.Time) matchDateWindow {
	today := utcDate(now)
	return matchDateWindow{
		From: today.AddDate(0, 0, -1).Format("2006-01-02"),
		To:   today.AddDate(0, 0, 1).Format("2006-01-02"),
	}
}

func utcDate(value time.Time) time.Time {
	value = value.UTC()
	return time.Date(value.Year(), value.Month(), value.Day(), 0, 0, 0, 0, time.UTC)
}

func matchDateWindows(start, end time.Time) []matchDateWindow {
	windows := make([]matchDateWindow, 0, 4)
	for windowStart := utcDate(start); windowStart.Before(utcDate(end)); {
		windowEnd := windowStart.AddDate(0, 0, 10)
		if windowEnd.After(utcDate(end)) {
			windowEnd = utcDate(end)
		}
		windows = append(windows, matchDateWindow{
			From: windowStart.Format("2006-01-02"),
			To:   windowEnd.Format("2006-01-02"),
		})
		windowStart = windowEnd
	}
	return windows
}

func normalizeStanding(row providerStanding, group string) (standing, error) {
	if row.Position <= 0 || row.Team.Name == "" {
		return standing{}, errors.New("standing is missing a position or team name")
	}
	return standing{
		Position:       row.Position,
		Group:          group,
		Team:           row.Team.Name,
		TeamCode:       teamCode(row.Team.TLA, row.Team.Name),
		Played:         row.Played,
		Won:            row.Won,
		Drawn:          row.Drawn,
		Lost:           row.Lost,
		GoalDifference: row.GoalDifference,
		Points:         row.Points,
		BadgeURL:       row.Team.Crest,
	}, nil
}

func totalStandings(tables []providerTable) ([]groupedStanding, error) {
	if len(tables) == 0 {
		return []groupedStanding{}, nil
	}
	var total []groupedStanding
	for _, table := range tables {
		if strings.EqualFold(table.Type, "TOTAL") {
			for _, row := range table.Table {
				total = append(total, groupedStanding{Group: table.Group, Row: row})
			}
		}
	}
	if len(total) > 0 {
		return total, nil
	}
	if len(tables) == 1 {
		rows := make([]groupedStanding, 0, len(tables[0].Table))
		for _, row := range tables[0].Table {
			rows = append(rows, groupedStanding{Group: tables[0].Group, Row: row})
		}
		return rows, nil
	}
	return nil, errors.New("total standings table is missing")
}

func findLeague(value string, leagues []leagueConfig) (leagueConfig, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		for _, league := range leagues {
			if league.ID == "FL1" {
				return league, true
			}
		}
		if len(leagues) > 0 {
			return leagues[0], true
		}
	}
	for _, league := range leagues {
		if strings.EqualFold(value, league.ID) || strings.EqualFold(value, league.Name) {
			return league, true
		}
	}
	return leagueConfig{}, false
}

func normalizeCompetitions(competitions []providerCompetition) ([]leagueConfig, error) {
	leagues := make([]leagueConfig, 0, len(competitions))
	seen := make(map[string]struct{}, len(competitions))
	for _, competition := range competitions {
		if competition.ID <= 0 || competition.Code == "" || competition.Name == "" {
			return nil, fmt.Errorf("competition %q is missing an id, code, or name", competition.Name)
		}
		if _, exists := seen[competition.Code]; exists {
			return nil, fmt.Errorf("duplicate competition code %q", competition.Code)
		}
		seen[competition.Code] = struct{}{}
		name := competition.Name
		if localized, ok := competitionNames[competition.Code]; ok {
			name = localized
		}
		country := competition.Area.Name
		if localized, ok := countryNames[country]; ok {
			country = localized
		}
		leagues = append(leagues, leagueConfig{
			ID:           competition.Code,
			Name:         name,
			Country:      country,
			Badge:        competition.Emblem,
			Source:       footballDataSource,
			HasStandings: true,
			ProviderID:   competition.ID,
		})
	}
	return leagues, nil
}

func teamCode(abbreviation, name string) string {
	if abbreviation = strings.TrimSpace(abbreviation); abbreviation != "" {
		return strings.ToUpper(abbreviation)
	}
	words := strings.Fields(name)
	if len(words) == 0 {
		return ""
	}
	var code strings.Builder
	for _, char := range words[0] {
		if unicode.IsLetter(char) {
			code.WriteRune(unicode.ToUpper(char))
			if code.Len() >= 3 {
				break
			}
		}
	}
	return code.String()
}

func writeProviderError(w http.ResponseWriter, err error) {
	status := http.StatusBadGateway
	if errors.Is(err, errMissingFootballDataToken) {
		status = http.StatusServiceUnavailable
	}
	writeError(w, status, err.Error())
}

func cachedOnError(cached []byte, err error) ([]byte, bool, error) {
	if len(cached) > 0 {
		log.Printf("%v; serving cached provider response", err)
		return cached, true, nil
	}
	return nil, false, err
}

func setStaleHeader(w http.ResponseWriter, stale bool) {
	if stale {
		w.Header().Set("X-Data-Stale", "true")
	}
}
