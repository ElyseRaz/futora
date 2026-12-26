package main

import (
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

var openLigaShortcuts = map[string]string{
	"BL1": "bl1",
	"BL2": "bl2",
	"BL3": "bl3",
	"CL":  "ucl",
	"DED": "ere",
	"DFB": "dfb",
	"PL":  "pl",
}

var openLigaCompetitions = []struct {
	code    string
	name    string
	country string
}{
	{code: "BL2", name: "2. Bundesliga", country: "Allemagne"},
	{code: "BL3", name: "3. Liga", country: "Allemagne"},
	{code: "DFB", name: "DFB-Pokal", country: "Allemagne"},
	{code: "WC", name: "Coupe du monde", country: "Monde"},
	{code: "EL", name: "Ligue Europa", country: "Europe"},
	{code: "ECL", name: "Ligue Europa Conférence", country: "Europe"},
	{code: "BL1", name: "Bundesliga", country: "Allemagne"},
	{code: "DED", name: "Eredivisie", country: "Pays-Bas"},
	{code: "CL", name: "Ligue des champions", country: "Europe"},
	{code: "PL", name: "Premier League", country: "Angleterre"},
}

const (
	openLigaAvailableLeaguesTTL = 24 * time.Hour
	openLigaCurrentGroupTTL     = time.Hour
)

type openLigaDB struct {
	db      *sql.DB
	client  *http.Client
	baseURL string
}

type openLigaMatch struct {
	ID               int64            `json:"matchID"`
	MatchDateTimeUTC time.Time        `json:"matchDateTimeUTC"`
	MatchIsFinished  bool             `json:"matchIsFinished"`
	Team1            openLigaTeam     `json:"team1"`
	Team2            openLigaTeam     `json:"team2"`
	Goals            []openLigaGoal   `json:"goals"`
	Results          []openLigaResult `json:"matchResults"`
	Location         openLigaLocation `json:"location"`
}

type openLigaTeam struct {
	ID        int64  `json:"teamId"`
	Name      string `json:"teamName"`
	ShortName string `json:"shortName"`
	BadgeURL  string `json:"teamIconUrl"`
}

type openLigaResult struct {
	PointsTeam1   int `json:"pointsTeam1"`
	PointsTeam2   int `json:"pointsTeam2"`
	ResultOrderID int `json:"resultOrderID"`
}

type openLigaLocation struct {
	City    string `json:"locationCity"`
	Stadium string `json:"locationStadium"`
}

type openLigaAvailableLeague struct {
	Shortcut string `json:"leagueShortcut"`
	Season   string `json:"leagueSeason"`
	Sport    struct {
		ID int `json:"sportId"`
	} `json:"sport"`
}

type openLigaCurrentGroup struct {
	GroupOrderID int `json:"groupOrderID"`
}

type openLigaMatchMode uint8

const (
	openLigaUpcoming openLigaMatchMode = iota
	openLigaResults
	openLigaLive
)

type openLigaMatchResult struct {
	matches []match
	stale   bool
	err     error
}

type openLigaAvailableResult struct {
	year    int
	leagues []openLigaAvailableLeague
	stale   bool
	err     error
}

type openLigaGoal struct {
	Minute        *int   `json:"matchMinute"`
	Scorer        string `json:"goalGetterName"`
	ScoringTeamID *int64 `json:"scoringTeamId"`
	ScoreTeam1    *int   `json:"scoreTeam1"`
	ScoreTeam2    *int   `json:"scoreTeam2"`
	IsPenalty     bool   `json:"isPenalty"`
	IsOwnGoal     bool   `json:"isOwnGoal"`
}

type openLigaSeason struct {
	Shortcut     string
	Year         int
	GroupOrderID int
}

type openLigaSeasonRequest struct {
	indexes []int
	ttl     time.Duration
}

func newOpenLigaDB(db *sql.DB) *openLigaDB {
	return &openLigaDB{
		db:      db,
		client:  &http.Client{Timeout: 8 * time.Second},
		baseURL: "https://api.openligadb.de",
	}
}

func (o *openLigaDB) enrichGoals(ctx context.Context, matches []providerMatch) (bool, error) {
	groups := make(map[openLigaSeason]openLigaSeasonRequest)
	for i, item := range matches {
		if hasNamedScorers(item.Goals) || !hasScoredMatch(item.Score.FullTime) {
			continue
		}
		if item.UTCDate.IsZero() {
			continue
		}
		seasonYear := openLigaCompetitionSeasonYear(item.UTCDate, item.Competition.Code)
		shortcut, ok := openLigaShortcut(item.Competition.Code, seasonYear)
		if !ok {
			continue
		}
		groupOrderID := 0
		if item.Matchday != nil && *item.Matchday > 0 {
			groupOrderID = *item.Matchday
		}
		season := openLigaSeason{
			Shortcut:     shortcut,
			Year:         seasonYear,
			GroupOrderID: groupOrderID,
		}
		request := groups[season]
		ttl := openLigaCacheTTL(item.Status)
		if request.ttl == 0 || ttl < request.ttl {
			request.ttl = ttl
		}
		request.indexes = append(request.indexes, i)
		groups[season] = request
	}

	var stale bool
	var failures []error
	for season, request := range groups {
		openMatches, cached, err := o.seasonMatches(ctx, season, request.ttl)
		if err != nil {
			failures = append(failures, fmt.Errorf("load %s %d: %w", season.Shortcut, season.Year, err))
			continue
		}
		stale = stale || cached
		for _, index := range request.indexes {
			candidate, ok := findOpenLigaMatch(matches[index], openMatches)
			if !ok {
				continue
			}
			goals := normalizeOpenLigaGoals(candidate)
			if hasNamedScorers(goals) {
				matches[index].Goals = goals
			}
		}
	}
	return stale, errors.Join(failures...)
}

func (o *openLigaDB) seasonMatches(ctx context.Context, season openLigaSeason, ttl time.Duration) ([]openLigaMatch, bool, error) {
	endpoint := openLigaMatchDataEndpoint(season)
	cacheKey := "openligadb:" + endpoint
	cached, fresh, exists, err := o.cachedPayload(ctx, cacheKey, ttl)
	if err != nil {
		return nil, false, err
	}
	if fresh {
		matches, err := decodeOpenLigaMatches(cached)
		return matches, false, err
	}

	var lastChanged string
	if season.GroupOrderID > 0 {
		var polled bool
		lastChanged, polled, err = o.lastChanged(ctx, season, ttl)
		if err != nil {
			return cachedOpenLigaOnError(cached, err)
		}
		versionKey := "openligadb:last-data-version:" + endpoint
		versionPayload, _, hasVersion, err := o.cachedPayload(ctx, versionKey, 0)
		if err != nil {
			return cachedOpenLigaOnError(cached, err)
		}
		var dataVersion string
		if hasVersion {
			if err := json.Unmarshal(versionPayload, &dataVersion); err != nil {
				return cachedOpenLigaOnError(cached, fmt.Errorf("decode cached match-data version: %w", err))
			}
		}
		if exists && lastChanged == dataVersion {
			matches, err := decodeOpenLigaMatches(cached)
			return matches, false, err
		}
		if exists && !polled {
			matches, err := decodeOpenLigaMatches(cached)
			return matches, true, err
		}
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, o.baseURL+endpoint, nil)
	if err != nil {
		return cachedOpenLigaOnError(cached, fmt.Errorf("create request: %w", err))
	}
	request.Header.Set("Accept", "application/json")
	response, err := o.client.Do(request)
	if err != nil {
		return cachedOpenLigaOnError(cached, fmt.Errorf("request OpenLigaDB: %w", err))
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return cachedOpenLigaOnError(cached, fmt.Errorf("OpenLigaDB returned HTTP %d", response.StatusCode))
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	if err != nil {
		return cachedOpenLigaOnError(cached, fmt.Errorf("read OpenLigaDB response: %w", err))
	}
	if !json.Valid(body) {
		return cachedOpenLigaOnError(cached, errors.New("OpenLigaDB returned invalid JSON"))
	}
	if err := o.writeCache(ctx, cacheKey, body); err != nil {
		return nil, false, fmt.Errorf("write cache: %w", err)
	}
	if season.GroupOrderID > 0 {
		versionPayload, err := json.Marshal(lastChanged)
		if err != nil {
			return nil, false, fmt.Errorf("encode match-data version: %w", err)
		}
		if err := o.writeCache(ctx, "openligadb:last-data-version:"+endpoint, versionPayload); err != nil {
			return nil, false, fmt.Errorf("write match-data version: %w", err)
		}
	}
	matches, err := decodeOpenLigaMatches(body)
	return matches, false, err
}

func openLigaMatchDataEndpoint(season openLigaSeason) string {
	endpoint := fmt.Sprintf("/getmatchdata/%s/%d", url.PathEscape(season.Shortcut), season.Year)
	if season.GroupOrderID > 0 {
		endpoint += fmt.Sprintf("/%d", season.GroupOrderID)
	}
	return endpoint
}

func (o *openLigaDB) availableCompetitions(ctx context.Context, now time.Time) ([]leagueConfig, bool, error) {
	expectedByYear := make(map[int]map[string]struct{})
	baseYearByCode := make(map[string]int, len(openLigaCompetitions))
	for _, competition := range openLigaCompetitions {
		baseYear := openLigaCompetitionSeasonYear(now, competition.code)
		baseYearByCode[competition.code] = baseYear
		for _, year := range openLigaCompetitionYears(competition.code, baseYear) {
			shortcut, ok := openLigaShortcut(competition.code, year)
			if !ok {
				continue
			}
			if expectedByYear[year] == nil {
				expectedByYear[year] = make(map[string]struct{})
			}
			expectedByYear[year][strings.ToLower(shortcut)] = struct{}{}
		}
	}

	availableByYear := make(map[int]map[string]struct{}, len(expectedByYear))
	var stale bool
	var failures []error
	results := make(chan openLigaAvailableResult, len(expectedByYear))
	for year := range expectedByYear {
		year := year
		go func() {
			endpoint := fmt.Sprintf("/getavailableleagues/%d", year)
			payload, cached, err := o.cachedJSON(ctx, endpoint, openLigaAvailableLeaguesTTL, 4<<20)
			if err != nil {
				results <- openLigaAvailableResult{year: year, err: fmt.Errorf("load available leagues for %d: %w", year, err)}
				return
			}
			var available []openLigaAvailableLeague
			if err := json.Unmarshal(payload, &available); err != nil {
				results <- openLigaAvailableResult{year: year, stale: cached, err: fmt.Errorf("decode available leagues for %d: %w", year, err)}
				return
			}
			results <- openLigaAvailableResult{year: year, leagues: available, stale: cached}
		}()
	}
	for range expectedByYear {
		result := <-results
		stale = stale || result.stale
		if result.err != nil {
			failures = append(failures, result.err)
			continue
		}
		availableByYear[result.year] = make(map[string]struct{})
		for _, league := range result.leagues {
			if league.Sport.ID == 1 && league.Season == strconv.Itoa(result.year) {
				availableByYear[result.year][strings.ToLower(league.Shortcut)] = struct{}{}
			}
		}
	}

	competitions := make([]leagueConfig, 0, len(openLigaCompetitions))
	for _, competition := range openLigaCompetitions {
		season, available := availableOpenLigaSeason(competition.code, baseYearByCode[competition.code], availableByYear)
		if !available {
			continue
		}
		competitions = append(competitions, leagueConfig{
			ID:                 competition.code,
			Name:               competition.name,
			Country:            competition.country,
			Source:             openLigaDataSource,
			HasStandings:       false,
			OpenLigaShortcut:   season.Shortcut,
			OpenLigaSeasonYear: season.Year,
		})
	}
	return competitions, stale, errors.Join(failures...)
}

func openLigaCompetitionYears(code string, baseYear int) []int {
	years := []int{baseYear}
	if code != "WC" {
		years = append(years, baseYear+1)
	}
	return years
}

func availableOpenLigaSeason(code string, baseYear int, availableByYear map[int]map[string]struct{}) (openLigaSeason, bool) {
	for _, year := range openLigaCompetitionYears(code, baseYear) {
		shortcut, ok := openLigaShortcut(code, year)
		if !ok {
			continue
		}
		if _, available := availableByYear[year][strings.ToLower(shortcut)]; available {
			return openLigaSeason{Shortcut: shortcut, Year: year}, true
		}
	}
	return openLigaSeason{}, false
}

func (o *openLigaDB) matches(ctx context.Context, leagues []leagueConfig, mode openLigaMatchMode, now time.Time) ([]match, bool, error) {
	if len(leagues) == 0 {
		return nil, false, nil
	}
	now = now.UTC()
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	var from, until time.Time
	switch mode {
	case openLigaUpcoming:
		from, until = day, day.AddDate(0, 0, 31)
	case openLigaResults:
		from, until = day.AddDate(0, 0, -30), day.AddDate(0, 0, 1)
	case openLigaLive:
		from, until = now.Add(-3*time.Hour), now.Add(5*time.Minute)
	default:
		return nil, false, fmt.Errorf("unsupported OpenLigaDB match mode %d", mode)
	}

	results := make(chan openLigaMatchResult, len(leagues))
	for _, league := range leagues {
		league := league
		go func() {
			season := openLigaSeason{
				Shortcut: league.OpenLigaShortcut,
				Year:     league.OpenLigaSeasonYear,
			}
			var stale bool
			if mode == openLigaLive {
				group, cached, err := o.currentGroup(ctx, season.Shortcut)
				if err != nil {
					results <- openLigaMatchResult{err: fmt.Errorf("%s current matchday: %w", league.ID, err)}
					return
				}
				season.GroupOrderID = group
				stale = stale || cached
			}
			ttl := 8 * time.Hour
			if mode == openLigaLive {
				ttl = 30 * time.Second
			}
			providerMatches, cached, err := o.seasonMatches(ctx, season, ttl)
			if err != nil {
				results <- openLigaMatchResult{stale: stale, err: fmt.Errorf("%s matches: %w", league.ID, err)}
				return
			}
			stale = stale || cached
			normalized := make([]match, 0, len(providerMatches))
			for _, item := range providerMatches {
				if item.MatchDateTimeUTC.Before(from) || !item.MatchDateTimeUTC.Before(until) {
					continue
				}
				candidate, err := normalizeOpenLigaMatch(item, league, now)
				if err != nil {
					log.Printf("skip invalid OpenLigaDB match in %s: %v", league.ID, err)
					continue
				}
				switch mode {
				case openLigaUpcoming:
					if isUpcomingMatch(candidate.Status) {
						normalized = append(normalized, candidate)
					}
				case openLigaResults:
					if isFinishedMatch(candidate.Status) {
						normalized = append(normalized, candidate)
					}
				case openLigaLive:
					if isLiveMatch(candidate.Status) {
						normalized = append(normalized, candidate)
					}
				}
			}
			results <- openLigaMatchResult{matches: normalized, stale: stale}
		}()
	}

	var matches []match
	var stale bool
	var failures []error
	for range leagues {
		result := <-results
		matches = append(matches, result.matches...)
		stale = stale || result.stale
		if result.err != nil {
			failures = append(failures, result.err)
		}
	}
	return matches, stale, errors.Join(failures...)
}

func normalizeOpenLigaMatch(item openLigaMatch, league leagueConfig, now time.Time) (match, error) {
	if item.ID <= 0 || item.MatchDateTimeUTC.IsZero() || item.Team1.Name == "" || item.Team2.Name == "" {
		return match{}, fmt.Errorf("match %d is missing an id, kickoff, or team name", item.ID)
	}
	status := "SCHEDULED"
	if item.MatchIsFinished {
		status = "FINISHED"
	} else if !item.MatchDateTimeUTC.After(now) && now.Sub(item.MatchDateTimeUTC) <= 3*time.Hour {
		status = "IN_PLAY"
	}
	homeScore, awayScore, hasScore := openLigaMatchScore(item)
	venue := strings.TrimSpace(item.Location.Stadium)
	if venue == "" {
		venue = strings.TrimSpace(item.Location.City)
	}
	result := match{
		ID:               fmt.Sprintf("openligadb-%d", item.ID),
		League:           league.Name,
		HomeTeam:         item.Team1.Name,
		AwayTeam:         item.Team2.Name,
		HomeCode:         teamCode(item.Team1.ShortName, item.Team1.Name),
		AwayCode:         teamCode(item.Team2.ShortName, item.Team2.Name),
		HomeBadgeURL:     item.Team1.BadgeURL,
		AwayBadgeURL:     item.Team2.BadgeURL,
		KickoffAt:        item.MatchDateTimeUTC.UTC(),
		Venue:            venue,
		Status:           status,
		Goals:            normalizeGoals(normalizeOpenLigaGoals(item)),
		DetailsAvailable: false,
	}
	if hasScore {
		result.HomeScore = &homeScore
		result.AwayScore = &awayScore
	} else if status == "IN_PLAY" {
		zero := 0
		result.HomeScore = &zero
		result.AwayScore = &zero
	}
	if status == "IN_PLAY" && len(item.Goals) > 0 {
		result.Minute = item.Goals[len(item.Goals)-1].Minute
	}
	return result, nil
}

func openLigaMatchScore(item openLigaMatch) (int, int, bool) {
	if !item.MatchIsFinished && len(item.Goals) > 0 {
		lastGoal := item.Goals[len(item.Goals)-1]
		if lastGoal.ScoreTeam1 != nil && lastGoal.ScoreTeam2 != nil {
			return *lastGoal.ScoreTeam1, *lastGoal.ScoreTeam2, true
		}
	}
	if len(item.Results) > 0 {
		latest := item.Results[0]
		for _, result := range item.Results[1:] {
			if result.ResultOrderID >= latest.ResultOrderID {
				latest = result
			}
		}
		return latest.PointsTeam1, latest.PointsTeam2, true
	}
	if len(item.Goals) > 0 {
		lastGoal := item.Goals[len(item.Goals)-1]
		if lastGoal.ScoreTeam1 != nil && lastGoal.ScoreTeam2 != nil {
			return *lastGoal.ScoreTeam1, *lastGoal.ScoreTeam2, true
		}
	}
	return 0, 0, false
}

func (o *openLigaDB) currentGroup(ctx context.Context, shortcut string) (int, bool, error) {
	endpoint := fmt.Sprintf("/getcurrentgroup/%s", url.PathEscape(shortcut))
	payload, stale, err := o.cachedJSON(ctx, endpoint, openLigaCurrentGroupTTL, 64<<10)
	if err != nil {
		return 0, false, err
	}
	var group openLigaCurrentGroup
	if err := json.Unmarshal(payload, &group); err != nil {
		return 0, false, fmt.Errorf("decode current matchday for %s: %w", shortcut, err)
	}
	if group.GroupOrderID <= 0 {
		return 0, false, fmt.Errorf("OpenLigaDB returned no current matchday for %s", shortcut)
	}
	return group.GroupOrderID, stale, nil
}

func (o *openLigaDB) cachedJSON(ctx context.Context, endpoint string, ttl time.Duration, maxBytes int64) ([]byte, bool, error) {
	cacheKey := "openligadb:" + endpoint
	cached, fresh, exists, err := o.cachedPayload(ctx, cacheKey, ttl)
	if err != nil {
		return nil, false, err
	}
	if fresh {
		return cached, false, nil
	}
	return o.fetchJSON(ctx, endpoint, cacheKey, cached, exists, maxBytes)
}

func (o *openLigaDB) fetchJSON(ctx context.Context, endpoint, cacheKey string, cached []byte, exists bool, maxBytes int64) ([]byte, bool, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, o.baseURL+endpoint, nil)
	if err != nil {
		return cachedOpenLigaJSONOnError(cached, exists, fmt.Errorf("create OpenLigaDB request: %w", err))
	}
	request.Header.Set("Accept", "application/json")
	response, err := o.client.Do(request)
	if err != nil {
		return cachedOpenLigaJSONOnError(cached, exists, fmt.Errorf("request OpenLigaDB: %w", err))
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return cachedOpenLigaJSONOnError(cached, exists, fmt.Errorf("OpenLigaDB returned HTTP %d", response.StatusCode))
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxBytes))
	if err != nil {
		return cachedOpenLigaJSONOnError(cached, exists, fmt.Errorf("read OpenLigaDB response: %w", err))
	}
	if !json.Valid(body) {
		return cachedOpenLigaJSONOnError(cached, exists, errors.New("OpenLigaDB returned invalid JSON"))
	}
	if err := o.writeCache(ctx, cacheKey, body); err != nil {
		return nil, false, fmt.Errorf("write OpenLigaDB cache: %w", err)
	}
	return body, false, nil
}

