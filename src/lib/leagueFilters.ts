import type { Match } from "../types";

const topLeagues = ["Premier League", "La Liga", "Bundesliga", "Serie A", "Ligue 1"];
const championsLeague = "Ligue des champions";

export function orderLeagueFilters(leagues: string[], matches: Match[]): string[] {
  const uniqueLeagues = [...new Set(leagues)];
  const originalOrder = new Map(uniqueLeagues.map((league, index) => [league, index]));
  const leaguesWithMatches = new Set(matches.map((match) => match.league));

  function category(league: string): number {
    if (topLeagues.includes(league)) return 0;
    if (league === championsLeague) return 1;
    return 2;
  }

  return uniqueLeagues.filter((league) => leaguesWithMatches.has(league)).sort((left, right) => {
    const categoryDifference = category(left) - category(right);
    if (categoryDifference !== 0) return categoryDifference;
    if (category(left) === 0) return topLeagues.indexOf(left) - topLeagues.indexOf(right);
    return (originalOrder.get(left) ?? 0) - (originalOrder.get(right) ?? 0);
  });
}
