package service

import (
	"errors"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"footballscore/internal/auth"
	"footballscore/internal/matchclock"
	"footballscore/internal/models"
	"footballscore/internal/store"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrEmailTaken         = errors.New("email already registered")
	ErrNotFound           = errors.New("not found")
	ErrInvalidState       = errors.New("invalid match state")
	ErrRoundLimit         = errors.New("round limit exceeded")
	ErrTeamBusyInRound    = errors.New("team already has match in this round")
	ErrTeamNotInSeason    = errors.New("team is not in championship season")
)

type FootballService struct {
	repo store.Repository
	auth *auth.Service
}

func NewFootballService(repo store.Repository, authSvc *auth.Service) *FootballService {
	return &FootballService{repo: repo, auth: authSvc}
}

func (s *FootballService) ListChampionships() ([]models.Championship, error) {
	return s.repo.ListChampionships()
}

func (s *FootballService) ChampionshipExists(id int) (bool, error) {
	return s.repo.ChampionshipExists(id)
}

func (s *FootballService) ResolveChampionshipSeason(championshipID int, season string) (string, error) {
	if season != "" {
		return season, nil
	}
	seasons, err := s.repo.ListChampionshipSeasons(championshipID)
	if err != nil {
		return "", err
	}
	if len(seasons) == 0 {
		return "", nil
	}
	return seasons[0], nil
}

func (s *FootballService) ListChampionshipSeasons(championshipID int) ([]string, error) {
	return s.repo.ListChampionshipSeasons(championshipID)
}

func (s *FootballService) ListChampionshipResults(championshipID int, season string) ([]models.ChampionshipResult, error) {
	return s.repo.ListChampionshipResults(championshipID, season)
}

