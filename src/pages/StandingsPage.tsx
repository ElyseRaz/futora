import { useEffect, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { Shield } from "lucide-react";
import { DataNotice } from "../components/DataNotice";
import { PageHeading } from "../components/PageHeading";
import { TeamMark } from "../components/TeamMark";
import { Card, CardContent, CardHeader, CardTitle } from "../components/ui/card";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "../components/ui/select";
import { demoMatches, demoStandings, demoStandingsByLeague } from "../data/demo";
import { defaultLeagues } from "../data/leagues";
import { footballApi } from "../lib/api";
import { orderLeagueFilters } from "../lib/leagueFilters";
import type { League, Match, Standing } from "../types";

type StandingZone =
  | "champions-league"
  | "relegation"
  | "ucl-direct"
  | "ucl-playoff"
  | "ucl-eliminated"
  | "top-three"
  | "bottom-three"
  | "overlapping-zones";

const bigFiveLeagueIds = new Set(["PL", "PD", "BL1", "SA", "FL1"]);
const teamCountByLeagueId: Record<string, number> = {
  PL: 20,
  PD: 20,
  BL1: 18,
  SA: 20,
  FL1: 18,
};
const relegationPlacesByLeagueId: Record<string, number> = {
  PL: 3,
  PD: 3,
  BL1: 2,
  SA: 3,
  FL1: 2,
};
const zonePresentation: Record<StandingZone, { label: string; row: string; position: string; swatch: string }> = {
  "champions-league": {
    label: "Ligue des champions",
    row: "bg-sky-50/80",
    position: "text-sky-900",
    swatch: "bg-sky-200",
  },
  relegation: {
    label: "Relégation",
    row: "bg-rose-50/80",
    position: "text-rose-900",
    swatch: "bg-rose-200",
  },
  "ucl-direct": {
    label: "Accès direct",
    row: "bg-emerald-50/80",
    position: "text-emerald-900",
    swatch: "bg-emerald-200",
  },
  "ucl-playoff": {
    label: "Barrages",
    row: "bg-amber-50/80",
    position: "text-amber-950",
    swatch: "bg-amber-200",
  },
  "ucl-eliminated": {
    label: "Éliminé",
    row: "bg-slate-100/80",
    position: "text-slate-800",
    swatch: "bg-slate-300",
  },
  "top-three": {
    label: "Top 3",
    row: "bg-emerald-50/80",
    position: "text-emerald-900",
    swatch: "bg-emerald-200",
  },
  "bottom-three": {
    label: "Bas de tableau",
    row: "bg-rose-50/80",
    position: "text-rose-900",
    swatch: "bg-rose-200",
  },
  "overlapping-zones": {
    label: "Top 3 et 3 derniers",
    row: "bg-amber-50/80",
    position: "text-amber-950",
    swatch: "bg-amber-200",
  },
};

function orderStandingsLeagues(leagues: League[], matches: Match[]): League[] {
  const leaguesByName = new Map(leagues.map((league) => [league.name, league]));
  return orderLeagueFilters([...leaguesByName.keys()], matches)
    .map((name) => leaguesByName.get(name))
    .filter((league): league is League => league !== undefined);
}

function StandingsPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const [leagues, setLeagues] = useState<League[]>(() => orderStandingsLeagues(defaultLeagues, demoMatches));
  const requestedLeague = searchParams.get("league") ?? "Ligue 1";
  const league = leagues.find((item) => item.name === requestedLeague || item.id === requestedLeague)
    ?? leagues.find((item) => item.id === "FL1")
    ?? leagues[0]
    ?? defaultLeagues[0];
  const [standings, setStandings] = useState<Standing[]>([]);
  const [leaguesLoaded, setLeaguesLoaded] = useState(false);
  const [apiError, setApiError] = useState("");
  const [leagueOrderError, setLeagueOrderError] = useState("");
  const [isStale, setIsStale] = useState(false);
  const [leagueOrderStale, setLeagueOrderStale] = useState(false);
  const [loading, setLoading] = useState(true);
  const groupCounts = standings.reduce((counts, team) => {
    const key = team.group ?? "";
    counts.set(key, (counts.get(key) ?? 0) + 1);
    return counts;
  }, new Map<string, number>());
  const highestPosition = Math.max(0, ...standings.map((team) => team.position));

  function getStandingZone(team: Standing): StandingZone | null {
    if (apiError) {
      return null;
    }

    if (league.id === "CL") {
      if (team.position <= 8) return "ucl-direct";
      if (team.position <= 24) return "ucl-playoff";
      return "ucl-eliminated";
    }

    if (bigFiveLeagueIds.has(league.id)) {
      if (team.position <= 4) return "champions-league";

      const totalTeams = teamCountByLeagueId[league.id] ?? highestPosition;
      const relegationPlaces = relegationPlacesByLeagueId[league.id] ?? 3;
      const tableIsComplete = highestPosition >= totalTeams;
      if (tableIsComplete && team.position > totalTeams - relegationPlaces) {
        return "relegation";
      }
      return null;
    }

    const teamsInGroup = groupCounts.get(team.group ?? "") ?? standings.length;
    const inTopThree = team.position <= 3;
    const inBottomThree = team.position > teamsInGroup - 3;
    if (inTopThree && inBottomThree) return "overlapping-zones";
    if (inTopThree) return "top-three";
    if (inBottomThree) return "bottom-three";
    return null;
  }

  const hasOverlappingZones = [...groupCounts.values()].some((teamCount) => teamCount < 6);
  const legend = league.id === "CL"
    ? [
        { zone: "ucl-direct" as const, text: "Places 1 à 8 · Accès direct" },
        { zone: "ucl-playoff" as const, text: "Places 9 à 24 · Barrages" },
        { zone: "ucl-eliminated" as const, text: "Places 25 à 36 · Éliminés" },
      ]
    : bigFiveLeagueIds.has(league.id)
      ? [
          { zone: "champions-league" as const, text: "Places 1 à 4 · Ligue des champions" },
          {
            zone: "relegation" as const,
            text: `${relegationPlacesByLeagueId[league.id] ?? 3} dernières places · Relégation`,
          },
        ]
      : [
          { zone: "top-three" as const, text: "3 premiers" },
          { zone: "bottom-three" as const, text: "3 derniers" },
          ...(hasOverlappingZones
            ? [{ zone: "overlapping-zones" as const, text: "Chevauchement des zones" }]
            : []),
        ];

  useEffect(() => {
    let cancelled = false;

    async function loadLeagues() {
      const [leagueResult, matchResult] = await Promise.allSettled([
        footballApi.leagues(),
        footballApi.matches(),
      ]);
      if (cancelled) {
        return;
      }

      const errors: string[] = [];
      const availableLeagues = leagueResult.status === "fulfilled"
        ? leagueResult.value.data.filter((item) => item.has_standings !== false)
        : [];
      if (leagueResult.status === "rejected") {
        errors.push(leagueResult.reason instanceof Error ? leagueResult.reason.message : "Erreur de connexion.");
      }
      if (matchResult.status === "rejected") {
        errors.push(matchResult.reason instanceof Error ? matchResult.reason.message : "Erreur de connexion.");
      }

      const matches = matchResult.status === "fulfilled" ? matchResult.value.data : [];
      setLeagues(orderStandingsLeagues(
        availableLeagues.length ? availableLeagues : defaultLeagues,
        matches,
      ));
      setLeagueOrderError(errors.join(" "));
      setLeagueOrderStale(
        (leagueResult.status === "fulfilled" && leagueResult.value.stale) ||
        (matchResult.status === "fulfilled" && matchResult.value.stale),
      );
      setLeaguesLoaded(true);
    }

    void loadLeagues();
    return () => {
      cancelled = true;
    };
  }, []);

  useEffect(() => {
    let cancelled = false;

    async function loadStandings() {
      if (!leaguesLoaded) {
        return;
      }
      if (!leagues.length) {
        setStandings([]);
        setLoading(false);
        return;
      }
      try {
        setLoading(true);
        setStandings([]);
        const result = await footballApi.standings(league.id);
        if (!cancelled) {
          setStandings(result.data);
          setIsStale(result.stale);
          setApiError("");
          setLoading(false);
        }
      } catch (error) {
        if (!cancelled) {
          setStandings(demoStandingsByLeague[league.name] ?? demoStandings);
          setIsStale(false);
          setApiError(error instanceof Error ? error.message : "Erreur de connexion.");
          setLoading(false);
        }
      }
    }

    void loadStandings();
    return () => {
      cancelled = true;
    };
  }, [league, leagues, leaguesLoaded]);

  function changeLeague(value: string) {
    setSearchParams({ league: value });
  }

  return (
    <>
      <DataNotice error={[leagueOrderError, apiError].filter(Boolean).join(" ")} stale={isStale || leagueOrderStale} />
      <PageHeading
        eyebrow="La course au titre"
        title="Classements"
        description="Comparez les équipes et suivez les classements et phases de groupes."
      />

      {leaguesLoaded && !leagues.length ? (
        <div role="status" className="rounded-xl border border-dashed border-line bg-white px-6 py-10 text-center text-sm text-muted">
          Aucune compétition ne propose de match à venir.
        </div>
      ) : <Card className="overflow-hidden">
        <CardHeader className="flex-col items-start justify-between gap-4 space-y-0 pb-4 sm:flex-row sm:items-center">
          <div className="min-w-0">
            <p className="mb-1 text-xs font-bold uppercase tracking-[0.14em] text-leaf">Saison en cours</p>
            <CardTitle className="display-font text-xl tracking-[-0.6px]">Classement — {league.name}</CardTitle>
          </div>
          <Select value={league.id} onValueChange={changeLeague}>
            <SelectTrigger aria-label="Choisir une compétition pour le classement" className="shrink-0 sm:w-[220px]">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              {leagues.map((item) => (
                <SelectItem key={item.id} value={item.id}>{item.name}</SelectItem>
              ))}
            </SelectContent>
          </Select>
        </CardHeader>
        <div
          role="group"
          aria-label="Légende des zones du classement"
          className="flex flex-wrap items-center gap-x-5 gap-y-2 border-t border-line px-5 py-3 text-[11px] font-semibold text-muted"
        >
          {legend.map(({ zone, text }) => (
            <span key={zone} className="inline-flex items-center gap-2">
              <span
                aria-hidden="true"
                className={`h-3 w-3 rounded-sm ${zonePresentation[zone].swatch}`}
              />
              {text}
            </span>
          ))}
        </div>
        <CardContent className="p-0">
          {loading ? (
            <div role="status" className="px-6 py-12 text-center text-sm text-muted">
              Chargement du classement…
            </div>
          ) : standings.length ? (
            <div role="region" aria-label={`Classement de ${league.name}`} tabIndex={0} className="overflow-x-auto">
              <table aria-label={`Classement de ${league.name}`} className="w-full min-w-[600px] border-collapse text-left text-sm">
                <thead>
                  <tr className="border-y border-line bg-paper text-[10px] font-bold uppercase tracking-[0.1em] text-muted">
                    <th scope="col" className="w-12 py-3 pl-5">#</th>
                    <th scope="col" className="py-3">Club</th>
                    <th scope="col" aria-label="Joués" className="py-3 text-center">J</th>
                    <th scope="col" aria-label="Gagnés" className="py-3 text-center">G</th>
                    <th scope="col" aria-label="Nuls" className="py-3 text-center">N</th>
                    <th scope="col" aria-label="Perdus" className="py-3 text-center">P</th>
                    <th scope="col" aria-label="Différence de buts" className="py-3 text-center">+/-</th>
                    <th scope="col" className="py-3 pr-5 text-right">Pts</th>
                  </tr>
                </thead>
                <tbody>
                  {standings.map((team) => {
                    const zone = getStandingZone(team);
                    const presentation = zone ? zonePresentation[zone] : null;
                    return (
                      <tr
                        key={`${team.team_code}-${team.position}`}
                        className={`border-b border-black/[0.045] last:border-0 ${presentation?.row ?? "hover:bg-[#fbfcfa]"}`}
                      >
                        <td className="py-3.5 pl-5">
                          <span className={`font-bold tabular-nums ${presentation?.position ?? (team.position <= 2 ? "text-leaf" : "text-muted")}`}>
                            {team.position.toString().padStart(2, "0")}
                          </span>
                        </td>
                        <td className="py-3.5">
                          <div className="flex items-center gap-2.5">
                            <TeamMark code={team.team_code} badgeUrl={team.badge_url} />
                            <div className="min-w-0">
                              <span className="font-bold">{team.team}</span>
                              {presentation && (
                                <span className="sr-only">
                                  Zone du classement : {presentation.label}.
                                </span>
                              )}
                            </div>
                          </div>
                        </td>
                        <td className="py-3.5 text-center text-muted">{team.played}</td>
                        <td className="py-3.5 text-center text-muted">{team.won}</td>
                        <td className="py-3.5 text-center text-muted">{team.drawn}</td>
                        <td className="py-3.5 text-center text-muted">{team.lost}</td>
                        <td className="py-3.5 text-center text-muted">{team.goal_difference > 0 ? `+${team.goal_difference}` : team.goal_difference}</td>
                        <td className="py-3.5 pr-5 text-right font-extrabold tabular-nums">{team.points}</td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          ) : (
            <div role="status" className="px-6 py-12 text-center text-sm text-muted">
              Aucun classement n'est disponible pour cette compétition.
            </div>
          )}
          <div className="flex items-center gap-2 border-t border-black/[0.05] px-5 py-3 text-[11px] text-muted">
            <Shield size={13} className="text-leaf" />
            Classement fourni par football-data.org
          </div>
        </CardContent>
      </Card>}
    </>
  );
}

export { StandingsPage };
