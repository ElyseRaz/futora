import type { ApiResult, League, Match, MatchDetail, Standing } from "../types";

async function get<T>(path: string): Promise<ApiResult<T>> {
  const baseUrl = import.meta.env.VITE_API_BASE_URL ?? "";
  const response = await fetch(`${baseUrl}${path}`);
  if (!response.ok) {
    throw new Error(`L'API a répondu ${response.status} sur ${path}`);
  }
  return {
    data: await response.json() as T,
    stale: response.headers.get("X-Data-Stale") === "true",
  };
}

export const footballApi = {
  matches: () => get<Match[]>("/api/v1/matches"),
  matchDetails: (id: string) => get<MatchDetail>(`/api/v1/matches/${encodeURIComponent(id)}`),
  live: () => get<Match[]>("/api/v1/live"),
  results: () => get<Match[]>("/api/v1/results"),
  standings: (league = "FL1") =>
    get<Standing[]>(`/api/v1/standings?league=${encodeURIComponent(league)}`),
  leagues: () => get<League[]>("/api/v1/leagues"),
};
