package service

import (
	"sort"
	"strconv"
	"strings"

	"footballscore/internal/models"
)

func (s *FootballService) GetChampionshipInfo(championshipID int, season string) (models.ChampionshipInfo, error) {
	champ, ok, err := s.repo.GetChampionship(championshipID)
	if err != nil {
		return models.ChampionshipInfo{}, err
	}
	if !ok {
		return models.ChampionshipInfo{}, ErrNotFound
	}
	if season == "" {
		season, err = s.ResolveChampionshipSeason(championshipID, "")
		if err != nil {
			return models.ChampionshipInfo{}, err
		}
	}
	groups, err := s.repo.ListChampionshipGroups(championshipID, season)
	if err != nil {
		return models.ChampionshipInfo{}, err
	}
	hasPlayoff, err := s.repo.HasPlayoffMatches(championshipID, season)
	if err != nil {
		return models.ChampionshipInfo{}, err
	}
	return models.ChampionshipInfo{
		Championship: champ,
		Season:       season,
		Groups:       groups,
		HasPlayoff:   hasPlayoff,
	}, nil
}

func (s *FootballService) BuildStandingsResponse(championshipID int, season string) (models.StandingsResponse, error) {
	champ, ok, err := s.repo.GetChampionship(championshipID)
	if err != nil {
		return models.StandingsResponse{}, err
	}
	if !ok {
		return models.StandingsResponse{}, ErrNotFound
	}
	rows, err := s.buildLeagueStandings(championshipID, season, "")
	if err != nil {
		return models.StandingsResponse{}, err
	}
	customZones, err := s.repo.ListZoneRules(championshipID, season)
	if err != nil {
		return models.StandingsResponse{}, err
	}
	if len(customZones) > 0 {
		applyCustomZones(rows, customZones)
	} else {
		applyZones(rows, champ, len(rows))
	}
	return models.StandingsResponse{
		Rows: rows,
		Rules: models.StandingRules{
			UCLSpots:        champ.UCLSpots,
			UELSpots:        champ.UELSpots,
			ConferenceSpots: champ.ConferenceSpots,
			RelegationSpots: champ.RelegationSpots,
			TotalTeams:      len(rows),
			Zones:           customZones,
		},
	}, nil
}

func (s *FootballService) BuildGroupStandings(championshipID int, season string) ([]models.GroupStandings, error) {
	groups, err := s.repo.ListChampionshipGroups(championshipID, season)
	if err != nil {
		return nil, err
	}
	result := make([]models.GroupStandings, 0, len(groups))
	for _, group := range groups {
		rows, err := s.buildLeagueStandings(championshipID, season, group)
		if err != nil {
			return nil, err
		}
		applyGroupQualification(rows)
		result = append(result, models.GroupStandings{GroupName: group, Rows: rows})
	}
	return result, nil
}

func (s *FootballService) buildLeagueStandings(championshipID int, season, groupName string) ([]models.StandingRow, error) {
	var teams []models.Team
	var matches []models.Match
	var err error

	if groupName != "" {
		teams, err = s.repo.ListGroupTeams(championshipID, season, groupName)
		if err != nil {
			return nil, err
		}
		matches, err = s.repo.ListGroupMatches(championshipID, season, groupName)
	} else {
		teams, err = s.repo.ListTeamsByChampionshipSeason(championshipID, season)
		if err != nil {
			return nil, err
		}
		allMatches, err := s.repo.ListMatchesByChampionshipSeason(championshipID, season)
		if err != nil {
			return nil, err
		}
		for _, m := range allMatches {
			if m.Stage == "" || m.Stage == "league" {
				matches = append(matches, m)
			}
		}
	}
	if err != nil {
		return nil, err
	}

	teamMap := map[int]models.StandingRow{}
	for _, t := range teams {
		teamMap[t.ID] = models.StandingRow{
			TeamID:      t.ID,
			TeamName:    t.Name,
			LogoURL:     t.LogoURL,
			TeamCountry: t.Country,
		}
	}

	for _, m := range matches {
		if m.Season != season || m.Status != "finished" {
			continue
		}
		home, okHome := teamMap[m.HomeTeamID]
		away, okAway := teamMap[m.AwayTeamID]
		if !okHome || !okAway {
			continue
		}
		accumulateStanding(&home, &away, m.HomeScore, m.AwayScore)
		teamMap[m.HomeTeamID] = home
		teamMap[m.AwayTeamID] = away
	}

	rows := make([]models.StandingRow, 0, len(teamMap))
	for _, row := range teamMap {
		rows = append(rows, row)
	}
	sortStandings(rows)
	for i := range rows {
		rows[i].Position = i + 1
	}
	return rows, nil
}