func cachedOpenLigaJSONOnError(cached []byte, exists bool, err error) ([]byte, bool, error) {
	if !exists || len(cached) == 0 {
		return nil, false, err
	}
	log.Printf("%v; serving cached OpenLigaDB response", err)
	return cached, true, nil
}

func openLigaShortcut(competitionCode string, seasonYear int) (string, bool) {
	if shortcut, ok := openLigaShortcuts[competitionCode]; ok {
		return shortcut, true
	}
	switch competitionCode {
	case "WC":
		return fmt.Sprintf("wm%02d", seasonYear%100), true
	case "EL":
		if seasonYear >= 2026 {
			return fmt.Sprintf("uel%d", seasonYear), true
		}
		return "uel", true
	case "ECL":
		if seasonYear >= 2026 {
			return fmt.Sprintf("uecl%d", seasonYear), true
		}
	}
	return "", false
}

func (o *openLigaDB) lastChanged(ctx context.Context, season openLigaSeason, ttl time.Duration) (string, bool, error) {
	endpoint := fmt.Sprintf(
		"/getlastchangedate/%s/%d/%d",
		url.PathEscape(season.Shortcut),
		season.Year,
		season.GroupOrderID,
	)
	cacheKey := "openligadb:" + endpoint
	cached, fresh, _, err := o.cachedPayload(ctx, cacheKey, ttl)
	if err != nil {
		return "", false, err
	}
	if fresh {
		var lastChanged string
		if err := json.Unmarshal(cached, &lastChanged); err != nil {
			return "", false, fmt.Errorf("decode cached last-change date: %w", err)
		}
		return lastChanged, false, nil
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, o.baseURL+endpoint, nil)
	if err != nil {
		return "", false, fmt.Errorf("create last-change request: %w", err)
	}
	request.Header.Set("Accept", "application/json")
	response, err := o.client.Do(request)
	if err != nil {
		return "", false, fmt.Errorf("request OpenLigaDB last-change date: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return "", false, fmt.Errorf("OpenLigaDB last-change request returned HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 64<<10))
	if err != nil {
		return "", false, fmt.Errorf("read OpenLigaDB last-change date: %w", err)
	}
	lastChanged, err := decodeOpenLigaLastChangedAt(body)
	if err != nil {
		return "", false, err
	}
	if err := o.writeCache(ctx, cacheKey, body); err != nil {
		return "", false, fmt.Errorf("write last-change cache: %w", err)
	}
	return lastChanged, true, nil
}

