import { useEffect, useMemo, useState } from "react";
import { Link, useLocation, useParams } from "react-router-dom";
import { ArrowLeft, CalendarDays, Clock3, MapPin, Shield, Users } from "lucide-react";
import { Card, CardContent } from "../components/ui/card";
import { TeamMark } from "../components/TeamMark";
import { footballApi } from "../lib/api";
import type { MatchDetail, MatchStatistics, ScorePair } from "../types";

const dateFormatter = new Intl.DateTimeFormat("fr-FR", {
  weekday: "long",
  day: "numeric",
  month: "long",
  year: "numeric",
});
const timeFormatter = new Intl.DateTimeFormat("fr-FR", { hour: "2-digit", minute: "2-digit" });

const statDefinitions: { key: keyof MatchStatistics; label: string; suffix?: string }[] = [
  { key: "ball_possession", label: "Possession", suffix: "%" },
  { key: "shots", label: "Tirs" },
  { key: "shots_on_goal", label: "Tirs cadrés" },
  { key: "shots_off_goal", label: "Tirs non cadrés" },
  { key: "corner_kicks", label: "Corners" },
  { key: "fouls", label: "Fautes" },
  { key: "offsides", label: "Hors-jeu" },
  { key: "saves", label: "Arrêts" },
  { key: "free_kicks", label: "Coups francs" },
  { key: "goal_kicks", label: "Dégagements" },
  { key: "throw_ins", label: "Touches" },
  { key: "yellow_cards", label: "Cartons jaunes" },
  { key: "yellow_red_cards", label: "Seconds jaunes" },
  { key: "red_cards", label: "Cartons rouges" },
];

type TimelineEvent = {
  id: string;
  minute?: number | null;
  injuryTime?: number | null;
  team: string;
  label: string;
  detail: string;
  kind: "goal" | "booking" | "substitution";
};

function enumLabel(value?: string) {
  return value ? value.replace(/_/g, " ").toLocaleLowerCase("fr") : "";
}

function matchStatusLabel(status?: string, minute?: number | null) {
  switch (status) {
    case "FINISHED":
    case "AWARDED":
      return "Terminé";
    case "IN_PLAY":
    case "LIVE":
      return minute == null ? "En direct" : `En direct · ${minute}′`;
    case "PAUSED":
      return "Pause";
    case "SUSPENDED":
      return "Suspendu";
    case "POSTPONED":
      return "Reporté";
    case "CANCELLED":
      return "Annulé";
    default:
      return "À venir";
  }
}

function durationLabel(value?: string) {
  switch (value) {
    case "REGULAR":
      return "Temps réglementaire";
    case "EXTRA_TIME":
      return "Prolongations";
    case "PENALTY_SHOOTOUT":
      return "Tirs au but";
    default:
      return enumLabel(value);
  }
}

function formatScore(score: ScorePair) {
  return `${score.home ?? "–"}–${score.away ?? "–"}`;
}

function formatMinute(minute?: number | null, injuryTime?: number | null) {
  if (minute == null) {
    return "—′";
  }
  return `${minute}${injuryTime ? `+${injuryTime}` : ""}′`;
}

function goalTypeLabel(type?: string) {
  switch (type) {
    case "PENALTY":
      return "Penalty";
    case "OWN_GOAL":
      return "But contre son camp";
    default:
      return "But";
  }
}