func (s *FootballService) ListMatches(championshipID *int) ([]models.Match, error) {
	items, err := s.repo.ListMatches(championshipID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	for i := range items {
		if items[i].Status == "scheduled" && kickoffReached(items[i], now) {
			if err := s.repo.StartMatch(items[i].ID, now); err == nil {
				items[i].Status = "live"
				items[i].StartedAt = &now
			}
		}
	}
	return items, nil
}

func (s *FootballService) ListMatchPlayerStats(matchID int) ([]models.MatchPlayerStats, error) {
	return s.repo.ListMatchPlayerStats(matchID)
}

func (s *FootballService) GetMatchByID(id int) (models.Match, bool, error) {
	return s.repo.GetMatchByID(id)
}

func (s *FootballService) GetMatchDetail(id int) (models.Match, bool, error) {
	return s.repo.GetMatchDetail(id)
}

func (s *FootballService) ListTeams(championshipID *int) ([]models.Team, error) {
	return s.repo.ListTeams(championshipID)
}

func (s *FootballService) GetTeamByID(id int) (models.Team, bool, error) {
	return s.repo.GetTeamByID(id)
}

func (s *FootballService) ListPlayers(teamID *int) ([]models.Player, error) {
	return s.repo.ListPlayers(teamID)
}

func (s *FootballService) GetPlayerByID(id int) (models.Player, bool, error) {
	return s.repo.GetPlayerByID(id)
}

func (s *FootballService) ListPlayerSeasonStats(playerID int, championshipID *int, season string) ([]models.PlayerSeasonStats, error) {
	return s.repo.ListPlayerSeasonStats(playerID, championshipID, season)
}

func (s *FootballService) ListPlayerMatchLog(playerID, limit int) ([]models.PlayerMatchLogItem, error) {
	return s.repo.ListPlayerMatchLog(playerID, limit)
}

func (s *FootballService) ListTeamSeasons(teamID int) ([]string, error) {
	return s.repo.ListTeamSeasons(teamID)
}

func (s *FootballService) ListTeamSquad(teamID int, season string) ([]models.Player, error) {
	if season == "" {
		seasons, err := s.repo.ListTeamSeasons(teamID)
		if err != nil {
			return nil, err
		}
		if len(seasons) == 0 {
			return []models.Player{}, nil
		}
		season = seasons[0]
	}
	return s.repo.ListTeamSquad(teamID, season)
}

func (s *FootballService) ListTeamTransfers(teamID int) ([]models.Transfer, error) {
	return s.repo.ListTeamTransfers(teamID)
}

func (s *FootballService) ListTeamCompetitionStats(teamID int) ([]models.TeamCompetitionStats, error) {
	return s.repo.ListTeamCompetitionStats(teamID)
}

func (s *FootballService) ListTeamChampionships(teamID int) ([]models.Championship, error) {
	return s.repo.ListTeamChampionships(teamID)
}

func (s *FootballService) ListTeamMatchLog(teamID, limit int) ([]models.TeamMatchLogItem, error) {
	return s.repo.ListTeamMatchLog(teamID, limit)
}

func (s *FootballService) Register(email, password string) (models.AuthResponse, error) {
	email = strings.TrimSpace(email)
	if _, err := mail.ParseAddress(email); err != nil {
		return models.AuthResponse{}, ErrInvalidState
	}
	if _, _, exists, err := s.repo.GetUserByEmail(email); err != nil {
		return models.AuthResponse{}, err
	} else if exists {
		return models.AuthResponse{}, ErrEmailTaken
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return models.AuthResponse{}, err
	}
	user, err := s.repo.CreateUser(email, hash, "user")
	if err != nil {
		return models.AuthResponse{}, err
	}
	token, err := s.auth.CreateToken(user.ID, user.Email, user.Role)
	if err != nil {
		return models.AuthResponse{}, err
	}
	return models.AuthResponse{Token: token, User: user}, nil
}

func (s *FootballService) Login(email, password string) (models.AuthResponse, error) {
	user, hash, ok, err := s.repo.GetUserByEmail(email)
	if err != nil {
		return models.AuthResponse{}, err
	}
	if !ok || !auth.CheckPassword(hash, password) {
		return models.AuthResponse{}, ErrInvalidCredentials
	}
	token, err := s.auth.CreateToken(user.ID, user.Email, user.Role)
	if err != nil {
		return models.AuthResponse{}, err
	}
	return models.AuthResponse{Token: token, User: user}, nil
}

func (s *FootballService) Me(userID int) (models.User, error) {
	user, ok, err := s.repo.GetUserByID(userID)
	if err != nil {
		return models.User{}, err
	}
	if !ok {
		return models.User{}, ErrNotFound
	}
	return user, nil
}

func (s *FootballService) SubscribeTeam(userID, teamID int) error {
	return s.repo.SubscribeTeam(userID, teamID)
}

func (s *FootballService) UnsubscribeTeam(userID, teamID int) error {
	return s.repo.UnsubscribeTeam(userID, teamID)
}

func (s *FootballService) SubscribePlayer(userID, playerID int) error {
	return s.repo.SubscribePlayer(userID, playerID)
}

func (s *FootballService) UnsubscribePlayer(userID, playerID int) error {
	return s.repo.UnsubscribePlayer(userID, playerID)
}

func (s *FootballService) ListUserTeamSubscriptions(userID int) ([]models.Team, error) {
	return s.repo.ListUserTeamSubscriptions(userID)
}

func (s *FootballService) ListUserPlayerSubscriptions(userID int) ([]models.Player, error) {
	return s.repo.ListUserPlayerSubscriptions(userID)
}

func (s *FootballService) CreateChampionship(name, chType string) (models.Championship, error) {
	return s.repo.CreateChampionship(name, chType)
}

func (s *FootballService) UpdateChampionship(id int, name, chType string) error {
	return s.repo.UpdateChampionship(id, name, chType)
}

func (s *FootballService) DeleteChampionship(id int) error {
	return s.repo.DeleteChampionship(id)
}

func (s *FootballService) UpdateChampionshipLogo(id int, logoURL string) error {
	return s.repo.UpdateChampionshipLogo(id, logoURL)
}

func (s *FootballService) CreateChampionshipSeason(championshipID int, season string) error {
	if season == "" {
		return ErrInvalidState
	}
	return s.repo.CreateChampionshipSeason(championshipID, season)
}

func (s *FootballService) CreateChampionshipGroup(championshipID int, season, groupName string) error {
	if season == "" || groupName == "" {
		return ErrInvalidState
	}
	return s.repo.CreateChampionshipGroup(championshipID, season, groupName)
}

func (s *FootballService) DeleteChampionshipGroup(championshipID int, season, groupName string) error {
	return s.repo.DeleteChampionshipGroup(championshipID, season, groupName)
}

func (s *FootballService) AddTeamToGroup(championshipID int, season, groupName string, teamID int) error {
	if teamID <= 0 {
		return ErrInvalidState
	}
	return s.repo.AddTeamToGroup(championshipID, season, groupName, teamID)
}

func (s *FootballService) RemoveTeamFromGroup(championshipID int, season, groupName string, teamID int) error {
	return s.repo.RemoveTeamFromGroup(championshipID, season, groupName, teamID)
}

func (s *FootballService) CreateZoneRule(championshipID int, season, name, color, positions string, startPos, endPos int) (models.ZoneRule, error) {
	positions = normalizePositions(positions)
	if name == "" || (positions == "" && (startPos <= 0 || endPos < startPos)) {
		return models.ZoneRule{}, ErrInvalidState
	}
	if color == "" {
		color = "#3b82f6"
	}
	return s.repo.CreateZoneRule(championshipID, season, name, color, positions, startPos, endPos)
}

func (s *FootballService) UpdateZoneRule(id int, name, color, positions string, startPos, endPos int) (models.ZoneRule, error) {
	positions = normalizePositions(positions)
	if id <= 0 || name == "" || (positions == "" && (startPos <= 0 || endPos < startPos)) {
		return models.ZoneRule{}, ErrInvalidState
	}
	if color == "" {
		color = "#3b82f6"
	}
	return s.repo.UpdateZoneRule(id, name, color, positions, startPos, endPos)
}

func (s *FootballService) DeleteZoneRule(id int) error {
	return s.repo.DeleteZoneRule(id)
}

func normalizePositions(value string) string {
	parts := strings.Split(value, ",")
	seen := map[int]bool{}
	result := []string{}
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		pos, err := strconv.Atoi(part)
		if err != nil || pos <= 0 || seen[pos] {
			return ""
		}
		seen[pos] = true
		result = append(result, strconv.Itoa(pos))
	}
	return strings.Join(result, ",")
}

