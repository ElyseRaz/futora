import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { useSearchParams } from "react-router-dom";
import { ChevronRight, Clock3, Search } from "lucide-react";
import { Badge } from "../components/ui/badge";
import { Card, CardContent } from "../components/ui/card";
import { DataNotice } from "../components/DataNotice";
import { PageHeading } from "../components/PageHeading";
import { TeamMark } from "../components/TeamMark";
import { defaultLeagues } from "../data/leagues";
import { demoMatches, demoResults } from "../data/demo";
import { footballApi } from "../lib/api";
import { goalScorerSummary } from "../lib/format";
import { orderLeagueFilters } from "../lib/leagueFilters";
import type { Match } from "../types";

const dateFormatter = new Intl.DateTimeFormat("fr-FR", {
  weekday: "long",
  day: "numeric",
  month: "long",
  year: "numeric",
});
const timeFormatter = new Intl.DateTimeFormat("fr-FR", { hour: "2-digit", minute: "2-digit" });
const pageSize = 30;

function ResultsPage() {
  const [searchParams] = useSearchParams();
  const [results, setResults] = useState<Match[]>([]);
  const [leagues, setLeagues] = useState(() =>
    orderLeagueFilters(defaultLeagues.map((league) => league.name), demoResults),
  );
  const [selectedLeague, setSelectedLeague] = useState(searchParams.get("league") ?? "");
  const [search, setSearch] = useState("");
  const [visibleCount, setVisibleCount] = useState(pageSize);
  const [apiError, setApiError] = useState("");
  const [isStale, setIsStale] = useState(false);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;

    async function loadResults() {
      try {
        const [resultResponse, leagueResponse, matchResponse] = await Promise.all([
          footballApi.results(),
          footballApi.leagues(),
          footballApi.matches(),
        ]);
        if (!cancelled) {
          const leaguesWithUpcomingMatches = new Set(matchResponse.data.map((match) => match.league));
          setResults(resultResponse.data.filter((result) => leaguesWithUpcomingMatches.has(result.league)));
          const leagueNames = leagueResponse.data.length
            ? leagueResponse.data.map((league) => league.name)
            : defaultLeagues.map((league) => league.name);
          setLeagues(orderLeagueFilters(leagueNames, matchResponse.data));
          setIsStale(resultResponse.stale || leagueResponse.stale || matchResponse.stale);
          setApiError("");
          setLoading(false);
        }
      } catch (error) {
        if (!cancelled) {
          const demoLeaguesWithUpcomingMatches = new Set(demoMatches.map((match) => match.league));
          setResults(demoResults.filter((result) => demoLeaguesWithUpcomingMatches.has(result.league)));
          setLeagues(orderLeagueFilters(defaultLeagues.map((league) => league.name), demoMatches));
          setApiError(error instanceof Error ? error.message : "Erreur de connexion.");
          setLoading(false);
        }
      }
    }

    void loadResults();
    return () => {
      cancelled = true;
    };
  }, []);

  const filteredResults = useMemo(() => {
    const query = search.trim().toLocaleLowerCase("fr");
    return results.filter((result) => {
      const leagueMatches = !selectedLeague || result.league === selectedLeague;
      const searchMatches = `${result.home_team} ${result.away_team} ${result.league}`
        .toLocaleLowerCase("fr")
        .includes(query);
      return leagueMatches && searchMatches;
    });
  }, [results, search, selectedLeague]);

  return (
    <>
      <DataNotice error={apiError} stale={isStale} />
      <PageHeading
        eyebrow="Les scores"
        title="Résultats des matchs"
        description="Retrouvez les scores des rencontres terminées au cours du dernier mois."
      />

      <div className="mb-5 grid gap-3 md:grid-cols-[minmax(0,1fr)_240px] md:items-start">
        <div
          role="group"
          aria-label="Filtrer les résultats par compétition"
          tabIndex={0}
          className="flex min-w-0 gap-2 overflow-x-auto pb-1"
        >
          {leagues.map((league) => (
            <button
              key={league}
              aria-pressed={selectedLeague === league}
              onClick={() => {
                setSelectedLeague(selectedLeague === league ? "" : league);
                setVisibleCount(pageSize);
              }}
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
            onChange={(event) => {
              setSearch(event.target.value);
              setVisibleCount(pageSize);
            }}
            placeholder="Chercher une équipe..."
            aria-label="Chercher une équipe ou une compétition"
            className="h-10 w-full rounded-lg border border-control bg-white pl-9 pr-3 text-sm outline-none transition focus:border-leaf focus:ring-2 focus:ring-leaf/10"
          />
        </label>
      </div>

      <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
        {loading ? (
          <div role="status" className="col-span-full rounded-xl border border-dashed border-line bg-white px-6 py-10 text-center text-sm text-muted">
            Chargement des résultats…
          </div>
        ) : filteredResults.length ? (
          filteredResults.slice(0, visibleCount).map((result) => {
            const kickoffAt = new Date(result.kickoff_at);
            const scorers = goalScorerSummary(result.goals);
            return (
              <Card key={result.id} className="overflow-hidden transition-colors duration-150 hover:border-leaf/35">
                <CardContent className="p-6 sm:p-8">
                  <div className="mb-5 flex items-center justify-between gap-2">
                    <Badge variant="secondary" className="truncate">{result.league}</Badge>
                    <div className="flex items-center gap-1.5 text-xs font-bold tabular-nums text-muted">
                      <Clock3 size={14} className="text-leaf" />
                      {timeFormatter.format(kickoffAt)}
                    </div>
                  </div>
                  <div className="flex items-center justify-between gap-2">
                    <div className="flex min-w-0 flex-1 items-center gap-2.5">
                      <TeamMark code={result.home_code} badgeUrl={result.home_badge_url} />
                      <div className="min-w-0">
                        <span className="block truncate text-sm font-bold">{result.home_team}</span>
                        {result.home_formation && <span className="text-[10px] font-semibold text-muted">{result.home_formation}</span>}
                      </div>
                    </div>
                    <span className="shrink-0 px-1 text-lg font-extrabold tabular-nums">
                      {result.home_score ?? "–"}–{result.away_score ?? "–"}
                    </span>
                    <div className="flex min-w-0 flex-1 items-center justify-end gap-2.5">
                      <div className="min-w-0 text-right">
                        <span className="block truncate text-sm font-bold">{result.away_team}</span>
                        {result.away_formation && <span className="text-[10px] font-semibold text-muted">{result.away_formation}</span>}
                      </div>
                      <TeamMark code={result.away_code} badgeUrl={result.away_badge_url} />
                    </div>
                  </div>
                  {scorers && (
                    <p className="mt-3 text-xs font-medium text-muted">
                      <span className="font-bold text-ink/70">Buteurs :</span> {scorers}
                    </p>
                  )}
                  <div className="mt-5 flex items-center justify-between border-t border-black/[0.05] pt-3 text-[11px] font-medium text-muted">
                    <span className="capitalize">{dateFormatter.format(kickoffAt)}</span>
                    <span className="truncate">{result.venue || "Stade à confirmer"}</span>
                  </div>
                  {!apiError && result.details_available !== false && (
                    <Link
                      to={`/match/${encodeURIComponent(result.id)}`}
                      state={{ from: "/results" }}
                      className="mt-4 flex items-center justify-end gap-1 text-xs font-bold text-leaf hover:underline"
                    >
                      Détails du match <ChevronRight size={14} />
                    </Link>
                  )}
                </CardContent>
              </Card>
            );
          })
        ) : (
          <div role="status" className="col-span-full rounded-xl border border-dashed border-line bg-white px-6 py-10 text-center text-sm text-muted">
            Aucun résultat ne correspond à votre recherche.
          </div>
        )}
      </div>
      {!loading && visibleCount < filteredResults.length && (
        <div className="mt-6 text-center">
          <button
            onClick={() => setVisibleCount((count) => count + pageSize)}
            className="min-h-11 rounded-lg border border-control bg-white px-5 py-3 text-sm font-bold text-ink transition-colors hover:bg-pitch"
          >
            Afficher plus de résultats
          </button>
        </div>
      )}
    </>
  );
}

export { ResultsPage };
