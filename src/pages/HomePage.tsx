import { useEffect, useMemo, useRef, useState, type MouseEvent } from "react";
import {
  motion,
  useMotionValue,
  useReducedMotion,
  useSpring,
  useTransform,
  type Variants,
} from "framer-motion";
import { ArrowRight, CalendarDays, ChevronRight, History, Radio, Trophy } from "lucide-react";
import { Link } from "react-router-dom";
import { TeamMark } from "../components/TeamMark";
import { footballApi } from "../lib/api";
import type { Match } from "../types";

const MotionLink = motion(Link);

const entranceVariants: Variants = {
  hidden: { opacity: 0, y: 12 },
  visible: {
    opacity: 1,
    y: 0,
    transition: { duration: 0.48, ease: "easeOut" },
  },
};

const reducedEntranceVariants: Variants = {
  hidden: { opacity: 1, y: 0 },
  visible: { opacity: 1, y: 0, transition: { duration: 0 } },
};

const staggerVariants: Variants = {
  hidden: {},
  visible: { transition: { delayChildren: 0.04, staggerChildren: 0.08 } },
};

const reducedStaggerVariants: Variants = {
  hidden: {},
  visible: { transition: { staggerChildren: 0 } },
};

const dateFormatter = new Intl.DateTimeFormat("fr-FR", {
  weekday: "long",
  day: "numeric",
  month: "long",
});
const timeFormatter = new Intl.DateTimeFormat("fr-FR", {
  hour: "2-digit",
  minute: "2-digit",
});

const destinations = [
  {
    to: "/live",
    label: "En direct",
    description: "Les scores qui évoluent",
    icon: Radio,
    isLive: true,
  },
  {
    to: "/results",
    label: "Résultats",
    description: "Les dernières rencontres",
    icon: History,
    isLive: false,
  },
  {
    to: "/standings",
    label: "Classements",
    description: "La situation des ligues",
    icon: Trophy,
    isLive: false,
  },
];

interface Node3D {
  x: number;
  y: number;
  z: number;
  vx: number;
  vy: number;
  vz: number;
  size: number;
}

interface ProjectedNode {
  sx: number;
  sy: number;
  rx: number;
  ry: number;
  rz: number;
  scale: number;
  alpha: number;
  size: number;
}