func (s *FootballService) CreatePlayoffStage(championshipID int, season, startRound string) error {
	if season == "" {
		return ErrInvalidState
	}
	return s.repo.CreatePlayoffStage(championshipID, season, startRound)
}

func (s *FootballService) DeletePlayoffStage(championshipID int, season string) error {
	return s.repo.DeletePlayoffStage(championshipID, season)
}

func (s *FootballService) UpdateMatchTeams(id int, homeTeamID, awayTeamID *int) error {
	return s.repo.UpdateMatchTeams(id, homeTeamID, awayTeamID)
}

func (s *FootballService) CreateTeam(name, shortName, teamType string) (models.Team, error) {
	return s.repo.CreateTeam(name, shortName, teamType)
}

func (s *FootballService) UpdateTeam(id int, name, shortName, teamType, coachName string) error {
	return s.repo.UpdateTeam(id, name, shortName, teamType, coachName)
}

func (s *FootballService) DeleteTeam(id int) error {
	return s.repo.DeleteTeam(id)
}

func (s *FootballService) UpdateTeamLogo(id int, logoURL string) error {
	return s.repo.UpdateTeamLogo(id, logoURL)
}

func (s *FootballService) CreatePlayer(fullName, position, nationality string, marketValue int64) (models.Player, error) {
	return s.repo.CreatePlayer(fullName, position, nationality, marketValue)
}

func (s *FootballService) UpdatePlayer(id int, fullName, position, nationality, birthDate string, marketValue int64) error {
	return s.repo.UpdatePlayer(id, fullName, position, nationality, birthDate, marketValue)
}

func (s *FootballService) DeletePlayer(id int) error {
	return s.repo.DeletePlayer(id)
}

func (s *FootballService) UpdatePlayerPhoto(id int, photoURL string) error {
	return s.repo.UpdatePlayerPhoto(id, photoURL)
}

func (s *FootballService) AddPlayerToSquad(teamID, playerID int, season string) error {
	return s.repo.AddPlayerToSquad(teamID, playerID, season)
}

func (s *FootballService) CreateTransfer(playerID int, fromTeamID *int, toTeamID int, fee int64, transferDate time.Time, season string) (models.Transfer, error) {
	if playerID <= 0 || toTeamID <= 0 || fee < 0 || season == "" || transferDate.IsZero() {
		return models.Transfer{}, ErrInvalidState
	}
	toTeam, ok, err := s.repo.GetTeamByID(toTeamID)
	if err != nil {
		return models.Transfer{}, err
	}
	if !ok {
		return models.Transfer{}, ErrNotFound
	}
	if fromTeamID != nil {
		fromTeam, ok, err := s.repo.GetTeamByID(*fromTeamID)
		if err != nil {
			return models.Transfer{}, err
		}
		if !ok {
			return models.Transfer{}, ErrNotFound
		}
		if fromTeam.TeamType != toTeam.TeamType {
			return models.Transfer{}, ErrInvalidState
		}
	}
	return s.repo.CreateTransfer(playerID, fromTeamID, toTeamID, fee, transferDate, season)
}

