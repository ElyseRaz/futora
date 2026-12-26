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
	"strconv"
	"strings"
	"time"
	"unicode"
)

const (
	apiFootballComLeaguesTTL = 24 * time.Hour
	apiFootballComLiveTTL    = 90 * time.Second
	apiFootballComPastTTL    = 8 * time.Hour
)

var apiFootballComCompetitions = map[string]struct {
	names   []string
	country string
}{
	"PL":  {names: []string{"Premier League"}, country: "England"},
	"BL1": {names: []string{"Bundesliga"}, country: "Germany"},
	"DED": {names: []string{"Eredivisie"}, country: "Netherlands"},
	"BSA": {names: []string{"Serie A"}, country: "Brazil"},
	"CLI": {names: []string{"Copa Libertadores", "CONMEBOL Libertadores"}},
	"PD":  {names: []string{"La Liga", "Primera Division"}, country: "Spain"},
	"FL1": {names: []string{"Ligue 1"}, country: "France"},
	"ELC": {names: []string{"Championship", "EFL Championship"}, country: "England"},
	"PPL": {names: []string{"Primeira Liga"}, country: "Portugal"},
	"EC":  {names: []string{"European Championship", "UEFA European Championship", "UEFA Euro"}},
	"SA":  {names: []string{"Serie A"}, country: "Italy"},
	"CL":  {names: []string{"Champions League", "UEFA Champions League"}},
	"WC":  {names: []string{"World Cup", "FIFA World Cup"}},
	"EL":  {names: []string{"Europa League", "UEFA Europa League"}},
	"ECL": {names: []string{"Conference League", "UEFA Conference League", "UEFA Europa Conference League"}},
	"BL2": {names: []string{"2. Bundesliga", "2 Bundesliga"}, country: "Germany"},
	"BL3": {names: []string{"3. Liga", "3 Liga"}, country: "Germany"},
	"DFB": {names: []string{"DFB-Pokal", "DFB Pokal", "German Cup"}, country: "Germany"},
}

type apiFootballCom struct {
	db      *sql.DB
	apiKey  string
	client  *http.Client
	baseURL string
}

type apiFootballComLeague struct {
	LeagueID     string `json:"league_id"`
	LeagueName   string `json:"league_name"`
	CountryName  string `json:"country_name"`
	LeagueSeason string `json:"league_season"`
}

type apiFootballComMatch struct {
	MatchID    string                     `json:"match_id"`
	MatchDate  string                     `json:"match_date"`
	MatchTime  string                     `json:"match_time"`
	HomeTeam   string                     `json:"match_hometeam_name"`
	AwayTeam   string                     `json:"match_awayteam_name"`
	Goalscorer []apiFootballComGoalscorer `json:"goalscorer"`
}

type apiFootballComGoalscorer struct {
	Time       string `json:"time"`
	HomeScorer string `json:"home_scorer"`
	HomeAssist string `json:"home_assist"`
	AwayScorer string `json:"away_scorer"`
	AwayAssist string `json:"away_assist"`
	Score      string `json:"score"`
	Info       string `json:"info"`
}

func newAPIFootballCom(db *sql.DB, apiKey string) *apiFootballCom {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil
	}
	return &apiFootballCom{
		db:      db,
		apiKey:  apiKey,
		client:  &http.Client{Timeout: 10 * time.Second},
		baseURL: "https://apiv3.apifootball.com/",
	}
}