func accumulateStanding(home, away *models.StandingRow, homeScore, awayScore int) {
	home.Played++
	away.Played++
	home.GoalsFor += homeScore
	home.GoalsAgainst += awayScore
	away.GoalsFor += awayScore
	away.GoalsAgainst += homeScore
	switch {
	case homeScore > awayScore:
		home.Wins++
		home.Points += 3
		away.Losses++
	case homeScore < awayScore:
		away.Wins++
		away.Points += 3
		home.Losses++
	default:
		home.Draws++
		away.Draws++
		home.Points++
		away.Points++
	}
	home.GoalDiff = home.GoalsFor - home.GoalsAgainst
	away.GoalDiff = away.GoalsFor - away.GoalsAgainst
}

func sortStandings(rows []models.StandingRow) {
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Points != rows[j].Points {
			return rows[i].Points > rows[j].Points
		}
		if rows[i].GoalDiff != rows[j].GoalDiff {
			return rows[i].GoalDiff > rows[j].GoalDiff
		}
		if rows[i].GoalsFor != rows[j].GoalsFor {
			return rows[i].GoalsFor > rows[j].GoalsFor
		}
		return rows[i].TeamName < rows[j].TeamName
	})
}

func applyZones(rows []models.StandingRow, champ models.Championship, total int) {
	for i := range rows {
		pos := i + 1
		switch {
		case pos <= champ.UCLSpots:
			rows[i].Zone = "ucl"
		case pos <= champ.UCLSpots+champ.UELSpots:
			rows[i].Zone = "uel"
		case pos <= champ.UCLSpots+champ.UELSpots+champ.ConferenceSpots:
			rows[i].Zone = "conference"
		case total > 0 && pos > total-champ.RelegationSpots:
			rows[i].Zone = "relegation"
		}
	}
}

func applyGroupQualification(rows []models.StandingRow) {
	for i := range rows {
		pos := i + 1
		switch pos {
		case 1, 2:
			rows[i].Zone = "ucl"
		case 3:
			rows[i].Zone = "uel"
		default:
			rows[i].Zone = ""
		}
	}
}

func applyCustomZones(rows []models.StandingRow, zones []models.ZoneRule) {
	for i := range rows {
		pos := i + 1
		for _, zone := range zones {
			if zoneAppliesToPosition(zone, pos) {
				rows[i].Zone = zone.ZoneKey
				rows[i].ZoneName = zone.Name
				rows[i].ZoneColor = zone.Color
				break
			}
		}
	}
}

func zoneAppliesToPosition(zone models.ZoneRule, pos int) bool {
	if zone.Positions != "" {
		for _, raw := range strings.Split(zone.Positions, ",") {
			item, err := strconv.Atoi(strings.TrimSpace(raw))
			if err == nil && item == pos {
				return true
			}
		}
		return false
	}
	return pos >= zone.StartPos && pos <= zone.EndPos
}

func (s *FootballService) GetPlayoffBracket(championshipID int, season string) (models.PlayoffBracket, error) {
	matches, err := s.repo.ListPlayoffMatches(championshipID, season)
	if err != nil {
		return models.PlayoffBracket{}, err
	}
	order := []string{}
	rounds := map[string][]models.PlayoffMatch{}
	seen := map[string]bool{}
	for _, m := range matches {
		if !seen[m.PlayoffRound] {
			seen[m.PlayoffRound] = true
			order = append(order, m.PlayoffRound)
		}
		rounds[m.PlayoffRound] = append(rounds[m.PlayoffRound], m)
	}
	return models.PlayoffBracket{Rounds: rounds, Order: order}, nil
}

func (s *FootballService) GetRoundFixtures(championshipID int, season string) ([]models.RoundFixtures, error) {
	matches, err := s.repo.ListLeagueRoundMatches(championshipID, season)
	if err != nil {
		return nil, err
	}
	roundMap := map[int][]models.MatchRoundItem{}
	var roundNums []int
	seen := map[int]bool{}
	for _, m := range matches {
		rn := m.RoundNumber
		if rn == 0 {
			continue
		}
		roundMap[rn] = append(roundMap[rn], m)
		if !seen[rn] {
			seen[rn] = true
			roundNums = append(roundNums, rn)
		}
	}
	sort.Ints(roundNums)
	result := make([]models.RoundFixtures, 0, len(roundNums))
	for _, rn := range roundNums {
		result = append(result, models.RoundFixtures{
			RoundNumber: rn,
			Matches:     roundMap[rn],
		})
	}
	return result, nil
}