func (s *FootballService) CreateMatch(championshipID int, season string, homeTeamID, awayTeamID int, date time.Time) (models.Match, error) {
	return s.repo.CreateMatch(championshipID, season, homeTeamID, awayTeamID, date)
}

func (s *FootballService) CreateLeagueMatch(championshipID int, season string, homeTeamID, awayTeamID, roundNumber int, date time.Time) (models.Match, error) {
	if homeTeamID <= 0 || awayTeamID <= 0 || homeTeamID == awayTeamID {
		return models.Match{}, ErrInvalidState
	}
	if season == "" {
		resolved, err := s.ResolveChampionshipSeason(championshipID, "")
		if err != nil {
			return models.Match{}, err
		}
		season = resolved
	}
	teams, err := s.repo.ListTeamsByChampionshipSeason(championshipID, season)
	if err != nil {
		return models.Match{}, err
	}
	teamSet := map[int]bool{}
	for _, team := range teams {
		teamSet[team.ID] = true
	}
	if !teamSet[homeTeamID] || !teamSet[awayTeamID] {
		return models.Match{}, ErrTeamNotInSeason
	}
	groupName, hasCommonGroup, err := s.repo.FindCommonGroupForTeams(championshipID, season, homeTeamID, awayTeamID)
	if err != nil {
		return models.Match{}, err
	}
	hasGroups, err := s.repo.HasGroups(championshipID, season)
	if err != nil {
		return models.Match{}, err
	}
	if hasGroups && !hasCommonGroup {
		return models.Match{}, ErrTeamNotInSeason
	}
	maxRound := (len(teams) - 1) * 2
	if maxRound < 1 {
		return models.Match{}, ErrInvalidState
	}
	rounds, err := s.repo.ListLeagueRoundMatches(championshipID, season)
	if err != nil {
		return models.Match{}, err
	}
	if roundNumber == 0 {
		for _, match := range rounds {
			if match.RoundNumber > roundNumber {
				roundNumber = match.RoundNumber
			}
		}
		roundNumber++
	}
	if roundNumber > maxRound {
		return models.Match{}, ErrRoundLimit
	}
	for _, match := range rounds {
		if match.RoundNumber != roundNumber {
			continue
		}
		if match.HomeTeamID == homeTeamID || match.AwayTeamID == homeTeamID || match.HomeTeamID == awayTeamID || match.AwayTeamID == awayTeamID {
			return models.Match{}, ErrTeamBusyInRound
		}
	}
	if hasCommonGroup {
		return s.repo.CreateGroupMatch(championshipID, season, groupName, homeTeamID, awayTeamID, roundNumber, date)
	}
	return s.repo.CreateLeagueMatch(championshipID, season, homeTeamID, awayTeamID, roundNumber, date)
}

func (s *FootballService) UpdateMatchResult(id int, homeScore, awayScore int, wentExtraTime, wentPenalties bool, homePenaltyScore, awayPenaltyScore int) error {
	if homeScore < 0 || awayScore < 0 || homePenaltyScore < 0 || awayPenaltyScore < 0 {
		return ErrInvalidState
	}
	if !wentPenalties {
		homePenaltyScore = 0
		awayPenaltyScore = 0
	}
	if wentPenalties {
		wentExtraTime = true
	}
	return s.repo.UpdateMatchResult(id, homeScore, awayScore, wentExtraTime, wentPenalties, homePenaltyScore, awayPenaltyScore)
}

func (s *FootballService) UpdateMatchStatus(id int, status string) error {
	if status != "scheduled" && status != "live" && status != "finished" {
		return ErrInvalidState
	}
	return s.repo.UpdateMatchStatus(id, status)
}

func (s *FootballService) UpdateMatchSchedule(id int, date time.Time) error {
	if id <= 0 || date.IsZero() {
		return ErrInvalidState
	}
	return s.repo.UpdateMatchSchedule(id, date)
}

