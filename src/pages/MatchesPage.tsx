import { useEffect, useMemo, useState } from "react";
import { Link, useSearchParams } from "react-router-dom";
import { ChevronRight, Clock3, MapPin, Search } from "lucide-react";
import { Badge } from "../components/ui/badge";
import { Card, CardContent } from "../components/ui/card";
import { DataNotice } from "../components/DataNotice";
import { PageHeading } from "../components/PageHeading";
import { TeamMark } from "../components/TeamMark";
import { demoMatches } from "../data/demo";
import { defaultLeagues } from "../data/leagues";
import { footballApi } from "../lib/api";
import { orderLeagueFilters } from "../lib/leagueFilters";
import type { Match } from "../types";

const dateFormatter = new Intl.DateTimeFormat("fr-FR", { weekday: "long", day: "numeric", month: "long" });
const timeFormatter = new Intl.DateTimeFormat("fr-FR", { hour: "2-digit", minute: "2-digit" });

function MatchesPage() {
  const [searchParams] = useSearchParams();
  const [matches, setMatches] = useState<Match[]>([]);
  const [leagues, setLeagues] = useState(() =>
    orderLeagueFilters(defaultLeagues.map((league) => league.name), demoMatches),
  );
  const [selectedLeague, setSelectedLeague] = useState(searchParams.get("league") ?? "");
  const [search, setSearch] = useState("");
  const [apiError, setApiError] = useState("");
  const [isStale, setIsStale] = useState(false);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;

    async function loadMatches() {
      try {
        if (!cancelled) {
          setLoading(true);
        }
        const [matchResult, leagueResult] = await Promise.all([footballApi.matches(), footballApi.leagues()]);
        if (!cancelled) {
          setMatches(matchResult.data);
          const leagueNames = leagueResult.data.length
            ? leagueResult.data.map((league) => league.name)
            : defaultLeagues.map((league) => league.name);
          setLeagues(orderLeagueFilters(leagueNames, matchResult.data));
          setIsStale(matchResult.stale || leagueResult.stale);
          setApiError("");
          setLoading(false);
        }
      } catch (error) {
        if (!cancelled) {
          setMatches(demoMatches);
          setLeagues(orderLeagueFilters(defaultLeagues.map((league) => league.name), demoMatches));
          setApiError(error instanceof Error ? error.message : "Erreur de connexion.");
          setLoading(false);
        }
      }
    }

    void loadMatches();
    return () => {
      cancelled = true;
    };
  }, []);

  const visibleMatches = useMemo(() => {
    const query = search.trim().toLocaleLowerCase("fr");
    return matches.filter((match) => {
      const leagueMatches = !selectedLeague || match.league === selectedLeague;
      const searchMatches = `${match.home_team} ${match.away_team} ${match.league}`.toLocaleLowerCase("fr").includes(query);
      return leagueMatches && searchMatches;
    });
  }, [matches, search, selectedLeague]);

  return (
    <>
      <DataNotice error={apiError} stale={isStale} />
      <PageHeading
        eyebrow="Le calendrier"
        title="Prochains matchs"
        description="Retrouvez les prochaines affiches des compétitions accessibles, avec leur date, leur heure et leur stade."
      />

      <div className="mb-5 grid gap-3 md:grid-cols-[minmax(0,1fr)_240px] md:items-start">
        <div
          role="group"
          aria-label="Filtrer les rencontres par compétition"
          tabIndex={0}
          className="flex min-w-0 gap-2 overflow-x-auto pb-1"
        >
          {leagues.map((league) => (
            <button
              key={league}
              aria-pressed={selectedLeague === league}
              onClick={() => setSelectedLeague(selectedLeague === league ? "" : league)}
              className={`min-h-10 whitespace-nowrap rounded-full px-4 py-2 text-xs font-bold transition-colors ${
                selectedLeague === league ? "bg-ink text-white" : "border border-control bg-white text-muted hover:border-ink hover:text-ink"
              }`}
            >
              {league}
            </button>
          ))}
        </div>
        <label className="relative flex w-full items-center">
          <Search size={16} className="absolute left-3 text-muted" />
          <input
            value={search}
            onChange={(event) => setSearch(event.target.value)}
            placeholder="Chercher une équipe..."
            aria-label="Chercher une équipe ou une ligue"
            className="h-10 w-full rounded-lg border border-control bg-white pl-9 pr-3 text-sm outline-none transition focus:border-leaf focus:ring-2 focus:ring-leaf/10"
          />
        </label>
      </div>

      <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
        {loading ? (
          <div role="status" className="col-span-full rounded-xl border border-dashed border-line bg-white px-6 py-10 text-center text-sm text-muted">
            Chargement des prochains matchs…
          </div>
        ) : visibleMatches.length ? visibleMatches.map((match) => {
          const kickoffAt = new Date(match.kickoff_at);
          return (
            <Card key={match.id} className="group overflow-hidden transition-colors duration-150 hover:border-leaf/35">
              <CardContent className="p-6 sm:p-8">
                <div className="mb-5 flex items-center justify-between gap-2">
                  <Badge variant="secondary" className="truncate">{match.league}</Badge>
                  <div className="flex items-center gap-1.5 text-xs font-bold tabular-nums text-muted">
                    <Clock3 size={14} className="text-leaf" />
                    {timeFormatter.format(kickoffAt)}
                  </div>
                </div>
                <div className="flex items-center justify-between gap-2">
                  <div className="flex min-w-0 items-center gap-2.5">
                    <TeamMark code={match.home_code} badgeUrl={match.home_badge_url} />
                    <div className="min-w-0">
                      <span className="block truncate text-sm font-bold">{match.home_team}</span>
                      {match.home_formation && <span className="text-[10px] font-semibold text-muted">{match.home_formation}</span>}
                    </div>
                  </div>
                  <span className="px-1 text-[10px] font-bold uppercase tracking-wider text-muted">vs</span>
                  <div className="flex min-w-0 items-center justify-end gap-2.5">
                    <div className="min-w-0 text-right">
                      <span className="block truncate text-sm font-bold">{match.away_team}</span>
                      {match.away_formation && <span className="text-[10px] font-semibold text-muted">{match.away_formation}</span>}
                    </div>
                    <TeamMark code={match.away_code} badgeUrl={match.away_badge_url} />
                  </div>
                </div>
                <div className="mt-5 flex items-center justify-between border-t border-black/[0.05] pt-3 text-[11px] font-medium text-muted">
                  <span className="capitalize">{dateFormatter.format(kickoffAt)}</span>
                  <span className="flex min-w-0 items-center gap-1 truncate">
                    <MapPin size={12} /> {match.venue || "Stade à confirmer"}
                  </span>
                </div>
                {!apiError && match.details_available !== false && (
                  <Link
                    to={`/match/${encodeURIComponent(match.id)}`}
                    state={{ from: "/matches" }}
                    className="mt-4 flex items-center justify-end gap-1 text-xs font-bold text-leaf hover:underline"
                  >
                    Voir les détails <ChevronRight size={14} />
                  </Link>
                )}
              </CardContent>
            </Card>
          );
        }) : (
          <div role="status" className="col-span-full rounded-xl border border-dashed border-line bg-white px-6 py-10 text-center text-sm text-muted">
            Aucun match ne correspond à votre recherche.
          </div>
        )}
      </div>
    </>
  );
}

export { MatchesPage };
