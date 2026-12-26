import type { Match, Standing } from "../types";

const kickoff = (days: number, hour: number) => {
  const date = new Date();
  date.setDate(date.getDate() + days);
  date.setHours(hour, 0, 0, 0);
  return date.toISOString();
};

export const demoMatches: Match[] = [
  { id: "1", league: "Premier League", home_team: "Arsenal", away_team: "Liverpool", home_code: "ARS", away_code: "LIV", kickoff_at: kickoff(0, 17), venue: "Emirates Stadium" },
  { id: "2", league: "Ligue 1", home_team: "Paris SG", away_team: "Marseille", home_code: "PSG", away_code: "OM", kickoff_at: kickoff(0, 20), venue: "Parc des Princes" },
  { id: "3", league: "La Liga", home_team: "Real Madrid", away_team: "Atlético", home_code: "RMA", away_code: "ATM", kickoff_at: kickoff(1, 19), venue: "Santiago Bernabéu" },
  { id: "4", league: "Serie A", home_team: "Inter", away_team: "Juventus", home_code: "INT", away_code: "JUV", kickoff_at: kickoff(2, 19), venue: "San Siro" },
  { id: "5", league: "Ligue 1", home_team: "Monaco", away_team: "Lyon", home_code: "ASM", away_code: "OL", kickoff_at: kickoff(2, 16), venue: "Stade Louis-II" },
  { id: "6", league: "Bundesliga", home_team: "Bayern Munich", away_team: "Borussia Dortmund", home_code: "FCB", away_code: "BVB", kickoff_at: kickoff(3, 18), venue: "Allianz Arena" },
  { id: "7", league: "Ligue des champions", home_team: "Real Madrid", away_team: "Manchester City", home_code: "RMA", away_code: "MCI", kickoff_at: kickoff(3, 20), venue: "Santiago Bernabéu" },
  { id: "8", league: "Eredivisie", home_team: "Ajax", away_team: "PSV", home_code: "AJA", away_code: "PSV", kickoff_at: kickoff(4, 18), venue: "Johan Cruyff Arena" },
  { id: "9", league: "Brasileirão Série A", home_team: "Flamengo", away_team: "Palmeiras", home_code: "FLA", away_code: "PAL", kickoff_at: kickoff(5, 21), venue: "Maracanã" },
  { id: "10", league: "Championship", home_team: "Leeds United", away_team: "Leicester City", home_code: "LEE", away_code: "LEI", kickoff_at: kickoff(6, 17), venue: "Elland Road" },
  { id: "11", league: "Primeira Liga", home_team: "Benfica", away_team: "Porto", home_code: "BEN", away_code: "POR", kickoff_at: kickoff(7, 19), venue: "Estádio da Luz" },
  { id: "12", league: "Coupe du monde", home_team: "France", away_team: "Brésil", home_code: "FRA", away_code: "BRA", kickoff_at: kickoff(8, 20), venue: "Stade à confirmer" },
  { id: "13", league: "Euro", home_team: "Espagne", away_team: "Portugal", home_code: "ESP", away_code: "POR", kickoff_at: kickoff(9, 20), venue: "Stade à confirmer" },
  { id: "14", league: "Copa Libertadores", home_team: "River Plate", away_team: "Flamengo", home_code: "RIV", away_code: "FLA", kickoff_at: kickoff(10, 20), venue: "Estadio Monumental" },
];

export const demoResults: Match[] = [
  { id: "result-1", league: "Premier League", home_team: "Arsenal", away_team: "Liverpool", home_code: "ARS", away_code: "LIV", kickoff_at: kickoff(-1, 17), venue: "Emirates Stadium", home_score: 2, away_score: 1 },
  { id: "result-2", league: "Ligue 1", home_team: "Paris SG", away_team: "Marseille", home_code: "PSG", away_code: "OM", kickoff_at: kickoff(-2, 20), venue: "Parc des Princes", home_score: 3, away_score: 1 },
  { id: "result-3", league: "Ligue des champions", home_team: "Real Madrid", away_team: "Manchester City", home_code: "RMA", away_code: "MCI", kickoff_at: kickoff(-3, 20), venue: "Santiago Bernabéu", home_score: 1, away_score: 1 },
  { id: "result-4", league: "Bundesliga", home_team: "Bayern Munich", away_team: "Borussia Dortmund", home_code: "FCB", away_code: "BVB", kickoff_at: kickoff(-4, 18), venue: "Allianz Arena", home_score: 2, away_score: 0 },
];

