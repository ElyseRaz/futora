import { useEffect, useState } from "react";
import { Link } from "react-router-dom";
import { Clock3, ChevronRight, Radio } from "lucide-react";
import { Card, CardContent } from "../components/ui/card";
import { PageHeading } from "../components/PageHeading";
import { TeamMark } from "../components/TeamMark";
import { footballApi } from "../lib/api";
import { goalScorerSummary } from "../lib/format";
import type { Match } from "../types";

const timeFormatter = new Intl.DateTimeFormat("fr-FR", { hour: "2-digit", minute: "2-digit" });
const refreshInterval = 30_000;

function LivePage() {
  const [matches, setMatches] = useState<Match[]>([]);
  const [apiError, setApiError] = useState("");
  const [isStale, setIsStale] = useState(false);
  const [loading, setLoading] = useState(true);
  const [lastUpdated, setLastUpdated] = useState<Date | null>(null);

  useEffect(() => {
    let cancelled = false;
    let refreshing = false;

    async function refresh() {
      if (refreshing) {
        return;
      }
      refreshing = true;
      try {
        const response = await footballApi.live();
        if (!cancelled) {
          setMatches(response.data);
          setIsStale(response.stale);
          setApiError("");
          setLastUpdated(new Date());
        }
      } catch (error) {
        if (!cancelled) {
          setApiError(error instanceof Error ? error.message : "Erreur de connexion.");
          setIsStale(true);
        }
      } finally {
        refreshing = false;
        if (!cancelled) {
          setLoading(false);
        }
      }
    }

    void refresh();
    const interval = window.setInterval(() => void refresh(), refreshInterval);
    return () => {
      cancelled = true;
      window.clearInterval(interval);
    };
  }, []);

  return (
    <>
      <PageHeading
        eyebrow="Suivi en direct"
        title="Matchs en direct"
        description="Les scores sont actualisés automatiquement toutes les 30 secondes."
      />

      <div className="mb-5 flex flex-wrap items-center justify-between gap-2 text-xs font-semibold text-muted">
        <div className="flex items-center gap-2">
          <span className={`h-2 w-2 rounded-full ${isStale ? "bg-amber-500" : "animate-pulse bg-red-500"}`} />
          {isStale ? "Données potentiellement obsolètes" : "Actualisation automatique activée"}
        </div>
        {lastUpdated && (
          <span className="flex items-center gap-1.5">
            <Clock3 size={13} />
            Mis à jour à {timeFormatter.format(lastUpdated)}
          </span>
        )}
      </div>

      {apiError && (
        <div role="alert" className="mb-5 rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-sm text-amber-950">
          Impossible d’actualiser les scores en direct. {lastUpdated && "Les dernières données reçues restent affichées. "}{apiError}
        </div>
      )}

      {loading ? (
        <div role="status" className="rounded-xl border border-dashed border-line bg-white px-6 py-10 text-center text-sm text-muted">
          Chargement des matchs en direct…
        </div>
      ) : matches.length ? (
        <div className="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
          {matches.map((match) => {
            const scorers = goalScorerSummary(match.goals);
            return (
              <Card key={match.id} className="overflow-hidden">
                <CardContent className="p-6 sm:p-8">
                  <div className="mb-5 flex items-center justify-between gap-2">
                    <span className="truncate rounded-full bg-pitch px-3 py-1 text-xs font-bold text-ink/70">{match.league}</span>
                    <span className={`flex shrink-0 items-center gap-1.5 text-xs font-extrabold ${match.status === "PAUSED" ? "text-amber-600" : "text-red-600"}`}>
                      {match.status === "PAUSED" ? (
                        "Pause"
                      ) : (
                        <>
                          <Radio size={14} />
                          {match.minute ? `${match.minute}′` : "En direct"}
                        </>
                      )}
                    </span>
                  </div>
                  <div className="flex items-center justify-between gap-2">
                    <div className="flex min-w-0 flex-1 items-center gap-2.5">
                      <TeamMark code={match.home_code} badgeUrl={match.home_badge_url} />
                      <div className="min-w-0">
                        <span className="block truncate text-sm font-bold">{match.home_team}</span>
                        {match.home_formation && <span className="text-[10px] font-semibold text-muted">{match.home_formation}</span>}
                      </div>
                    </div>
                    <span className="shrink-0 px-1 text-lg font-extrabold tabular-nums">
                      {match.home_score ?? "–"}–{match.away_score ?? "–"}
                    </span>
                    <div className="flex min-w-0 flex-1 items-center justify-end gap-2.5">
                      <div className="min-w-0 text-right">
                        <span className="block truncate text-sm font-bold">{match.away_team}</span>
                        {match.away_formation && <span className="text-[10px] font-semibold text-muted">{match.away_formation}</span>}
                      </div>
                      <TeamMark code={match.away_code} badgeUrl={match.away_badge_url} />
                    </div>
                  </div>
                  {scorers && (
                    <p className="mt-3 text-xs font-medium text-muted">
                      <span className="font-bold text-ink/70">Buteurs :</span> {scorers}
                    </p>
                  )}
                  <div className="mt-5 border-t border-black/[0.05] pt-3 text-[11px] font-medium text-muted">
                    Coup d’envoi à {timeFormatter.format(new Date(match.kickoff_at))}
                  </div>
                  {match.details_available !== false && (
                    <Link
                      to={`/match/${encodeURIComponent(match.id)}`}
                      state={{ from: "/live" }}
                      className="mt-4 flex items-center justify-end gap-1 text-xs font-bold text-leaf hover:underline"
                    >
                      Voir les détails <ChevronRight size={14} />
                    </Link>
                  )}
                </CardContent>
              </Card>
            );
          })}
        </div>
      ) : (
        <div role="status" className="rounded-xl border border-dashed border-line bg-white px-6 py-10 text-center">
          <p className="text-sm font-semibold text-muted">
            {apiError ? "Les matchs en direct ne sont pas disponibles pour le moment." : "Aucun match en direct pour le moment."}
          </p>
          <Link to="/matches" className="mt-3 inline-flex text-sm font-bold text-leaf hover:underline">
            Voir les prochaines rencontres
          </Link>
        </div>
      )}
    </>
  );
}

export { LivePage };