func (s *FootballService) GetMatchLive(matchID int) (models.MatchLiveState, error) {
	match, ok, err := s.repo.GetMatchDetail(matchID)
	if err != nil {
		return models.MatchLiveState{}, err
	}
	if !ok {
		return models.MatchLiveState{}, ErrNotFound
	}
	if match.Status == "scheduled" && kickoffReached(match, time.Now()) {
		if match.HomeTeamID <= 0 || match.AwayTeamID <= 0 {
			return models.MatchLiveState{}, ErrInvalidState
		}
		if err := s.repo.StartMatch(matchID, time.Now()); err != nil {
			return models.MatchLiveState{}, err
		}
		match, ok, err = s.repo.GetMatchDetail(matchID)
		if err != nil {
			return models.MatchLiveState{}, err
		}
		if !ok {
			return models.MatchLiveState{}, ErrNotFound
		}
	}
	events, err := s.repo.ListMatchEvents(matchID)
	if err != nil {
		return models.MatchLiveState{}, err
	}
	if events == nil {
		events = []models.MatchEvent{}
	}
	homeSquad, err := s.repo.ListTeamSquad(match.HomeTeamID, match.Season)
	if err != nil {
		return models.MatchLiveState{}, err
	}
	awaySquad, err := s.repo.ListTeamSquad(match.AwayTeamID, match.Season)
	if err != nil {
		return models.MatchLiveState{}, err
	}
	if homeSquad == nil {
		homeSquad = []models.Player{}
	}
	if awaySquad == nil {
		awaySquad = []models.Player{}
	}
	homeLineup, err := s.repo.ListMatchLineup(match.ID, match.HomeTeamID)
	if err != nil {
		return models.MatchLiveState{}, err
	}
	awayLineup, err := s.repo.ListMatchLineup(match.ID, match.AwayTeamID)
	if err != nil {
		return models.MatchLiveState{}, err
	}
	if len(homeLineup) > 0 {
		homeSquad = matchLineupPlayers(homeLineup)
	}
	if len(awayLineup) > 0 {
		awaySquad = matchLineupPlayers(awayLineup)
	}
	homeTeam, _, _ := s.repo.GetTeamByID(match.HomeTeamID)
	awayTeam, _, _ := s.repo.GetTeamByID(match.AwayTeamID)
	clock := matchclock.Compute(match, time.Now())
	return models.MatchLiveState{
		MatchID:      match.ID,
		Status:       match.Status,
		HomeScore:    match.HomeScore,
		AwayScore:    match.AwayScore,
		CurrentHalf:  match.CurrentHalf,
		IsOnBreak:    match.IsOnBreak,
		DisplayTime:  clock.Display,
		MatchMinute:  clock.Minute,
		ExtraMinute:  clock.ExtraMinute,
		MatchSecond:  clock.Second,
		HomeTeamID:   match.HomeTeamID,
		AwayTeamID:   match.AwayTeamID,
		HomeTeamName: match.HomeTeamName,
		AwayTeamName: match.AwayTeamName,
		HomeLogoURL:  match.HomeLogoURL,
		AwayLogoURL:  match.AwayLogoURL,
		HomeCoach:    homeTeam.CoachName,
		AwayCoach:    awayTeam.CoachName,
		Events:       events,
		HomeSquad:    homeSquad,
		AwaySquad:    awaySquad,
	}, nil
}

func matchLineupPlayers(items []models.MatchLineupPlayer) []models.Player {
	players := make([]models.Player, 0, len(items))
	for _, item := range items {
		players = append(players, item.Player)
	}
	return players
}

func kickoffReached(match models.Match, now time.Time) bool {
	hour, minute := 20, 0
	if match.KickoffTime != "" {
		if parsed, err := time.Parse("15:04:05", match.KickoffTime); err == nil {
			hour, minute = parsed.Hour(), parsed.Minute()
		} else if parsed, err := time.Parse("15:04", match.KickoffTime); err == nil {
			hour, minute = parsed.Hour(), parsed.Minute()
		}
	}
	kickoff := time.Date(match.Date.Year(), match.Date.Month(), match.Date.Day(), hour, minute, 0, 0, time.Local)
	return !now.Before(kickoff)
}