export const demoStandings: Standing[] = [
  { position: 1, team: "Paris SG", team_code: "PSG", played: 18, won: 14, drawn: 3, lost: 1, goal_difference: 31, points: 45 },
  { position: 2, team: "Marseille", team_code: "OM", played: 18, won: 12, drawn: 4, lost: 2, goal_difference: 18, points: 40 },
  { position: 3, team: "Monaco", team_code: "ASM", played: 18, won: 10, drawn: 4, lost: 4, goal_difference: 12, points: 34 },
  { position: 4, team: "Lille", team_code: "LOSC", played: 18, won: 9, drawn: 5, lost: 4, goal_difference: 10, points: 32 },
  { position: 5, team: "Lyon", team_code: "OL", played: 18, won: 8, drawn: 4, lost: 6, goal_difference: 7, points: 28 },
  { position: 6, team: "Lens", team_code: "RCL", played: 18, won: 7, drawn: 6, lost: 5, goal_difference: 5, points: 27 },
  { position: 7, team: "Nice", team_code: "OGCN", played: 18, won: 7, drawn: 5, lost: 6, goal_difference: 2, points: 26 },
  { position: 8, team: "Rennes", team_code: "SRFC", played: 18, won: 6, drawn: 5, lost: 7, goal_difference: 1, points: 23 },
];