func (a *apiFootballCom) enrichGoals(ctx context.Context, matches []providerMatch) (bool, error) {
	if a == nil || len(matches) == 0 {
		return false, nil
	}

	codes := make(map[string]struct{})
	for _, item := range matches {
		if _, supported := apiFootballComCompetitions[item.Competition.Code]; !supported || hasNamedScorers(item.Goals) ||
			!hasScoredMatch(item.Score.FullTime) || item.UTCDate.IsZero() {
			continue
		}
		codes[item.Competition.Code] = struct{}{}
	}
	if len(codes) == 0 {
		return false, nil
	}

	leagues, leaguesStale, err := a.getLeagues(ctx)
	if err != nil {
		return false, err
	}
	leagueIDs := make(map[string]string, len(codes))
	for code := range codes {
		if leagueID := findAPIFootballComLeagueID(code, leagues); leagueID != "" {
			leagueIDs[code] = leagueID
		}
	}

	type eventRequest struct {
		indexes []int
		from    string
		to      string
		allLive bool
	}
	byLeague := make(map[string]eventRequest, len(leagueIDs))
	for i, item := range matches {
		leagueID := leagueIDs[item.Competition.Code]
		if leagueID == "" || hasNamedScorers(item.Goals) ||
			!hasScoredMatch(item.Score.FullTime) || item.UTCDate.IsZero() {
			continue
		}
		date := item.UTCDate.UTC().Format(time.DateOnly)
		request := byLeague[leagueID]
		if request.from == "" || date < request.from {
			request.from = date
		}
		if request.to == "" || date > request.to {
			request.to = date
		}
		if len(request.indexes) == 0 {
			request.allLive = true
		}
		request.allLive = request.allLive && isLiveMatch(item.Status)
		request.indexes = append(request.indexes, i)
		byLeague[leagueID] = request
	}

	stale := leaguesStale
	var failures []error
	for leagueID, request := range byLeague {
		ttl := apiFootballComPastTTL
		if request.allLive {
			ttl = apiFootballComLiveTTL
		}
		events, eventsStale, err := a.getEvents(ctx, leagueID, request.from, request.to, request.allLive, ttl)
		stale = stale || eventsStale
		if err != nil {
			failures = append(failures, fmt.Errorf("load league %s events: %w", leagueID, err))
			continue
		}
		for _, index := range request.indexes {
			item := matches[index]
			sourceMatch, ok := findAPIFootballComMatch(item, events)
			if !ok {
				continue
			}
			goals := normalizeAPIFootballComGoals(sourceMatch.Goalscorer, item)
			if hasNamedScorers(goals) {
				matches[index].Goals = goals
			}
		}
	}
	return stale, errors.Join(failures...)
}

func (a *apiFootballCom) getLeagues(ctx context.Context) ([]apiFootballComLeague, bool, error) {
	params := url.Values{}
	params.Set("action", "get_leagues")
	payload, stale, err := a.cachedJSON(ctx, params, apiFootballComLeaguesTTL)
	if err != nil {
		return nil, false, err
	}
	leagues, err := decodeAPIFootballComResponse[apiFootballComLeague](payload)
	if err != nil {
		return nil, stale, err
	}
	return leagues, stale, nil
}

func (a *apiFootballCom) getEvents(ctx context.Context, leagueID, from, to string, live bool, ttl time.Duration) ([]apiFootballComMatch, bool, error) {
	params := url.Values{}
	params.Set("action", "get_events")
	params.Set("from", from)
	params.Set("to", to)
	params.Set("league_id", leagueID)
	params.Set("timezone", "UTC")
	if live {
		params.Set("match_live", "1")
	}
	payload, stale, err := a.cachedJSON(ctx, params, ttl)
	if err != nil {
		return nil, false, err
	}
	matches, err := decodeAPIFootballComMatches(payload)
	if err != nil {
		return nil, stale, err
	}
	return matches, stale, nil
}

func (a *apiFootballCom) cachedJSON(ctx context.Context, params url.Values, ttl time.Duration) ([]byte, bool, error) {
	cacheKey := "apifootball-com:" + params.Encode()
	cached, fresh, exists, err := a.cachedPayload(ctx, cacheKey, ttl)
	if err != nil {
		return nil, false, err
	}
	if fresh {
		return cached, false, nil
	}

	params.Set("APIkey", a.apiKey)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, a.baseURL+"?"+params.Encode(), nil)
	if err != nil {
		return a.useCachedOnError(cached, exists, errors.New("create APIfootball.com request"))
	}
	request.Header.Set("Accept", "application/json")
	response, err := a.client.Do(request)
	if err != nil {
		redacted := strings.ReplaceAll(err.Error(), a.apiKey, "[redacted]")
		return a.useCachedOnError(cached, exists, fmt.Errorf("request APIfootball.com: %s", redacted))
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return a.useCachedOnError(cached, exists, fmt.Errorf("APIfootball.com returned HTTP %d", response.StatusCode))
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 8<<20))
	if err != nil {
		return a.useCachedOnError(cached, exists, errors.New("read APIfootball.com response"))
	}
	if _, err := decodeAPIFootballComResponse[json.RawMessage](body); err != nil {
		return a.useCachedOnError(cached, exists, err)
	}
	if err := a.writeCache(ctx, cacheKey, body); err != nil {
		return nil, false, fmt.Errorf("write APIfootball.com cache: %w", err)
	}
	return body, false, nil
}

func (a *apiFootballCom) useCachedOnError(cached []byte, exists bool, err error) ([]byte, bool, error) {
	if !exists || len(cached) == 0 {
		return nil, false, err
	}
	log.Printf("%v; serving cached APIfootball.com response", err)
	return cached, true, nil
}

