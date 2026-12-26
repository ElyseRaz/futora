# FUTORA

FUTORA est une application de football en français avec des pages dédiées aux rencontres, aux classements et aux compétitions. Le frontend React est construit avec Tailwind CSS et des composants au style shadcn/ui. L'API Go interroge football-data.org v4 et OpenLigaDB, puis met leurs réponses en cache dans PostgreSQL.

> Si football-data.org est indisponible avant le premier chargement du cache, l'interface signale l'erreur et affiche des données de démonstration.

## Démarrer

Prérequis : Node.js 20 ou plus récent, npm et Docker Compose.

Copier `.env.example` vers `.env` et renseigner `FOOTBALL_DATA_API_TOKEN` avec un jeton football-data.org valide. Pour compléter les buteurs, renseigner aussi `APIFOOTBALL_API_KEY` avec une clé de [APIfootball.com](https://apifootball.com/). L'application découvre les ligues exposées par cette clé et les associe aux compétitions connues (Premier League, La Liga, Bundesliga, Ligue 1, Serie A, etc.). La couverture dépend du forfait souscrit ; les compétitions absentes du compte restent disponibles via les autres sources de l'application, mais leurs buteurs ne peuvent pas être enrichis par APIfootball.com. Les clés restent côté backend et ne sont jamais envoyées au navigateur.

1. Démarrer PostgreSQL et l'API Go :

   ```sh
   docker compose up --build
   ```

   La base crée son cache au premier démarrage. L'API est disponible sur `http://localhost:8080`.

2. Dans un autre terminal, installer les dépendances puis lancer l'interface :

   ```sh
   npm install
   npm run dev
   ```

   Ouvrir l'adresse indiquée par Vite (par défaut `http://localhost:5173`). Vite relaie `/api` vers le backend Go.

Pour vider le cache PostgreSQL, arrêter les services et supprimer le volume nommé `postgres_data`, puis relancer Docker Compose.

## API

- `GET /api/health` — état du service et de PostgreSQL.
- `GET /api/v1/matches` — prochains matchs disponibles auprès des deux fournisseurs, triés par date.
- `GET /api/v1/matches/{id}` — détails enrichis des matchs football-data.org : score, événements, compositions, statistiques et arbitres lorsqu'ils sont fournis.
- `GET /api/v1/live` — rencontres en cours et scores disponibles, actualisés toutes les 30 secondes.
- `GET /api/v1/results` — résultats disponibles des rencontres terminées du dernier mois.
- `GET /api/v1/standings?league=CL` — classement d'une compétition football-data.org accessible (code ou nom).
- `GET /api/v1/leagues` — compétitions accessibles via football-data.org et saisons de football disponibles dans OpenLigaDB.

## Fournisseur de données

Le backend utilise l'API v4 de [football-data.org](https://www.football-data.org/) avec l'en-tête `X-Auth-Token` pour les compétitions, rencontres et classements accessibles au compte. Il ajoute les saisons de football actuellement disponibles dans l'API JSON d'[OpenLigaDB](https://www.openligadb.de/) pour les 2e et 3e Bundesliga, la Coupe d'Allemagne, la Coupe du monde, l'Europa League et la Conference League, ainsi que d'autres compétitions OpenLigaDB si elles ne sont pas déjà fournies par football-data.org. Ces compétitions apparaissent dans les pages des matchs et résultats ; aucun lien de classement ni de détail n'est affiché lorsqu'OpenLigaDB ne fournit pas ces fonctions dans l'application. Si `APIFOOTBALL_API_KEY` est configurée, [APIfootball.com](https://apifootball.com/) complète les buteurs manquants pour les compétitions qu'elle expose au compte. La liste des ligues est mise en cache 24 heures ; les événements sont associés aux matchs par équipes et heure du coup d'envoi, puis mis en cache dans PostgreSQL pendant 90 secondes en direct et huit heures pour les matchs terminés. Le backend ignore les compétitions absentes du forfait et les associations ambiguës. Pour le direct OpenLigaDB, le backend suit le groupe en cours et vérifie les changements au plus toutes les 30 secondes via `getlastchangedate` avant de recharger les matchs. Les saisons disponibles sont vérifiées quotidiennement et les données hors direct sont mises en cache huit heures. Le cache sert de secours en cas d'indisponibilité temporaire. Les matchs football-data.org du mois à venir sont chargés par fenêtres de dix jours et incluent les statuts planifiés (`SCHEDULED` et `TIMED`). OpenLigaDB dépend des données communautaires et peut ne pas avoir de buteurs ou de scores pour chaque match. N'intégrez jamais les jetons au code frontend ; configurez-les uniquement dans `.env`.