export const demoStandingsByLeague: Record<string, Standing[]> = {
  "Ligue 1": demoStandings,
  "Premier League": [
    { position: 1, team: "Liverpool", team_code: "LIV", played: 20, won: 15, drawn: 3, lost: 2, goal_difference: 28, points: 48 },
    { position: 2, team: "Arsenal", team_code: "ARS", played: 20, won: 13, drawn: 5, lost: 2, goal_difference: 24, points: 44 },
    { position: 3, team: "Manchester City", team_code: "MCI", played: 20, won: 13, drawn: 4, lost: 3, goal_difference: 22, points: 43 },
    { position: 4, team: "Chelsea", team_code: "CHE", played: 20, won: 11, drawn: 4, lost: 5, goal_difference: 12, points: 37 },
  ],
  "La Liga": [
    { position: 1, team: "Real Madrid", team_code: "RMA", played: 19, won: 15, drawn: 3, lost: 1, goal_difference: 29, points: 48 },
    { position: 2, team: "Barcelona", team_code: "BAR", played: 19, won: 12, drawn: 5, lost: 2, goal_difference: 22, points: 41 },
    { position: 3, team: "Atlético Madrid", team_code: "ATM", played: 19, won: 12, drawn: 3, lost: 4, goal_difference: 18, points: 39 },
    { position: 4, team: "Girona", team_code: "GIR", played: 19, won: 10, drawn: 4, lost: 5, goal_difference: 11, points: 34 },
  ],
  "Serie A": [
    { position: 1, team: "Inter", team_code: "INT", played: 19, won: 15, drawn: 3, lost: 1, goal_difference: 32, points: 48 },
    { position: 2, team: "Juventus", team_code: "JUV", played: 19, won: 14, drawn: 4, lost: 1, goal_difference: 20, points: 46 },
    { position: 3, team: "AC Milan", team_code: "MIL", played: 19, won: 12, drawn: 3, lost: 4, goal_difference: 15, points: 39 },
    { position: 4, team: "Napoli", team_code: "NAP", played: 19, won: 10, drawn: 4, lost: 5, goal_difference: 12, points: 34 },
  ],
  Bundesliga: [
    { position: 1, team: "Bayern Munich", team_code: "FCB", played: 18, won: 14, drawn: 3, lost: 1, goal_difference: 38, points: 45 },
    { position: 2, team: "Borussia Dortmund", team_code: "BVB", played: 18, won: 12, drawn: 4, lost: 2, goal_difference: 22, points: 40 },
    { position: 3, team: "Bayer Leverkusen", team_code: "B04", played: 18, won: 10, drawn: 5, lost: 3, goal_difference: 16, points: 35 },
    { position: 4, team: "RB Leipzig", team_code: "RBL", played: 18, won: 10, drawn: 3, lost: 5, goal_difference: 12, points: 33 },
  ],
  "Ligue des champions": [
    { position: 1, team: "Real Madrid", team_code: "RMA", played: 8, won: 7, drawn: 0, lost: 1, goal_difference: 12, points: 21 },
    { position: 2, team: "Manchester City", team_code: "MCI", played: 8, won: 6, drawn: 2, lost: 0, goal_difference: 11, points: 20 },
    { position: 3, team: "Bayern Munich", team_code: "FCB", played: 8, won: 6, drawn: 1, lost: 1, goal_difference: 8, points: 19 },
    { position: 4, team: "Paris SG", team_code: "PSG", played: 8, won: 5, drawn: 2, lost: 1, goal_difference: 6, points: 17 },
  ],
  Eredivisie: [
    { position: 1, team: "PSV", team_code: "PSV", played: 18, won: 17, drawn: 1, lost: 0, goal_difference: 42, points: 52 },
    { position: 2, team: "Feyenoord", team_code: "FEY", played: 18, won: 13, drawn: 3, lost: 2, goal_difference: 32, points: 42 },
    { position: 3, team: "Twente", team_code: "TWE", played: 18, won: 11, drawn: 4, lost: 3, goal_difference: 20, points: 37 },
    { position: 4, team: "AZ", team_code: "AZ", played: 18, won: 10, drawn: 4, lost: 4, goal_difference: 15, points: 34 },
  ],
  "Brasileirão Série A": [
    { position: 1, team: "Palmeiras", team_code: "PAL", played: 38, won: 20, drawn: 10, lost: 8, goal_difference: 31, points: 70 },
    { position: 2, team: "Grêmio", team_code: "GRE", played: 38, won: 21, drawn: 5, lost: 12, goal_difference: 7, points: 68 },
    { position: 3, team: "Atlético Mineiro", team_code: "CAM", played: 38, won: 19, drawn: 9, lost: 10, goal_difference: 11, points: 66 },
    { position: 4, team: "Flamengo", team_code: "FLA", played: 38, won: 19, drawn: 9, lost: 10, goal_difference: 18, points: 66 },
  ],
  "Copa Libertadores": [
    { position: 1, group: "GROUP_A", team: "Flamengo", team_code: "FLA", played: 6, won: 4, drawn: 1, lost: 1, goal_difference: 9, points: 13 },
    { position: 2, group: "GROUP_A", team: "Palmeiras", team_code: "PAL", played: 6, won: 3, drawn: 2, lost: 1, goal_difference: 6, points: 11 },
    { position: 1, group: "GROUP_B", team: "River Plate", team_code: "RIV", played: 6, won: 5, drawn: 1, lost: 0, goal_difference: 10, points: 16 },
    { position: 2, group: "GROUP_B", team: "Nacional", team_code: "NAC", played: 6, won: 3, drawn: 1, lost: 2, goal_difference: 3, points: 10 },
  ],
  Championship: [
    { position: 1, team: "Leicester City", team_code: "LEI", played: 24, won: 19, drawn: 2, lost: 3, goal_difference: 37, points: 59 },
    { position: 2, team: "Ipswich Town", team_code: "IPS", played: 24, won: 16, drawn: 5, lost: 3, goal_difference: 18, points: 53 },
    { position: 3, team: "Leeds United", team_code: "LEE", played: 24, won: 14, drawn: 6, lost: 4, goal_difference: 24, points: 48 },
    { position: 4, team: "Southampton", team_code: "SOU", played: 24, won: 14, drawn: 5, lost: 5, goal_difference: 16, points: 47 },
  ],
  "Primeira Liga": [
    { position: 1, team: "Benfica", team_code: "BEN", played: 18, won: 15, drawn: 2, lost: 1, goal_difference: 29, points: 47 },
    { position: 2, team: "Sporting CP", team_code: "SCP", played: 18, won: 15, drawn: 1, lost: 2, goal_difference: 31, points: 46 },
    { position: 3, team: "Porto", team_code: "POR", played: 18, won: 13, drawn: 3, lost: 2, goal_difference: 19, points: 42 },
    { position: 4, team: "Braga", team_code: "BRA", played: 18, won: 11, drawn: 2, lost: 5, goal_difference: 16, points: 35 },
  ],
  "Coupe du monde": [
    { position: 1, group: "GROUP_A", team: "France", team_code: "FRA", played: 3, won: 2, drawn: 1, lost: 0, goal_difference: 4, points: 7 },
    { position: 2, group: "GROUP_A", team: "Danemark", team_code: "DEN", played: 3, won: 1, drawn: 2, lost: 0, goal_difference: 2, points: 5 },
    { position: 1, group: "GROUP_B", team: "Brésil", team_code: "BRA", played: 3, won: 3, drawn: 0, lost: 0, goal_difference: 6, points: 9 },
    { position: 2, group: "GROUP_B", team: "Suisse", team_code: "SUI", played: 3, won: 1, drawn: 1, lost: 1, goal_difference: 0, points: 4 },
  ],
  Euro: [
    { position: 1, group: "GROUP_A", team: "Espagne", team_code: "ESP", played: 3, won: 3, drawn: 0, lost: 0, goal_difference: 5, points: 9 },
    { position: 2, group: "GROUP_A", team: "Italie", team_code: "ITA", played: 3, won: 1, drawn: 1, lost: 1, goal_difference: 0, points: 4 },
    { position: 1, group: "GROUP_B", team: "Portugal", team_code: "POR", played: 3, won: 3, drawn: 0, lost: 0, goal_difference: 6, points: 9 },
    { position: 2, group: "GROUP_B", team: "Belgique", team_code: "BEL", played: 3, won: 2, drawn: 0, lost: 1, goal_difference: 2, points: 6 },
  ],
};