func (a *apiFootballCom) cachedPayload(ctx context.Context, cacheKey string, ttl time.Duration) ([]byte, bool, bool, error) {
	var payload []byte
	var fresh bool
	err := a.db.QueryRowContext(ctx, `
		SELECT payload, fetched_at > NOW() - ($2::double precision * INTERVAL '1 second')
		FROM provider_cache
		WHERE cache_key = $1`, cacheKey, int64(ttl.Seconds())).Scan(&payload, &fresh)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, false, nil
	}
	if err != nil {
		return nil, false, false, fmt.Errorf("read cache %q: %w", cacheKey, err)
	}
	return payload, fresh, true, nil
}

func (a *apiFootballCom) writeCache(ctx context.Context, cacheKey string, payload []byte) error {
	_, err := a.db.ExecContext(ctx, `
		INSERT INTO provider_cache (cache_key, payload, fetched_at)
		VALUES ($1, $2::jsonb, NOW())
		ON CONFLICT (cache_key) DO UPDATE
		SET payload = EXCLUDED.payload, fetched_at = EXCLUDED.fetched_at`, cacheKey, string(payload))
	return err
}

func decodeAPIFootballComMatches(payload []byte) ([]apiFootballComMatch, error) {
	return decodeAPIFootballComResponse[apiFootballComMatch](payload)
}

func decodeAPIFootballComResponse[T any](payload []byte) ([]T, error) {
	trimmed := bytes.TrimSpace(payload)
	if bytes.Equal(trimmed, []byte("null")) {
		return nil, nil
	}
	var response []T
	if err := json.Unmarshal(trimmed, &response); err == nil {
		return response, nil
	}

	var apiError struct {
		Error   json.RawMessage `json:"error"`
		Message json.RawMessage `json:"message"`
	}
	if err := json.Unmarshal(payload, &apiError); err == nil {
		detail := bytes.TrimSpace(apiError.Error)
		if len(detail) == 0 || bytes.Equal(detail, []byte("null")) {
			detail = bytes.TrimSpace(apiError.Message)
		}
		if len(detail) > 0 && !bytes.Equal(detail, []byte("null")) {
			return nil, fmt.Errorf("APIfootball.com reported an error: %s", detail)
		}
	}
	return nil, errors.New("APIfootball.com returned an invalid JSON array")
}

func findAPIFootballComLeagueID(code string, leagues []apiFootballComLeague) string {
	competition, ok := apiFootballComCompetitions[code]
	if !ok {
		return ""
	}
	allowedNames := make(map[string]struct{}, len(competition.names))
	for _, name := range competition.names {
		allowedNames[normalizeAPIFootballComLeagueName(name)] = struct{}{}
	}
	expectedCountry := normalizeAPIFootballComLeagueName(competition.country)
	candidates := make(map[string]struct{})
	for _, league := range leagues {
		id := strings.TrimSpace(league.LeagueID)
		if id == "" {
			continue
		}
		if _, ok := allowedNames[normalizeAPIFootballComLeagueName(league.LeagueName)]; !ok {
			continue
		}
		if expectedCountry != "" && normalizeAPIFootballComLeagueName(league.CountryName) != expectedCountry {
			continue
		}
		candidates[id] = struct{}{}
	}
	if len(candidates) != 1 {
		return ""
	}
	for id := range candidates {
		return id
	}
	return ""
}

func normalizeAPIFootballComLeagueName(name string) string {
	name = strings.ToLower(name)
	name = strings.NewReplacer(
		"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
		"é", "e", "è", "e", "ê", "e", "ë", "e",
		"í", "i", "ì", "i", "î", "i",
		"ó", "o", "ò", "o", "ô", "o", "õ", "o", "ö", "o",
		"ú", "u", "ù", "u", "û", "u", "ü", "u",
		"ñ", "n", "ç", "c",
	).Replace(name)
	words := strings.FieldsFunc(name, func(char rune) bool {
		return !unicode.IsLetter(char) && !unicode.IsNumber(char)
	})
	return strings.Join(words, " ")
}