function Network3DBackground({ reduced }: { reduced: boolean }) {
  const canvasRef = useRef<HTMLCanvasElement | null>(null);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const context = canvas.getContext("2d");
    if (!context) return;

    let animationFrameId = 0;
    let width = window.innerWidth;
    let height = window.innerHeight;
    let dpr = Math.min(window.devicePixelRatio || 1, 2);

    const depthRange = 320;
    const maxLinkDistance = 175;
    const maxLinkDistanceSq = maxLinkDistance * maxLinkDistance;

    let nodes: Node3D[] = [];
    const mouseTarget = { x: 0, y: 0 };
    const mouseCurrent = { x: 0, y: 0 };
    let baseAngleY = 0;
    let lastTime = performance.now();

    function createNodes() {
      const count = width < 640 ? 38 : width < 1024 ? 54 : 72;
      const spreadX = Math.max(width * 0.62, 420);
      const spreadY = Math.max(height * 0.62, 360);

      nodes = Array.from({ length: count }, () => ({
        x: (Math.random() - 0.5) * spreadX * 2,
        y: (Math.random() - 0.5) * spreadY * 2,
        z: (Math.random() - 0.5) * depthRange * 2,
        vx: (Math.random() - 0.5) * 0.35,
        vy: (Math.random() - 0.5) * 0.35,
        vz: (Math.random() - 0.5) * 0.35,
        size: 1.5 + Math.random() * 1.6,
      }));
    }

    function handleResize() {
      if (!canvas) return;
      width = window.innerWidth;
      height = window.innerHeight;
      dpr = Math.min(window.devicePixelRatio || 1, 2);
      canvas.width = Math.floor(width * dpr);
      canvas.height = Math.floor(height * dpr);
      canvas.style.width = `${width}px`;
      canvas.style.height = `${height}px`;
      createNodes();
    }

    function handleMouseMove(event: globalThis.MouseEvent) {
      mouseTarget.x = (event.clientX / Math.max(width, 1) - 0.5) * 0.28;
      mouseTarget.y = (event.clientY / Math.max(height, 1) - 0.5) * 0.22;
    }

    handleResize();
    window.addEventListener("resize", handleResize);
    if (!reduced) {
      window.addEventListener("mousemove", handleMouseMove, { passive: true });
    }

    const themeColor = getComputedStyle(canvas).color || "#15803d";

    function render(now: number) {
      if (!context) return;
      const dt = Math.min((now - lastTime) / 16.67, 2);
      lastTime = now;

      context.setTransform(dpr, 0, 0, dpr, 0, 0);
      context.clearRect(0, 0, width, height);

      if (!reduced) {
        baseAngleY += 0.0014 * dt;
        mouseCurrent.x += (mouseTarget.x - mouseCurrent.x) * 0.04 * dt;
        mouseCurrent.y += (mouseTarget.y - mouseCurrent.y) * 0.04 * dt;
      }

      const angleY = baseAngleY + mouseCurrent.x;
      const angleX = (reduced ? 0.1 : Math.sin(now * 0.00028) * 0.14) - mouseCurrent.y;

      const cosY = Math.cos(angleY);
      const sinY = Math.sin(angleY);
      const cosX = Math.cos(angleX);
      const sinX = Math.sin(angleX);

      const boundX = Math.max(width * 0.65, 440);
      const boundY = Math.max(height * 0.65, 380);
      const fov = 560;

      const projected: ProjectedNode[] = [];

      for (let i = 0; i < nodes.length; i++) {
        const node = nodes[i];

        if (!reduced) {
          node.x += node.vx * dt;
          node.y += node.vy * dt;
          node.z += node.vz * dt;

          if (node.x > boundX || node.x < -boundX) node.vx *= -1;
          if (node.y > boundY || node.y < -boundY) node.vy *= -1;
          if (node.z > depthRange || node.z < -depthRange) node.vz *= -1;
        }

        // Rotation 3D autour des axes Y et X
        const rx = node.x * cosY - node.z * sinY;
        const z1 = node.z * cosY + node.x * sinY;
        const ry = node.y * cosX - z1 * sinX;
        const rz = z1 * cosX + node.y * sinX;

        const zCamera = rz + 460;
        if (zCamera <= 40) continue;

        const scale = fov / zCamera;
        const sx = width * 0.5 + rx * scale;
        const sy = height * 0.5 + ry * scale;

        // Ignorer les points très éloignés hors écran
        if (sx < -120 || sx > width + 120 || sy < -120 || sy > height + 120) continue;

        const depthFactor = Math.max(0.12, Math.min(1, (1 - (rz + depthRange) / (depthRange * 2.2)) * 0.95));

        projected.push({
          sx,
          sy,
          rx,
          ry,
          rz,
          scale,
          alpha: depthFactor,
          size: node.size,
        });
      }

      context.strokeStyle = themeColor;
      context.fillStyle = themeColor;

      // Connexions 3D entre points voisins
      for (let i = 0; i < projected.length; i++) {
        const a = projected[i];
        for (let j = i + 1; j < projected.length; j++) {
          const b = projected[j];
          const dx = a.rx - b.rx;
          const dy = a.ry - b.ry;
          const dz = a.rz - b.rz;
          const distSq = dx * dx + dy * dy + dz * dz;

          if (distSq < maxLinkDistanceSq) {
            const distRatio = 1 - Math.sqrt(distSq) / maxLinkDistance;
            const avgDepth = (a.alpha + b.alpha) * 0.5;
            const lineAlpha = distRatio * avgDepth * 0.28;

            if (lineAlpha > 0.012) {
              context.globalAlpha = lineAlpha;
              context.lineWidth = Math.max(0.55, ((a.scale + b.scale) * 0.5) * 0.9);
              context.beginPath();
              context.moveTo(a.sx, a.sy);
              context.lineTo(b.sx, b.sy);
              context.stroke();
            }
          }
        }
      }

      // Dessin des nœuds 3D (triés du plus loin au plus proche)
      projected.sort((a, b) => b.rz - a.rz);

      for (let i = 0; i < projected.length; i++) {
        const p = projected[i];
        const radius = Math.max(1.1, p.size * p.scale);

        // Halo léger sur les points les plus proches (premier plan 3D)
        if (p.scale > 1.02) {
          context.globalAlpha = p.alpha * 0.14;
          context.beginPath();
          context.arc(p.sx, p.sy, radius * 2.6, 0, Math.PI * 2);
          context.fill();
        }

        context.globalAlpha = p.alpha * 0.55;
        context.beginPath();
        context.arc(p.sx, p.sy, radius, 0, Math.PI * 2);
        context.fill();
      }

      context.globalAlpha = 1;

      if (!reduced) {
        animationFrameId = requestAnimationFrame(render);
      }
    }

    if (reduced) {
      render(performance.now());
    } else {
      animationFrameId = requestAnimationFrame(render);
    }

    return () => {
      cancelAnimationFrame(animationFrameId);
      window.removeEventListener("resize", handleResize);
      window.removeEventListener("mousemove", handleMouseMove);
    };
  }, [reduced]);

  return (
    <div
      aria-hidden="true"
      className="pointer-events-none fixed inset-0 z-0 overflow-hidden"
    >
      {/* Halos d'ambiance subtils derrière le réseau 3D */}
      <motion.div
        className="absolute -left-32 -top-24 h-[420px] w-[420px] rounded-full bg-leaf/10 blur-3xl"
        animate={
          reduced
            ? undefined
            : { x: [0, 45, 0], y: [0, 30, 0], scale: [1, 1.12, 1] }
        }
        transition={{ duration: 16, repeat: Infinity, ease: "easeInOut" }}
      />
      <motion.div
        className="absolute -right-24 bottom-0 h-[380px] w-[380px] rounded-full bg-leaf/5 blur-3xl"
        animate={
          reduced
            ? undefined
            : { x: [0, -40, 0], y: [0, -25, 0], scale: [1, 1.14, 1] }
        }
        transition={{ duration: 20, repeat: Infinity, ease: "easeInOut" }}
      />

      {/* Réseau de points 3D animé */}
      <motion.canvas
        ref={canvasRef}
        initial={reduced ? undefined : { opacity: 0 }}
        animate={{ opacity: 1 }}
        transition={{ duration: 0.9, ease: "easeOut" }}
        className="block h-full w-full text-leaf"
      />
    </div>
  );
}

