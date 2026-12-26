import { lazy, Suspense } from "react";
import { BrowserRouter, Navigate, NavLink, Route, Routes } from "react-router-dom";
import { CalendarDays, Goal, History, Radio, Trophy } from "lucide-react";
import futoraLogo from "./public/Gemini_Generated_Image_3f9069ad3f7b9bf6.png";
import { LeaguesPage } from "./pages/LeaguesPage";
import { LivePage } from "./pages/LivePage";
import { MatchDetailsPage } from "./pages/MatchDetailsPage";
import { MatchesPage } from "./pages/MatchesPage";
import { ResultsPage } from "./pages/ResultsPage";
import { StandingsPage } from "./pages/StandingsPage";

const HomePage = lazy(() => import("./pages/HomePage").then(({ HomePage: page }) => ({ default: page })));

const navLinks = [
  { to: "/matches", label: "Rencontres", icon: CalendarDays },
  { to: "/live", label: "En direct", icon: Radio },
  { to: "/results", label: "Résultats", icon: History },
  { to: "/standings", label: "Classements", icon: Trophy },
  { to: "/leagues", label: "Compétitions", icon: Goal },
];

function App() {
  return (
    <BrowserRouter>
      <div className="min-h-screen bg-paper">
        <a
          href="#main-content"
          className="sr-only z-50 rounded-md bg-white px-4 py-3 font-bold text-ink focus:not-sr-only focus:fixed focus:left-4 focus:top-4"
        >
          Aller au contenu
        </a>
        <header className="sticky top-0 z-20 border-b border-line bg-white">
          <div className="mx-auto flex min-h-[70px] max-w-[1440px] flex-wrap items-center justify-between gap-y-3 px-5 py-1 sm:px-8 lg:px-12">
            <NavLink className="flex items-center gap-2.5" to="/" aria-label="FUTORA, accueil">
              <img src={futoraLogo} alt="FUTORA" className="h-16 w-32 object-cover object-center" />
            </NavLink>

            <nav
              className="order-3 grid w-full grid-cols-3 gap-1 md:order-none md:flex md:w-auto md:items-center md:gap-8"
              aria-label="Navigation principale"
            >
              {navLinks.map(({ to, label, icon: Icon }) => (
                <NavLink
                  key={to}
                  to={to}
                  className={({ isActive }) =>
                    `flex min-h-10 items-center justify-center gap-1 rounded-md px-1 py-2 text-[10px] font-semibold transition-colors sm:text-xs md:min-h-0 md:justify-start md:gap-2 md:rounded-none md:px-0 md:py-1.5 md:text-sm ${
                      isActive ? "text-leaf" : "text-muted hover:text-ink"
                    }`
                  }
                >
                  <Icon size={14} className="shrink-0 md:hidden" />
                  {label}
                </NavLink>
              ))}
            </nav>

            <div className="flex items-center gap-2 text-xs font-semibold text-muted">
              <span className="h-2 w-2 rounded-full bg-leaf" />
              <span className="hidden sm:inline">Saison en cours</span>
              <span className="sm:hidden">En cours</span>
            </div>
          </div>
        </header>

        <main
          id="main-content"
          tabIndex={-1}
          className="mx-auto min-h-[calc(100vh-150px)] max-w-[1440px] px-5 pb-16 pt-8 sm:px-8 sm:pt-10 lg:px-12"
        >
          <Routes>
            <Route
              path="/"
              element={
                <Suspense fallback={<p role="status" className="py-12 text-sm text-muted">Chargement de FUTORA…</p>}>
                  <HomePage />
                </Suspense>
              }
            />
            <Route path="/matches" element={<MatchesPage />} />
            <Route path="/live" element={<LivePage />} />
            <Route path="/results" element={<ResultsPage />} />
            <Route path="/match/:id" element={<MatchDetailsPage />} />
            <Route path="/standings" element={<StandingsPage />} />
            <Route path="/leagues" element={<LeaguesPage />} />
            <Route path="*" element={<Navigate to="/matches" replace />} />
          </Routes>
        </main>

        <footer className="mx-auto flex max-w-[1440px] flex-col items-center justify-between gap-3 border-t border-line px-5 py-5 text-xs text-muted sm:flex-row sm:px-8 lg:px-12">
          <span>© {new Date().getFullYear()} FUTORA. Le football, tout simplement.</span>
          <span>
            Données : football-data.org,{" "}
            <a href="https://www.openligadb.de/lizenz" target="_blank" rel="noreferrer" className="underline underline-offset-2">
              OpenLigaDB (ODbL 1.0)
            </a>{" "}
            et <a href="https://apifootball.com/" target="_blank" rel="noreferrer" className="underline underline-offset-2">
              APIfootball.com (buteurs)
            </a>
            .
          </span>
        </footer>
      </div>
    </BrowserRouter>
  );
}

export default App;