func findAPIFootballComMatch(item providerMatch, events []apiFootballComMatch) (apiFootballComMatch, bool) {
	var best apiFootballComMatch
	var bestDifference time.Duration
	found, ambiguous := false, false
	for _, event := range events {
		if normalizeAPIFootballTeam(item.HomeTeam.Name) != normalizeAPIFootballTeam(event.HomeTeam) ||
			normalizeAPIFootballTeam(item.AwayTeam.Name) != normalizeAPIFootballTeam(event.AwayTeam) {
			continue
		}
		kickoff, ok := apiFootballComKickoff(event)
		if !ok {
			continue
		}
		difference := item.UTCDate.UTC().Sub(kickoff)
		if difference < 0 {
			difference = -difference
		}
		if difference > 3*time.Hour {
			continue
		}
		if !found || difference < bestDifference {
			best = event
			bestDifference = difference
			found = true
			ambiguous = false
		} else if difference == bestDifference {
			ambiguous = true
		}
	}
	return best, found && !ambiguous
}

func apiFootballComKickoff(event apiFootballComMatch) (time.Time, bool) {
	date, err := time.Parse(time.DateOnly, event.MatchDate)
	if err != nil {
		return time.Time{}, false
	}
	for _, layout := range []string{"15:04", "15:04:05"} {
		if parsed, err := time.Parse(layout, event.MatchTime); err == nil {
			return time.Date(date.Year(), date.Month(), date.Day(), parsed.Hour(), parsed.Minute(), parsed.Second(), 0, time.UTC), true
		}
	}
	return time.Time{}, false
}

func normalizeAPIFootballComGoals(events []apiFootballComGoalscorer, item providerMatch) []providerGoal {
	goals := make([]providerGoal, 0, len(events))
	for _, event := range events {
		scorer, assist, team := strings.TrimSpace(event.HomeScorer), event.HomeAssist, item.HomeTeam.Name
		if scorer == "" {
			scorer, assist, team = strings.TrimSpace(event.AwayScorer), event.AwayAssist, item.AwayTeam.Name
		}
		if scorer == "" || strings.Contains(strings.ToLower(event.Info), "missed") {
			continue
		}
		minute, injuryTime := parseAPIFootballComMinute(event.Time)
		goalType := "REGULAR"
		info := strings.ToLower(event.Info)
		if strings.Contains(info, "own goal") {
			goalType = "OWN_GOAL"
		} else if strings.Contains(info, "penalty") {
			goalType = "PENALTY"
		}
		goals = append(goals, providerGoal{
			Minute:     minute,
			InjuryTime: injuryTime,
			Type:       goalType,
			Team:       providerTeam{Name: team},
			Scorer:     &providerPerson{Name: scorer},
			Assist:     optionalAPIFootballComPerson(assist),
			Score:      parseAPIFootballComScore(event.Score),
		})
	}
	return goals
}

func parseAPIFootballComMinute(value string) (*int, *int) {
	parts := strings.SplitN(strings.TrimSpace(value), "+", 2)
	minuteValue, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil || minuteValue < 0 {
		return nil, nil
	}
	minute := &minuteValue
	if len(parts) == 1 {
		return minute, nil
	}
	extraValue, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil || extraValue <= 0 {
		return minute, nil
	}
	return minute, &extraValue
}

func parseAPIFootballComScore(value string) providerScore {
	parts := strings.Split(value, "-")
	if len(parts) != 2 {
		return providerScore{}
	}
	home, homeErr := strconv.Atoi(strings.TrimSpace(parts[0]))
	away, awayErr := strconv.Atoi(strings.TrimSpace(parts[1]))
	if homeErr != nil || awayErr != nil {
		return providerScore{}
	}
	return providerScore{Home: &home, Away: &away}
}

func normalizeAPIFootballTeam(name string) string {
	name = normalizeOpenLigaTeam(strings.ReplaceAll(strings.ToLower(name), "ñ", "n"))
	switch name {
	case "athletic", "athletic bilbao", "ath bilbao":
		return "athletic club"
	case "alaves", "deportivo alaves":
		return "alaves"
	case "real valladolid", "valladolid":
		return "valladolid"
	case "atletico de madrid", "atletico madrid":
		return "atletico madrid"
	case "atl madrid":
		return "atletico madrid"
	case "ca osasuna", "osasuna":
		return "osasuna"
	case "levante", "levante ud":
		return "levante"
	case "rcd espanyol", "espanyol de barcelona", "espanyol":
		return "espanyol"
	case "real sociedad de futbol", "real sociedad":
		return "real sociedad"
	case "real betis balompie", "real betis":
		return "real betis"
	case "real oviedo", "oviedo":
		return "oviedo"
	case "dep a coruna", "dep la coruna", "rc deportivo la coruna", "deportivo la coruna":
		return "deportivo la coruna"
	case "celta de vigo", "celta vigo":
		return "celta vigo"
	default:
		return name
	}
}

func optionalAPIFootballComPerson(name string) *providerPerson {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil
	}
	return &providerPerson{Name: name}
}