function MatchDetailsPage() {
  const { id } = useParams();
  const location = useLocation();
  const [details, setDetails] = useState<MatchDetail | null>(null);
  const [error, setError] = useState("");
  const [stale, setStale] = useState(false);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;

    async function loadDetails() {
      if (!id) {
        setError("Identifiant de match invalide.");
        setLoading(false);
        return;
      }
      try {
        const response = await footballApi.matchDetails(id);
        if (!cancelled) {
          setDetails(response.data);
          setStale(response.stale);
          setError("");
        }
      } catch (loadError) {
        if (!cancelled) {
          setError(loadError instanceof Error ? loadError.message : "Erreur de connexion.");
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    }

    void loadDetails();
    return () => {
      cancelled = true;
    };
  }, [id]);

  const timeline = useMemo(() => {
    if (!details) {
      return [];
    }
    const events: TimelineEvent[] = [
      ...details.goals.map((goal, index) => ({
        id: `goal-${index}`,
        minute: goal.minute,
        injuryTime: goal.injury_time,
        team: goal.team,
        label: goalTypeLabel(goal.type),
        detail: [goal.scorer?.name, goal.assist?.name ? `Passe : ${goal.assist.name}` : ""].filter(Boolean).join(" · "),
        kind: "goal" as const,
      })),
      ...details.bookings.map((booking, index) => ({
        id: `booking-${index}`,
        minute: booking.minute,
        team: booking.team,
        label: booking.card === "RED" ? "Carton rouge" : booking.card === "YELLOW_RED" ? "Deuxième jaune" : "Carton jaune",
        detail: booking.player,
        kind: "booking" as const,
      })),
      ...details.substitutions.map((substitution, index) => ({
        id: `substitution-${index}`,
        minute: substitution.minute,
        team: substitution.team,
        label: "Remplacement",
        detail: `${substitution.player_out} → ${substitution.player_in}`,
        kind: "substitution" as const,
      })),
    ];
    return events.sort((left, right) => (left.minute ?? 0) - (right.minute ?? 0));
  }, [details]);
  const returnTo = location.state &&
    typeof location.state === "object" &&
    "from" in location.state &&
    typeof location.state.from === "string" &&
    ["/", "/results", "/matches", "/live"].includes(location.state.from)
    ? location.state.from
    : "/results";
  const returnLabel = returnTo === "/"
    ? "à l’accueil"
    : returnTo === "/matches"
    ? "aux prochaines rencontres"
    : returnTo === "/live"
      ? "aux matchs en direct"
      : "aux résultats";

  if (loading) {
    return <div role="status" className="rounded-xl border border-dashed border-line bg-white px-6 py-10 text-center text-sm text-muted">Chargement des détails du match…</div>;
  }

  if (error || !details) {
    return (
      <div>
        <Link to={returnTo} className="mb-6 inline-flex min-h-10 items-center gap-2 text-sm font-bold text-muted hover:text-ink">
          <ArrowLeft size={16} /> Retour {returnLabel}
        </Link>
        <div role="alert" className="rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-sm text-amber-950">
          {error || "Les détails de ce match ne sont pas disponibles."}
        </div>
      </div>
    );
  }

  const match = details.match;
  const kickoff = new Date(match.kickoff_at);
  const homeFormation = details.home_team.formation || match.home_formation;
  const awayFormation = details.away_team.formation || match.away_formation;
  const hasLineupData = details.home_team.lineup.length + details.away_team.lineup.length +
    details.home_team.bench.length + details.away_team.bench.length > 0;
  const hasFormationData = Boolean(homeFormation || awayFormation);
  const hasCompositions = hasFormationData || hasLineupData;
  const hasStats = statDefinitions.some(({ key }) =>
    details.home_team.statistics?.[key] != null || details.away_team.statistics?.[key] != null,
  );
  const hasEvents = timeline.length > 0 || details.penalties.length > 0;
  const hasHalfTimeScore = details.score.half_time &&
    (details.score.half_time.home != null || details.score.half_time.away != null);
  const winner = details.score.winner === "HOME_TEAM"
    ? match.home_team
    : details.score.winner === "AWAY_TEAM"
      ? match.away_team
      : details.score.winner === "DRAW"
        ? "Match nul"
        : "";

  return (
    <>
      <Link to={returnTo} className="mb-6 inline-flex min-h-10 items-center gap-2 text-sm font-bold text-muted hover:text-ink">
        <ArrowLeft size={16} /> Retour {returnLabel}
      </Link>
      {stale && (
        <div role="status" className="mb-5 rounded-lg border border-sky-300 bg-sky-50 px-4 py-3 text-sm text-sky-950">
          Affichage du dernier relevé disponible ; la synchronisation football-data.org a échoué.
        </div>
      )}

      <Card className="mb-5 overflow-hidden">
        <CardContent className="p-6 sm:p-9">
          <div className="mb-7 flex flex-wrap items-center justify-between gap-3">
            <span className="rounded-full bg-pitch px-3 py-1.5 text-xs font-bold text-ink/70">{match.league}</span>
            <span className="rounded-full bg-ink px-3 py-1.5 text-[10px] font-extrabold uppercase tracking-wider text-white">
              {matchStatusLabel(match.status, match.minute)}
            </span>
          </div>
          <div className="grid grid-cols-[1fr_auto_1fr] items-center gap-3 sm:gap-8">
            <div className="flex min-w-0 flex-col items-center gap-3 text-center">
              <TeamMark code={match.home_code} badgeUrl={match.home_badge_url} />
              <span className="text-sm font-extrabold sm:text-base">{match.home_team}</span>
              {homeFormation && <span className="text-xs font-bold text-muted">{homeFormation}</span>}
            </div>
            <div className="text-center">
              <div className="text-3xl font-black tabular-nums sm:text-5xl">
                {match.home_score != null || match.away_score != null ? formatScore(details.score.full_time) : "vs"}
              </div>
              {hasHalfTimeScore && details.score.half_time && (
                <p className="mt-2 text-xs font-semibold text-muted">Mi-temps : {formatScore(details.score.half_time)}</p>
              )}
            </div>
            <div className="flex min-w-0 flex-col items-center gap-3 text-center">
              <TeamMark code={match.away_code} badgeUrl={match.away_badge_url} />
              <span className="text-sm font-extrabold sm:text-base">{match.away_team}</span>
              {awayFormation && <span className="text-xs font-bold text-muted">{awayFormation}</span>}
            </div>
          </div>
          <div className="mt-7 flex flex-wrap justify-center gap-x-5 gap-y-2 border-t border-black/[0.06] pt-5 text-xs font-medium text-muted">
            <span className="flex items-center gap-1.5 capitalize"><CalendarDays size={14} />{dateFormatter.format(kickoff)}</span>
            <span className="flex items-center gap-1.5"><Clock3 size={14} />{timeFormatter.format(kickoff)}</span>
            {match.venue && <span className="flex items-center gap-1.5"><MapPin size={14} />{match.venue}</span>}
          </div>
        </CardContent>
      </Card>

      <div className="grid gap-5 lg:grid-cols-2">
        <Card>
          <CardContent className="p-6">
            <h2 className="mb-4 text-sm font-extrabold">Informations du match</h2>
            <dl className="grid grid-cols-2 gap-x-4 gap-y-3 text-xs">
              {details.stage && <InfoRow label="Phase" value={enumLabel(details.stage)} />}
              {details.group && <InfoRow label="Groupe" value={enumLabel(details.group)} />}
              {details.matchday != null && <InfoRow label="Journée" value={String(details.matchday)} />}
              {details.attendance != null && <InfoRow label="Affluence" value={details.attendance.toLocaleString("fr-FR")} />}
              {details.score.duration && <InfoRow label="Format" value={durationLabel(details.score.duration)} />}
              {winner && <InfoRow label="Résultat" value={winner} />}
            </dl>
            <div className="mt-5 space-y-2 border-t border-black/[0.05] pt-4">
              <ScorePeriod label="Temps réglementaire" score={details.score.regular_time} />
              <ScorePeriod label="Prolongations" score={details.score.extra_time} />
              <ScorePeriod label="Tirs au but" score={details.score.penalties} />
            </div>
          </CardContent>
        </Card>

        {hasEvents && (
          <Card>
            <CardContent className="p-6">
              <h2 className="mb-4 text-sm font-extrabold">Temps forts</h2>
              <div className="space-y-3">
                {timeline.map((event) => (
                  <div key={event.id} className="flex items-start gap-3 text-xs">
                    <span className="w-10 shrink-0 pt-0.5 font-extrabold tabular-nums text-muted">
                      {formatMinute(event.minute, event.injuryTime)}
                    </span>
                    <span className={`mt-0.5 h-2 w-2 shrink-0 rounded-full ${
                      event.kind === "goal" ? "bg-leaf" : event.kind === "booking" ? "bg-amber-400" : "bg-sky-400"
                    }`} />
                    <div className="min-w-0">
                      <p className="font-bold">{event.label} · {event.team}</p>
                      {event.detail && <p className="mt-0.5 text-muted">{event.detail}</p>}
                    </div>
                  </div>
                ))}
                {details.penalties.map((penalty, index) => (
                  <div key={`penalty-${index}`} className="flex items-start gap-3 text-xs">
                    <span className="w-10 shrink-0 font-extrabold text-muted">TAB</span>
                    <span className={`mt-0.5 h-2 w-2 shrink-0 rounded-full ${penalty.scored ? "bg-leaf" : "bg-red-500"}`} />
                    <p className="font-bold">
                      {penalty.player?.name || "Tireur"} · {penalty.team || "Tirs au but"} · {penalty.scored ? "réussi" : "manqué"}
                    </p>
                  </div>
                ))}
              </div>
            </CardContent>
          </Card>
        )}
      </div>

      {hasStats && (
        <Card className="mt-5">
          <CardContent className="p-6">
            <h2 className="mb-5 flex items-center gap-2 text-sm font-extrabold"><Shield size={16} /> Statistiques</h2>
            <div className="space-y-3">
              {statDefinitions.map(({ key, label, suffix }) => {
                const home = details.home_team.statistics?.[key];
                const away = details.away_team.statistics?.[key];
                if (home == null && away == null) {
                  return null;
                }
                return (
                  <div key={key} className="grid grid-cols-[1fr_2fr_1fr] items-center gap-3 text-xs">
                    <span className="text-right font-bold tabular-nums">{home == null ? "—" : `${home}${suffix ?? ""}`}</span>
                    <span className="text-center text-muted">{label}</span>
                    <span className="font-bold tabular-nums">{away == null ? "—" : `${away}${suffix ?? ""}`}</span>
                  </div>
                );
              })}
            </div>
          </CardContent>
        </Card>
      )}

      {hasCompositions && (
        <section className="mt-5">
          <h2 className="mb-3 flex items-center gap-2 text-sm font-extrabold"><Users size={16} /> Compositions</h2>
          <div className="grid gap-4 lg:grid-cols-2">
            <TeamLineup name={match.home_team} formation={homeFormation} team={details.home_team} />
            <TeamLineup name={match.away_team} formation={awayFormation} team={details.away_team} />
          </div>
        </section>
      )}

      {details.referees.length > 0 && (
        <Card className="mt-5">
          <CardContent className="p-6">
            <h2 className="mb-3 text-sm font-extrabold">Arbitres</h2>
            <div className="flex flex-wrap gap-x-5 gap-y-2">
              {details.referees.map((referee, index) => (
                <div key={`${referee.name}-${index}`} className="text-xs">
                  <span className="font-bold">{referee.name}</span>
                  {referee.role && <span className="ml-1 text-muted">· {enumLabel(referee.role)}</span>}
                  {referee.nationality && <span className="ml-1 text-muted">({referee.nationality})</span>}
                </div>
              ))}
            </div>
          </CardContent>
        </Card>
      )}

    </>
  );
}