func (s *FootballService) StartMatch(matchID int) error {
	match, ok, err := s.repo.GetMatchDetail(matchID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	if match.Status != "scheduled" {
		return ErrInvalidState
	}
	if match.HomeTeamID <= 0 || match.AwayTeamID <= 0 {
		return ErrInvalidState
	}
	return s.repo.StartMatch(matchID, time.Now())
}

func (s *FootballService) UpdateMatchLineup(matchID, teamID int, starters, bench []int) error {
	match, ok, err := s.repo.GetMatchDetail(matchID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	if match.Status != "scheduled" || (teamID != match.HomeTeamID && teamID != match.AwayTeamID) || len(bench) > 9 || len(starters) > 11 {
		return ErrInvalidState
	}
	seen := map[int]bool{}
	for _, id := range append(append([]int{}, starters...), bench...) {
		if id <= 0 || seen[id] {
			return ErrInvalidState
		}
		seen[id] = true
	}
	squad, err := s.repo.ListTeamSquad(teamID, match.Season)
	if err != nil {
		return err
	}
	allowed := map[int]bool{}
	for _, player := range squad {
		allowed[player.ID] = true
	}
	for id := range seen {
		if !allowed[id] {
			return ErrInvalidState
		}
	}
	return s.repo.ReplaceMatchLineup(matchID, teamID, starters, bench)
}

func (s *FootballService) StartBreak(matchID int) error {
	match, ok, err := s.repo.GetMatchDetail(matchID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	if match.Status != "live" || match.IsOnBreak {
		return ErrInvalidState
	}
	clock := matchclock.Compute(match, time.Now())
	return s.repo.StartBreak(matchID, time.Now(), clock.Minute, clock.ExtraMinute, clock.Second)
}

func (s *FootballService) EndBreak(matchID int) error {
	match, ok, err := s.repo.GetMatchDetail(matchID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	if match.Status != "live" || !match.IsOnBreak {
		return ErrInvalidState
	}
	return s.repo.EndBreak(matchID, time.Now())
}

func (s *FootballService) FinishMatch(matchID int) error {
	match, ok, err := s.repo.GetMatchDetail(matchID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	if match.Status != "live" {
		return ErrInvalidState
	}
	return s.repo.FinishMatch(matchID)
}

func (s *FootballService) AddMatchEvent(matchID int, eventType string, teamID int, playerID, relatedPlayerID, minute, extraMinute, second *int) (models.MatchEvent, error) {
	match, ok, err := s.repo.GetMatchDetail(matchID)
	if err != nil {
		return models.MatchEvent{}, err
	}
	if !ok {
		return models.MatchEvent{}, ErrNotFound
	}
	if match.Status != "live" || match.IsOnBreak {
		return models.MatchEvent{}, ErrInvalidState
	}

	clock := matchclock.Compute(match, time.Now())
	eventMinute := clock.Minute
	eventExtra := clock.ExtraMinute
	eventSecond := clock.Second
	if minute != nil {
		if *minute < 0 || *minute > 130 {
			return models.MatchEvent{}, ErrInvalidState
		}
		eventMinute = *minute
		eventExtra = 0
		eventSecond = 0
	}
	if extraMinute != nil {
		if *extraMinute < 0 || *extraMinute > 30 {
			return models.MatchEvent{}, ErrInvalidState
		}
		eventExtra = *extraMinute
	}
	if second != nil {
		if *second < 0 || *second > 59 {
			return models.MatchEvent{}, ErrInvalidState
		}
		eventSecond = *second
	}
	if eventMinute == 0 && eventSecond == 0 {
		return models.MatchEvent{}, ErrInvalidState
	}
	if match.Status == "live" && eventMinute > clock.Minute+clock.ExtraMinute {
		return models.MatchEvent{}, ErrInvalidState
	}
	event := models.MatchEvent{
		MatchID:         matchID,
		EventType:       eventType,
		TeamID:          teamID,
		PlayerID:        playerID,
		RelatedPlayerID: relatedPlayerID,
		MatchMinute:     eventMinute,
		ExtraMinute:     eventExtra,
		MatchSecond:     eventSecond,
	}

	created, err := s.repo.AddMatchEvent(event)
	if err != nil {
		return models.MatchEvent{}, err
	}

	if eventType == "yellow_card" && playerID != nil {
		count, err := s.repo.CountMatchPlayerEvents(matchID, "yellow_card", *playerID)
		if err != nil {
			return models.MatchEvent{}, err
		}
		if count >= 2 {
			red := event
			red.EventType = "red_card"
			if _, err := s.repo.AddMatchEvent(red); err != nil {
				return models.MatchEvent{}, err
			}
		}
	}

	if eventType == "goal" {
		homeScore, awayScore := match.HomeScore, match.AwayScore
		if teamID == match.HomeTeamID {
			homeScore++
		} else if teamID == match.AwayTeamID {
			awayScore++
		}
		if err := s.repo.UpdateMatchScore(matchID, homeScore, awayScore); err != nil {
			return models.MatchEvent{}, err
		}
	}

	return created, nil
}

func (s *FootballService) BuildStandings(championshipID int, season string) ([]models.StandingRow, error) {
	resp, err := s.BuildStandingsResponse(championshipID, season)
	if err != nil {
		return nil, err
	}
	return resp.Rows, nil
}
