export type Match = {
  id: string;
  league: string;
  home_team: string;
  away_team: string;
  home_code: string;
  away_code: string;
  home_formation?: string;
  away_formation?: string;
  kickoff_at: string;
  venue: string;
  status?: string;
  minute?: number | null;
  home_score?: number | null;
  away_score?: number | null;
  goals?: MatchGoal[];
  home_badge_url?: string;
  away_badge_url?: string;
  details_available?: boolean;
};

export type ScorePair = {
  home?: number | null;
  away?: number | null;
};

export type MatchScore = {
  winner?: string;
  duration?: string;
  full_time: ScorePair;
  half_time?: ScorePair;
  regular_time?: ScorePair;
  extra_time?: ScorePair;
  penalties?: ScorePair;
};

export type MatchPlayer = {
  name: string;
  position?: string | null;
  shirt_number?: number | null;
};

export type MatchStatistics = {
  corner_kicks?: number;
  free_kicks?: number;
  goal_kicks?: number;
  offsides?: number;
  fouls?: number;
  ball_possession?: number;
  saves?: number;
  throw_ins?: number;
  shots?: number;
  shots_on_goal?: number;
  shots_off_goal?: number;
  yellow_cards?: number;
  yellow_red_cards?: number;
  red_cards?: number;
};

export type MatchTeamDetails = {
  formation?: string;
  coach?: { name: string; nationality?: string };
  lineup: MatchPlayer[];
  bench: MatchPlayer[];
  statistics?: MatchStatistics;
};

export type MatchGoal = {
  minute?: number;
  injury_time?: number;
  type?: string;
  team: string;
  scorer?: { name: string };
  assist?: { name: string };
  score: ScorePair;
};

export type MatchPenalty = {
  player?: { name: string };
  team?: string;
  scored?: boolean;
};

export type MatchBooking = {
  minute?: number;
  team: string;
  player: string;
  card: string;
};

export type MatchSubstitution = {
  minute?: number;
  team: string;
  player_out: string;
  player_in: string;
};

export type MatchReferee = {
  name: string;
  role?: string;
  nationality?: string;
};

export type MatchDetail = {
  match: Match;
  stage?: string;
  group?: string;
  matchday?: number;
  attendance?: number;
  score: MatchScore;
  home_team: MatchTeamDetails;
  away_team: MatchTeamDetails;
  goals: MatchGoal[];
  penalties: MatchPenalty[];
  bookings: MatchBooking[];
  substitutions: MatchSubstitution[];
  referees: MatchReferee[];
};

export type Standing = {
  position: number;
  group?: string;
  team: string;
  team_code: string;
  played: number;
  won: number;
  drawn: number;
  lost: number;
  goal_difference: number;
  points: number;
  badge_url?: string;
};

export type League = {
  id: string;
  name: string;
  country: string;
  badge_url: string;
  source?: string;
  has_standings?: boolean;
};

export type ApiResult<T> = {
  data: T;
  stale: boolean;
};