func decodeOpenLigaLastChangedAt(payload []byte) (string, error) {
	var lastChanged string
	if err := json.Unmarshal(payload, &lastChanged); err != nil || strings.TrimSpace(lastChanged) == "" {
		return "", errors.New("OpenLigaDB returned an invalid last-change date")
	}
	return lastChanged, nil
}

func (o *openLigaDB) cachedPayload(ctx context.Context, cacheKey string, ttl time.Duration) ([]byte, bool, bool, error) {
	var payload []byte
	var fresh bool
	err := o.db.QueryRowContext(ctx, `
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

func (o *openLigaDB) writeCache(ctx context.Context, cacheKey string, payload []byte) error {
	_, err := o.db.ExecContext(ctx, `
		INSERT INTO provider_cache (cache_key, payload, fetched_at)
		VALUES ($1, $2::jsonb, NOW())
		ON CONFLICT (cache_key) DO UPDATE
		SET payload = EXCLUDED.payload, fetched_at = EXCLUDED.fetched_at`, cacheKey, string(payload))
	return err
}

func decodeOpenLigaMatches(payload []byte) ([]openLigaMatch, error) {
	var matches []openLigaMatch
	if err := json.Unmarshal(payload, &matches); err != nil {
		return nil, fmt.Errorf("decode OpenLigaDB matches: %w", err)
	}
	return matches, nil
}

func cachedOpenLigaOnError(cached []byte, err error) ([]openLigaMatch, bool, error) {
	if len(cached) == 0 {
		return nil, false, err
	}
	matches, decodeErr := decodeOpenLigaMatches(cached)
	if decodeErr != nil {
		return nil, false, decodeErr
	}
	log.Printf("%v; serving cached OpenLigaDB response", err)
	return matches, true, nil
}

func openLigaCacheTTL(status string) time.Duration {
	if isLiveMatch(status) {
		return 30 * time.Second
	}
	return 8 * time.Hour
}

func openLigaSeasonYear(date time.Time) int {
	date = date.UTC()
	if date.Month() < time.July {
		return date.Year() - 1
	}
	return date.Year()
}

func openLigaCompetitionSeasonYear(date time.Time, competitionCode string) int {
	date = date.UTC()
	if competitionCode == "WC" {
		return date.Year()
	}
	return openLigaSeasonYear(date)
}

func hasScoredMatch(score providerScore) bool {
	return score.Home != nil && *score.Home > 0 || score.Away != nil && *score.Away > 0
}

func hasNamedScorers(goals []providerGoal) bool {
	for _, goal := range goals {
		if goal.Scorer != nil && strings.TrimSpace(goal.Scorer.Name) != "" {
			return true
		}
	}
	return false
}

func findOpenLigaMatch(match providerMatch, candidates []openLigaMatch) (openLigaMatch, bool) {
	var best openLigaMatch
	var bestDifference time.Duration
	found := false
	ambiguous := false
	for _, candidate := range candidates {
		if !sameOpenLigaTeams(match, candidate) {
			continue
		}
		kickoff := candidate.MatchDateTimeUTC
		if kickoff.IsZero() {
			continue
		}
		difference := match.UTCDate.UTC().Sub(kickoff.UTC())
		if difference < 0 {
			difference = -difference
		}
		if difference > 3*time.Hour {
			continue
		}
		if !found || difference < bestDifference {
			best = candidate
			bestDifference = difference
			found = true
			ambiguous = false
		} else if difference == bestDifference {
			ambiguous = true
		}
	}
	return best, found && !ambiguous
}

func sameOpenLigaTeams(match providerMatch, candidate openLigaMatch) bool {
	return normalizeOpenLigaTeam(match.HomeTeam.Name) == normalizeOpenLigaTeam(candidate.Team1.Name) &&
		normalizeOpenLigaTeam(match.AwayTeam.Name) == normalizeOpenLigaTeam(candidate.Team2.Name)
}

func normalizeOpenLigaTeam(name string) string {
	name = strings.ToLower(name)
	name = strings.NewReplacer(
		"ä", "a", "ö", "o", "ü", "u", "ß", "ss",
		"á", "a", "à", "a", "â", "a", "ã", "a",
		"é", "e", "è", "e", "ê", "e",
		"í", "i", "ì", "i", "î", "i",
		"ó", "o", "ò", "o", "ô", "o", "õ", "o",
		"ú", "u", "ù", "u", "û", "u", "ç", "c",
	).Replace(name)
	words := strings.FieldsFunc(name, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
	normalized := make([]string, 0, len(words))
	for _, word := range words {
		switch word {
		case "fc", "afc", "cf", "sc", "ac", "club":
			continue
		default:
			normalized = append(normalized, word)
		}
	}
	result := strings.Join(normalized, " ")
	switch result {
	case "paris saint germain":
		return "paris sg"
	case "bayern munchen":
		return "bayern munich"
	default:
		return result
	}
}

func normalizeOpenLigaGoals(match openLigaMatch) []providerGoal {
	goals := make([]providerGoal, 0, len(match.Goals))
	previousHome, previousAway := 0, 0
	for _, goal := range match.Goals {
		scorer := strings.TrimSpace(goal.Scorer)
		teamName := ""
		if goal.ScoringTeamID != nil {
			switch *goal.ScoringTeamID {
			case match.Team1.ID:
				teamName = match.Team1.Name
			case match.Team2.ID:
				teamName = match.Team2.Name
			}
		}
		if teamName == "" {
			if goal.ScoreTeam1 != nil && *goal.ScoreTeam1 > previousHome {
				teamName = match.Team1.Name
			} else if goal.ScoreTeam2 != nil && *goal.ScoreTeam2 > previousAway {
				teamName = match.Team2.Name
			}
		}
		if goal.ScoreTeam1 != nil {
			previousHome = *goal.ScoreTeam1
		}
		if goal.ScoreTeam2 != nil {
			previousAway = *goal.ScoreTeam2
		}
		if scorer == "" || teamName == "" {
			continue
		}
		goalType := "REGULAR"
		if goal.IsOwnGoal {
			goalType = "OWN_GOAL"
		} else if goal.IsPenalty {
			goalType = "PENALTY"
		}
		goals = append(goals, providerGoal{
			Minute: goal.Minute,
			Type:   goalType,
			Team:   providerTeam{Name: teamName},
			Scorer: &providerPerson{Name: scorer},
			Score:  providerScore{Home: goal.ScoreTeam1, Away: goal.ScoreTeam2},
		})
	}
	return goals
}