function Orbiting3DSphere({ reduced }: { reduced: boolean }) {
  return (
    <div
      aria-hidden="true"
      className="pointer-events-none absolute inset-0 flex items-center justify-center overflow-hidden opacity-55"
      style={{ perspective: 800 }}
    >
      <motion.div
        className="relative h-52 w-52 sm:h-60 sm:w-60"
        style={{ transformStyle: "preserve-3d" }}
        animate={
          reduced
            ? undefined
            : {
                rotateY: [0, 360],
                rotateX: [18, 30, 18],
              }
        }
        transition={{
          rotateY: { duration: 24, repeat: Infinity, ease: "linear" },
          rotateX: { duration: 10, repeat: Infinity, ease: "easeInOut" },
        }}
      >
        <div
          className="absolute inset-0 rounded-full border border-pitch/25"
          style={{ transform: "rotateY(0deg)" }}
        />
        <div
          className="absolute inset-0 rounded-full border border-white/10"
          style={{ transform: "rotateY(60deg)" }}
        />
        <div
          className="absolute inset-0 rounded-full border border-pitch/20"
          style={{ transform: "rotateY(120deg)" }}
        />
        <div
          className="absolute inset-3 rounded-full border border-dashed border-white/15"
          style={{ transform: "rotateX(75deg)" }}
        />
        <div
          className="absolute inset-8 rounded-full border border-pitch/15"
          style={{ transform: "rotateX(25deg) rotateY(45deg)" }}
        />
      </motion.div>
    </div>
  );
}