function InfoRow({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <dt className="text-muted">{label}</dt>
      <dd className="mt-1 font-bold capitalize">{value}</dd>
    </div>
  );
}

function ScorePeriod({ label, score }: { label: string; score?: ScorePair }) {
  if (!score || (score.home == null && score.away == null)) {
    return null;
  }
  return (
    <div className="flex items-center justify-between text-xs">
      <span className="text-muted">{label}</span>
      <span className="font-bold tabular-nums">{formatScore(score)}</span>
    </div>
  );
}

function TeamLineup({
  name,
  formation,
  team,
}: {
  name: string;
  formation?: string;
  team: MatchDetail["home_team"];
}) {
  return (
    <Card>
      <CardContent className="p-6">
        <div className="mb-4 flex items-start justify-between gap-2">
          <div>
            <h3 className="text-sm font-extrabold">{name}</h3>
            {team.coach && <p className="mt-1 text-xs text-muted">Entraîneur : {team.coach.name}</p>}
          </div>
          {formation && <span className="rounded-full bg-pitch px-3 py-1 text-xs font-extrabold">{formation}</span>}
        </div>
        {team.lineup.length > 0 && (
          <>
            <p className="mb-2 text-[10px] font-extrabold uppercase tracking-wider text-muted">Titulaires</p>
            <PlayerList players={team.lineup} />
          </>
        )}
        {team.bench.length > 0 && (
          <>
            <p className="mb-2 mt-5 text-[10px] font-extrabold uppercase tracking-wider text-muted">Remplaçants</p>
            <PlayerList players={team.bench} />
          </>
        )}
      </CardContent>
    </Card>
  );
}

function PlayerList({ players }: { players: MatchDetail["home_team"]["lineup"] }) {
  return (
    <ul className="grid gap-2 sm:grid-cols-2">
      {players.map((player, index) => (
        <li key={`${player.name}-${index}`} className="flex min-w-0 items-center gap-2 text-xs">
          <span className="w-6 shrink-0 text-right font-bold tabular-nums text-muted">{player.shirt_number ?? "—"}</span>
          <span className="truncate font-semibold">{player.name}</span>
          {player.position && <span className="ml-auto shrink-0 text-[10px] text-muted">{player.position}</span>}
        </li>
      ))}
    </ul>
  );
}

export { MatchDetailsPage };
