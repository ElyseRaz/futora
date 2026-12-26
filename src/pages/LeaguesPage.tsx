import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { ArrowRight, Trophy } from "lucide-react";
import { Card, CardContent } from "../components/ui/card";
import { DataNotice } from "../components/DataNotice";
import { PageHeading } from "../components/PageHeading";
import { defaultLeagues } from "../data/leagues";
import { footballApi } from "../lib/api";
import type { League } from "../types";

function LeagueMark({ league }: { league: League }) {
  const [imageFailed, setImageFailed] = useState(false);

  useEffect(() => {
    setImageFailed(false);
  }, [league.badge_url]);

  return league.badge_url && !imageFailed ? (
    <img
      src={league.badge_url}
      alt=""
      className="h-full w-full object-contain p-2"
      onError={() => setImageFailed(true)}
    />
  ) : (
    <Trophy aria-hidden="true" size={25} />
  );
}

function LeaguesPage() {
  const [leagues, setLeagues] = useState<League[]>([]);
  const [apiError, setApiError] = useState("");
  const [isStale, setIsStale] = useState(false);
  const [loading, setLoading] = useState(true);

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
        ? leagueResult.value.data
        : defaultLeagues;
      if (leagueResult.status === "rejected") {
        errors.push(leagueResult.reason instanceof Error ? leagueResult.reason.message : "Erreur de connexion.");
      }
      if (matchResult.status === "rejected") {
        errors.push(matchResult.reason instanceof Error ? matchResult.reason.message : "Erreur de connexion.");
      }

      const leaguesWithUpcomingMatches = new Set(
        matchResult.status === "fulfilled"
          ? matchResult.value.data.map((match) => match.league)
          : [],
      );
      setLeagues(availableLeagues.filter((league) => leaguesWithUpcomingMatches.has(league.name)));
      setApiError(errors.join(" "));
      setIsStale(
        (leagueResult.status === "fulfilled" && leagueResult.value.stale) ||
        (matchResult.status === "fulfilled" && matchResult.value.stale),
      );
      setLoading(false);
    }

    void loadLeagues();
    return () => {
      cancelled = true;
    };
  }, []);

  return (
    <>
      <DataNotice error={apiError} stale={isStale} />
      <PageHeading
        eyebrow="Compétitions suivies"
        title="Choisissez une compétition"
        description="Accédez directement aux prochaines rencontres ou au classement des compétitions accessibles."
      />
      {loading ? (
        <div role="status" className="rounded-xl border border-dashed border-line bg-white px-6 py-10 text-center text-sm text-muted">
          Chargement des compétitions…
        </div>
      ) : leagues.length ? (
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {leagues.map((league) => (
            <Card key={league.id} className="overflow-hidden transition-colors duration-150 hover:border-leaf/35">
              <CardContent className="p-6 sm:p-8">
                <div className="mb-7 flex h-14 w-14 items-center justify-center rounded-lg bg-pitch text-leaf">
                  <LeagueMark league={league} />
                </div>
                <p className="text-xs font-bold uppercase tracking-[0.12em] text-muted">{league.country}</p>
                <h2 className="display-font mt-1 text-xl font-extrabold tracking-[-0.5px]">{league.name}</h2>
                {league.source && (
                  <p className="mt-1 text-[11px] font-medium text-muted">Données : {league.source}</p>
                )}
                <div className="mt-6 space-y-2">
                  <Link
                    to={`/matches?league=${encodeURIComponent(league.name)}`}
                    className="flex min-h-11 items-center justify-between rounded-lg bg-ink px-4 py-3 text-xs font-bold text-white transition-colors hover:bg-ink/90"
                  >
                    Prochains matchs <ArrowRight size={15} />
                  </Link>
                  {league.has_standings !== false && (
                    <Link
                      to={`/standings?league=${encodeURIComponent(league.name)}`}
                      className="flex min-h-11 items-center justify-between rounded-lg border border-control px-4 py-3 text-xs font-bold text-ink transition-colors hover:bg-pitch"
                    >
                      Voir le classement <ArrowRight size={15} />
                    </Link>
                  )}
                  <Link
                    to={`/results?league=${encodeURIComponent(league.name)}`}
                    className="flex min-h-11 items-center justify-between rounded-lg border border-control px-4 py-3 text-xs font-bold text-ink transition-colors hover:bg-pitch"
                  >
                    Voir les résultats <ArrowRight size={15} />
                  </Link>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      ) : (
        <div role="status" className="rounded-xl border border-dashed border-line bg-white px-6 py-10 text-center text-sm text-muted">
          {apiError ? "Impossible de vérifier les prochaines rencontres." : "Aucune compétition ne propose de match à venir."}
        </div>
      )}
    </>
  );
}

export { LeaguesPage };