function HomePage() {
  const shouldReduceMotion = useReducedMotion() ?? false;
  const itemVariants = shouldReduceMotion ? reducedEntranceVariants : entranceVariants;
  const groupVariants = shouldReduceMotion ? reducedStaggerVariants : staggerVariants;
  const initialAnimation = shouldReduceMotion ? false : "hidden";

  // Valeurs pour la parallaxe 3D interactive de la carte vedette
  const mouseX = useMotionValue(0);
  const mouseY = useMotionValue(0);
  const smoothX = useSpring(mouseX, { stiffness: 180, damping: 22 });
  const smoothY = useSpring(mouseY, { stiffness: 180, damping: 22 });
  const cardRotateX = useTransform(smoothY, [-0.5, 0.5], [5.5, -5.5]);
  const cardRotateY = useTransform(smoothX, [-0.5, 0.5], [-5.5, 5.5]);

  const [matches, setMatches] = useState<Match[]>([]);
  const [apiError, setApiError] = useState("");
  const [isStale, setIsStale] = useState(false);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let cancelled = false;

    async function loadMatches() {
      try {
        const response = await footballApi.matches();
        if (!cancelled) {
          setMatches(response.data);
          setIsStale(response.stale);
          setApiError("");
        }
      } catch (error) {
        if (!cancelled) {
          setApiError(error instanceof Error ? error.message : "Erreur de connexion.");
        }
      } finally {
        if (!cancelled) {
          setLoading(false);
        }
      }
    }

    void loadMatches();
    return () => {
      cancelled = true;
    };
  }, []);

  const upcomingMatches = useMemo(
    () =>
      matches
        .filter((match) => Number.isFinite(new Date(match.kickoff_at).getTime()))
        .sort((left, right) => new Date(left.kickoff_at).getTime() - new Date(right.kickoff_at).getTime()),
    [matches],
  );
  const featuredMatch = upcomingMatches[0];
  const nextMatches = upcomingMatches.slice(1, 4);

  function matchLink(match: Match) {
    return match.details_available === false
      ? `/matches?league=${encodeURIComponent(match.league)}`
      : `/match/${encodeURIComponent(match.id)}`;
  }

  function handleCardMouseMove(event: MouseEvent<HTMLElement>) {
    if (shouldReduceMotion) return;
    const rect = event.currentTarget.getBoundingClientRect();
    mouseX.set((event.clientX - rect.left) / rect.width - 0.5);
    mouseY.set((event.clientY - rect.top) / rect.height - 0.5);
  }

  function handleCardMouseLeave() {
    mouseX.set(0);
    mouseY.set(0);
  }

  return (
    <>
      <Network3DBackground reduced={shouldReduceMotion} />

      <div className="relative z-10 space-y-12 sm:space-y-16">
        {isStale && (
          <p role="status" className="rounded-lg border border-sky-300 bg-sky-50 px-4 py-3 text-sm text-sky-950">
            Calendrier issu du dernier relevé disponible ; il peut ne pas être à jour.
          </p>
        )}
        {apiError && (
          <p role="alert" className="rounded-lg border border-amber-300 bg-amber-50 px-4 py-3 text-sm text-amber-950">
            Le calendrier n’a pas pu être chargé. {apiError}
          </p>
        )}

        <section
          className="grid overflow-hidden rounded-2xl border border-line bg-white/90 backdrop-blur-sm lg:grid-cols-[minmax(0,1fr)_minmax(0,0.95fr)]"
          style={{ perspective: 1200 }}
        >
          <motion.div
            initial={initialAnimation}
            animate="visible"
            variants={groupVariants}
            className="flex flex-col items-start justify-center px-6 py-10 sm:px-10 sm:py-14 lg:px-14"
          >
            <motion.p variants={itemVariants} className="mb-4 flex items-center gap-2 text-xs font-bold uppercase tracking-[0.14em] text-leaf">
              <motion.span
                aria-hidden="true"
                className="inline-block h-1.5 w-1.5 rounded-full bg-leaf"
                animate={shouldReduceMotion ? undefined : { scale: [1, 1.5, 1], opacity: [0.6, 1, 0.6] }}
                transition={{ duration: 2.2, repeat: Infinity, ease: "easeInOut" }}
              />
              <span>
                FUTORA <span className="px-1 text-control">/</span> Le football en un coup d’œil
              </span>
            </motion.p>
            <motion.h1 variants={itemVariants} className="display-font max-w-xl text-3xl font-extrabold leading-tight tracking-[-1.1px] text-ink sm:text-4xl lg:text-[42px]">
              Les rendez-vous du foot, sans détour.
            </motion.h1>
            <motion.p variants={itemVariants} className="mt-4 max-w-lg text-sm leading-6 text-muted sm:text-base">
              Retrouvez les prochains matchs, les scores en direct et les classements des compétitions suivies.
            </motion.p>
            <motion.div variants={itemVariants} className="mt-7 flex flex-wrap items-center gap-4">
              <MotionLink
                to="/matches"
                whileHover={shouldReduceMotion ? undefined : { y: -2 }}
                whileTap={shouldReduceMotion ? undefined : { scale: 0.98 }}
                className="relative inline-flex min-h-11 items-center gap-2 overflow-hidden rounded-lg bg-ink px-5 py-2.5 text-sm font-bold text-white transition-colors hover:bg-leaf focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-leaf focus-visible:ring-offset-2"
              >
                {!shouldReduceMotion && (
                  <motion.span
                    aria-hidden="true"
                    className="pointer-events-none absolute inset-y-0 w-16 -skew-x-12 bg-gradient-to-r from-transparent via-white/15 to-transparent"
                    animate={{ x: ["-140%", "360%"] }}
                    transition={{ duration: 1.4, repeat: Infinity, repeatDelay: 3.5, ease: "easeInOut" }}
                  />
                )}
                <span className="relative z-10">Voir le calendrier</span>
                <motion.span
                  aria-hidden="true"
                  className="relative z-10 inline-flex"
                  animate={shouldReduceMotion ? undefined : { x: [0, 3, 0] }}
                  transition={{ duration: 1.8, repeat: Infinity, ease: "easeInOut" }}
                >
                  <ArrowRight size={16} />
                </motion.span>
              </MotionLink>
              <MotionLink
                to="/leagues"
                whileHover={shouldReduceMotion ? undefined : { x: 2 }}
                className="inline-flex min-h-11 items-center gap-2 text-sm font-bold text-ink transition-colors hover:text-leaf focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-leaf focus-visible:ring-offset-2"
              >
                Compétitions suivies <ChevronRight size={16} />
              </MotionLink>
            </motion.div>
          </motion.div>

          <motion.section
            aria-label="Prochain match à venir"
            initial={initialAnimation}
            animate="visible"
            variants={itemVariants}
            transition={{ delay: shouldReduceMotion ? 0 : 0.12, duration: shouldReduceMotion ? 0 : 0.5, ease: "easeOut" }}
            onMouseMove={handleCardMouseMove}
            onMouseLeave={handleCardMouseLeave}
            style={{
              rotateX: shouldReduceMotion ? 0 : cardRotateX,
              rotateY: shouldReduceMotion ? 0 : cardRotateY,
              transformStyle: "preserve-3d",
            }}
            className="relative flex min-h-[300px] flex-col justify-between overflow-hidden bg-ink px-6 py-7 text-white sm:px-9 sm:py-9"
          >
            {!shouldReduceMotion && (
              <motion.div
                aria-hidden="true"
                className="pointer-events-none absolute -right-16 -top-16 h-64 w-64 rounded-full bg-leaf/25 blur-3xl"
                animate={{
                  scale: [1, 1.2, 1],
                  opacity: [0.35, 0.65, 0.35],
                  x: [0, -20, 0],
                  y: [0, 16, 0],
                }}
                transition={{ duration: 8, repeat: Infinity, ease: "easeInOut" }}
              />
            )}
            <Orbiting3DSphere reduced={shouldReduceMotion} />

            <div className="relative z-10 flex items-center justify-between gap-4 border-b border-white/15 pb-4">
              <h2 className="flex items-center gap-2 text-xs font-bold uppercase tracking-[0.14em] text-white/70">
                <span className="relative flex h-2 w-2 items-center justify-center" aria-hidden="true">
                  {!shouldReduceMotion && (
                    <motion.span
                      className="absolute h-full w-full rounded-full bg-pitch"
                      animate={{ scale: [1, 2.5], opacity: [0.75, 0] }}
                      transition={{ duration: 1.8, repeat: Infinity, ease: "easeOut" }}
                    />
                  )}
                  <span className="relative h-1.5 w-1.5 rounded-full bg-pitch" />
                </span>
                Prochain coup d’envoi
              </h2>
              {featuredMatch && (
                <span className="truncate text-xs font-semibold text-pitch">{featuredMatch.league}</span>
              )}
            </div>

            {loading ? (
              <motion.p
                role="status"
                className="relative z-10 py-10 text-sm text-white/70"
                animate={shouldReduceMotion ? undefined : { opacity: [0.45, 1, 0.45] }}
                transition={{ duration: 1.4, repeat: Infinity, ease: "easeInOut" }}
              >
                Chargement du calendrier…
              </motion.p>
            ) : featuredMatch ? (
              <>
                <div
                  className="relative z-10 min-w-0 py-7"
                  style={{ transform: shouldReduceMotion ? undefined : "translateZ(26px)" }}
                >
                  <time
                    dateTime={featuredMatch.kickoff_at}
                    className="mb-6 block text-sm font-semibold capitalize text-white/70"
                  >
                    {dateFormatter.format(new Date(featuredMatch.kickoff_at))}
                    <span className="px-2 text-white/35">·</span>
                    {timeFormatter.format(new Date(featuredMatch.kickoff_at))}
                  </time>
                  <div className="grid grid-cols-[1fr_auto_1fr] items-center gap-3 sm:gap-5" style={{ perspective: 700 }}>
                    <div className="flex min-w-0 flex-col items-center gap-3 text-center">
                      <motion.div
                        style={{ transformStyle: "preserve-3d" }}
                        animate={
                          shouldReduceMotion
                            ? undefined
                            : { y: [0, -5, 0], rotateY: [-7, 7, -7], rotateX: [3, -3, 3] }
                        }
                        transition={{ duration: 4.5, repeat: Infinity, ease: "easeInOut" }}
                      >
                        <TeamMark code={featuredMatch.home_code} badgeUrl={featuredMatch.home_badge_url} featured />
                      </motion.div>
                      <span className="line-clamp-2 text-sm font-bold leading-5 sm:text-base">{featuredMatch.home_team}</span>
                    </div>

                    <motion.span
                      className="text-xs font-bold uppercase tracking-widest text-white/45"
                      animate={shouldReduceMotion ? undefined : { opacity: [0.4, 0.85, 0.4], scale: [1, 1.06, 1] }}
                      transition={{ duration: 2.8, repeat: Infinity, ease: "easeInOut" }}
                    >
                      contre
                    </motion.span>

                    <div className="flex min-w-0 flex-col items-center gap-3 text-center">
                      <motion.div
                        style={{ transformStyle: "preserve-3d" }}
                        animate={
                          shouldReduceMotion
                            ? undefined
                            : { y: [0, -5, 0], rotateY: [7, -7, 7], rotateX: [-3, 3, -3] }
                        }
                        transition={{ duration: 4.5, delay: 0.7, repeat: Infinity, ease: "easeInOut" }}
                      >
                        <TeamMark code={featuredMatch.away_code} badgeUrl={featuredMatch.away_badge_url} featured />
                      </motion.div>
                      <span className="line-clamp-2 text-sm font-bold leading-5 sm:text-base">{featuredMatch.away_team}</span>
                    </div>
                  </div>
                </div>
                <Link
                  to={matchLink(featuredMatch)}
                  state={{ from: "/" }}
                  className="group relative z-10 flex min-h-10 items-center justify-between border-t border-white/15 pt-4 text-sm font-semibold text-white/85 transition-colors hover:text-white focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-white focus-visible:ring-offset-2 focus-visible:ring-offset-ink"
                >
                  {featuredMatch.venue || "Détails de la rencontre"}
                  <motion.span
                    aria-hidden="true"
                    className="inline-flex"
                    animate={shouldReduceMotion ? undefined : { x: [0, 3, 0] }}
                    transition={{ duration: 2.2, repeat: Infinity, ease: "easeInOut" }}
                  >
                    <ArrowRight size={16} />
                  </motion.span>
                </Link>
              </>
            ) : (
              <div className="relative z-10 py-10">
                <p className="font-semibold">{apiError ? "Calendrier momentanément indisponible." : "Aucun match à venir."}</p>
                <Link to="/matches" className="mt-3 inline-flex min-h-10 items-center gap-2 text-sm font-semibold text-pitch hover:text-white">
                  Consulter le calendrier <ArrowRight size={15} />
                </Link>
              </div>
            )}
          </motion.section>
        </section>

        <motion.nav
          aria-label="Explorer FUTORA"
          initial={initialAnimation}
          whileInView="visible"
          viewport={{ once: true, amount: 0.2 }}
          variants={groupVariants}
          style={{ perspective: 900 }}
          className="grid border-y border-line bg-white/75 backdrop-blur-xs sm:grid-cols-3"
        >
          {destinations.map(({ to, label, description, icon: Icon, isLive }, index) => (
            <MotionLink
              key={to}
              to={to}
              variants={itemVariants}
              whileHover={shouldReduceMotion ? undefined : { y: -3, rotateX: 3 }}
              style={{ transformStyle: "preserve-3d" }}
              className="group flex min-h-[88px] items-center gap-4 border-b border-line px-2 py-4 transition-colors hover:bg-white/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-leaf sm:border-b-0 sm:px-5 sm:py-5 sm:first:pl-2 sm:last:pr-2 sm:[&:not(:last-child)]:border-r"
            >
              <span className="relative flex shrink-0 items-center justify-center" aria-hidden="true">
                {isLive && !shouldReduceMotion && (
                  <motion.span
                    className="absolute h-7 w-7 rounded-full bg-leaf/25"
                    animate={{ scale: [0.8, 1.55], opacity: [0.7, 0] }}
                    transition={{ duration: 1.8, repeat: Infinity, ease: "easeOut" }}
                  />
                )}
                <motion.span
                  className="relative inline-flex"
                  animate={
                    shouldReduceMotion
                      ? undefined
                      : isLive
                        ? { scale: [1, 1.12, 1] }
                        : { y: [0, -2, 0] }
                  }
                  transition={{
                    duration: isLive ? 1.8 : 3.2,
                    delay: index * 0.35,
                    repeat: Infinity,
                    ease: "easeInOut",
                  }}
                >
                  <Icon size={20} strokeWidth={1.8} className="text-leaf" />
                </motion.span>
              </span>

              <span className="min-w-0 flex-1">
                <span className="flex items-center gap-2 text-sm font-bold text-ink">
                  {label}
                  {isLive && (
                    <motion.span
                      aria-hidden="true"
                      className="h-1.5 w-1.5 rounded-full bg-leaf"
                      animate={shouldReduceMotion ? undefined : { opacity: [1, 0.3, 1], scale: [1, 1.35, 1] }}
                      transition={{ duration: 1.6, repeat: Infinity, ease: "easeInOut" }}
                    />
                  )}
                </span>
                <span className="mt-1 block text-xs text-muted">{description}</span>
              </span>
              <ChevronRight size={16} className="shrink-0 text-control transition-transform group-hover:translate-x-0.5" aria-hidden="true" />
            </MotionLink>
          ))}
        </motion.nav>

        <section aria-labelledby="upcoming-heading">
          <motion.div
            initial={initialAnimation}
            whileInView="visible"
            viewport={{ once: true, amount: 0.5 }}
            variants={itemVariants}
            className="mb-5 flex flex-wrap items-end justify-between gap-3"
          >
            <div>
              <p className="mb-1 text-xs font-bold uppercase tracking-[0.12em] text-leaf">Le calendrier</p>
              <h2 id="upcoming-heading" className="display-font text-2xl font-extrabold tracking-[-0.5px] text-ink">
                À suivre ensuite
              </h2>
            </div>
            <Link to="/matches" className="group inline-flex min-h-10 items-center gap-1 text-sm font-bold text-leaf hover:text-ink">
              Tous les matchs
              <motion.span
                aria-hidden="true"
                className="inline-flex"
                animate={shouldReduceMotion ? undefined : { x: [0, 2.5, 0] }}
                transition={{ duration: 2.4, repeat: Infinity, ease: "easeInOut" }}
              >
                <ChevronRight size={16} />
              </motion.span>
            </Link>
          </motion.div>

          {loading ? (
            <motion.p
              role="status"
              className="rounded-lg border border-dashed border-line bg-white/90 px-5 py-8 text-center text-sm text-muted"
              animate={shouldReduceMotion ? undefined : { opacity: [0.45, 1, 0.45] }}
              transition={{ duration: 1.4, repeat: Infinity, ease: "easeInOut" }}
            >
              Chargement des rencontres…
            </motion.p>
          ) : nextMatches.length ? (
            <motion.ol
              initial={initialAnimation}
              whileInView="visible"
              viewport={{ once: true, amount: 0.15 }}
              variants={groupVariants}
              className="divide-y divide-line border-y border-line bg-white/75 backdrop-blur-xs"
            >
              {nextMatches.map((match, index) => {
                const kickoffAt = new Date(match.kickoff_at);
                return (
                  <motion.li
                    key={match.id}
                    variants={itemVariants}
                    whileHover={shouldReduceMotion ? undefined : { x: 3 }}
                    transition={{ type: "spring", stiffness: 360, damping: 28 }}
                  >
                    <Link
                      to={matchLink(match)}
                      state={{ from: "/" }}
                      className="grid min-h-[76px] grid-cols-[62px_minmax(0,1fr)_auto] items-center gap-3 px-1 py-3 transition-colors hover:bg-white/95 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-leaf sm:grid-cols-[90px_minmax(0,1fr)_minmax(120px,0.7fr)_auto] sm:gap-5 sm:px-3"
                    >
                      <time dateTime={match.kickoff_at} className="flex items-center gap-1.5 text-xs font-bold tabular-nums text-muted">
                        <motion.span
                          aria-hidden="true"
                          className="h-1.5 w-1.5 rounded-full bg-leaf/70"
                          animate={shouldReduceMotion ? undefined : { opacity: [0.35, 1, 0.35] }}
                          transition={{ duration: 2.2, delay: index * 0.4, repeat: Infinity, ease: "easeInOut" }}
                        />
                        {timeFormatter.format(kickoffAt)}
                      </time>
                      <span className="flex min-w-0 items-center gap-2.5">
                        <TeamMark code={match.home_code} badgeUrl={match.home_badge_url} />
                        <span className="truncate text-sm font-bold text-ink">{match.home_team}</span>
                        <span className="shrink-0 text-xs font-medium text-muted">—</span>
                        <span className="truncate text-sm font-bold text-ink">{match.away_team}</span>
                        <TeamMark code={match.away_code} badgeUrl={match.away_badge_url} />
                      </span>
                      <span className="hidden truncate text-xs font-medium text-muted sm:block">{match.league}</span>
                      <span className="sr-only">
                        {dateFormatter.format(kickoffAt)}, {match.league}
                      </span>
                      <ChevronRight size={16} className="text-control" aria-hidden="true" />
                    </Link>
                  </motion.li>
                );
              })}
            </motion.ol>
          ) : (
            <p role="status" className="rounded-lg border border-dashed border-line bg-white/90 px-5 py-8 text-center text-sm text-muted">
              {loading ? "Chargement des rencontres…" : apiError ? "Les prochaines rencontres ne sont pas disponibles." : "Pas d’autre rencontre programmée pour le moment."}
            </p>
          )}
        </section>

        <div className="flex items-center gap-2 border-t border-line pt-5 text-xs text-muted">
          <motion.span
            aria-hidden="true"
            className="inline-flex shrink-0"
            animate={shouldReduceMotion ? undefined : { rotate: [0, -6, 6, 0] }}
            transition={{ duration: 5, repeat: Infinity, repeatDelay: 2, ease: "easeInOut" }}
          >
            <CalendarDays size={14} className="text-leaf" />
          </motion.span>
          Les horaires sont affichés selon votre fuseau horaire.
        </div>
      </div>
    </>
  );
}

export { HomePage };