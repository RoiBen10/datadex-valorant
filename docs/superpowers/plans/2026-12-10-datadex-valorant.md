# DataDex Valorant Implementation Plan

> **For agentic workers:** UNE SEULE petite étape par session de travail (prochaine case `- [ ]` non cochée). Chaque étape : se placer sur la branche de sa fonctionnalité (la créer depuis `main` si besoin), coder, vérifier, cocher la case, commit Conventional Commits en français, push de la branche. Quand la dernière étape d'une fonctionnalité est faite : merge `--no-ff` dans `main` et push `main`.

**Goal:** Site Go + HTML/CSS (sans JS) qui affiche skins, agents et maps de Valorant depuis valorant-api.com, avec recherche, filtres, pagination et favoris codés à la main.

**Architecture:** Un seul package `main`. `api.go` récupère et met en cache les données (1h). `skins.go` contient la logique pure (recherche/filtres/pagination), testée avec `testing`. `handlers.go` rend les templates `html/template` à partir d'un `layout.html` commun.

**Tech Stack:** Go 1.22+ (stdlib uniquement : `net/http`, `html/template`, `encoding/json`, `sync`, `testing`), HTML, CSS.

**Spec:** `docs/superpowers/specs/2026-12-10-datadex-valorant-design.md`

## Global Constraints

- Aucun JavaScript, aucune dépendance externe (`go.mod` sans `require`).
- Tous les appels API avec `?language=fr-FR`, timeout client 10 s.
- Jamais de paramètres de recherche/filtre/pagination de l'API.
- Couleur principale `#FF4655`, fond sombre.
- Conventional Commits en français, une branche par fonctionnalité, `main` toujours fonctionnel.
- Port d'écoute : `:8080`.

## Review Focus

- API hors ligne au premier lancement → page 503, le serveur ne plante pas (étape 8).
- `?page=999`, `?page=abc`, `?parPage=7` → page ramenée dans 1..max, parPage ∈ {10,20,30}, défaut 20 (étape 18).
- Recherche vide ou sans résultat → message « Aucun skin trouvé » (étape 20).
- `/agents/{id}`, `/maps/{id}`, `/skins/{id}` inconnu → 404 (étapes 9, 12, 15).
- `favoris.json` absent ou vide → liste vide ; doublon ignoré (étape 21).

## Interfaces partagées

- `render(w http.ResponseWriter, page string, data any)` et `renderErreur(w http.ResponseWriter, code int, msg string)` — `handlers.go`.
- `getAgents() ([]Agent, error)` (filtre `isPlayableCharacter`), `getMaps() ([]Map, error)`, `getWeapons() ([]Weapon, error)`, `getTiers() ([]ContentTier, error)` — `api.go`.
- `type SkinItem struct{ ID, Nom, Arme, Categorie, Rarete, CouleurRarete, Icone, Theme string; Chromas []Chroma; Videos []string }` ; `buildSkins(weapons []Weapon, tiers []ContentTier) []SkinItem` — `skins.go`.
- `rechercher(skins []SkinItem, q string) []SkinItem`, `filtrer(skins []SkinItem, arme, rarete, categorie string) []SkinItem`, `paginer(skins []SkinItem, page, parPage int) (res []SkinItem, page, totalPages int)` — `skins.go`.
- `chargerFavoris() ([]string, error)`, `ajouterFavori(id string) error`, `retirerFavori(id string) error` — `favoris.go`.

---

## Fonctionnalité A — Socle (branche `feat/socle`)

- [x] **1.** `go mod init datadex-valorant` + `main.go` minimal : `GET /{$}` répond « DataDex Valorant ». Vérif : `curl localhost:8080/` → 200.
- [x] **2.** `templates/layout.html` (header avec nav Accueil/Skins/Agents/Maps/Favoris/À propos + barre de recherche `GET /recherche`, footer) + `templates/accueil.html` ; `render()` dans `handlers.go`.
- [ ] **3.** `static/style.css` de base (variables couleurs, fond sombre, `#FF4655`, header/footer) servi par `GET /static/`.
- [ ] **4.** `templates/erreur.html` + `renderErreur()` ; route inconnue → 404. Vérif : `/nimporte` → 404. **Merge dans `main`.**

## Fonctionnalité B — Agents (branche `feat/agents`)

- [ ] **5.** `api.go` : client HTTP (timeout 10 s, `language=fr-FR`), structs `Agent`/`Role`/`Ability`, `getAgents()`.
- [ ] **6.** Cache mémoire (`sync.Mutex`, TTL 1h, sert l'ancienne donnée si le refresh échoue).
- [ ] **7.** `GET /agents` + `templates/agents.html` : grille portrait + nom + rôle.
- [ ] **8.** API indisponible sans cache → 503. Vérif hors ligne.
- [ ] **9.** `GET /agents/{id}` + `templates/agent.html` : portrait, rôle, description, 4 compétences, `<audio controls>`. Id inconnu → 404.
- [ ] **10.** Accueil : hero + 4 agents en vedette (`math/rand/v2`). **Merge dans `main`.**

## Fonctionnalité C — Maps (branche `feat/maps`)

- [ ] **11.** Structs `Map`/`Callout`, `getMaps()`, `GET /maps` avec badge « Compétitif » (callouts > 0) ou « Autre ».
- [ ] **12.** `GET /maps/{id}` : splash, minimap, callouts groupés par `regionName`. Id inconnu → 404. **Merge dans `main`.**

## Fonctionnalité D — Skins (branche `feat/skins`)

- [ ] **13.** Structs `Weapon`/`Skin`/`Chroma`/`ContentTier`, `getWeapons()`, `getTiers()`, `buildSkins()` (exclut skins sans rareté et « Standard »/« Aléatoire »).
- [ ] **14.** `GET /skins` + `templates/skins.html` : grille triée par nom.
- [ ] **15.** `GET /skins/{id}` + `templates/skin.html` : chromas, `<video controls>`, skins du même thème. Id inconnu → 404. **Merge dans `main`.**

## Fonctionnalité E — Recherche, filtres, pagination (branche `feat/recherche-filtres`)

- [ ] **16.** `skins_test.go` `TestRechercher` (« prime » trouve « Vandal Prime », « vandal » trouve tous les Vandal, insensible à la casse) → FAIL → `rechercher()` → PASS.
- [ ] **17.** `TestFiltrerCumulable` → `filtrer()` sur arme, rareté, catégorie.
- [ ] **18.** `TestPaginerBornes` (page 999 → dernière, parPage 7 → 20) → `paginer()`.
- [ ] **19.** Formulaire GET dans `skins.html` : 3 `<select>` + `parPage`, liens de pagination qui gardent les paramètres.
- [ ] **20.** `GET /recherche?q=` + `templates/recherche.html`, message si 0 résultat. **Merge dans `main`.**

## Fonctionnalité F — Favoris (branche `feat/favoris`)

- [ ] **21.** `favoris.go` : lecture/écriture `favoris.json` protégée par `sync.Mutex`.
- [ ] **22.** `POST /favoris/ajouter` et `/favoris/retirer` + bouton ★ sur skins et détail, redirection vers la page d'origine.
- [ ] **23.** `GET /favoris` + `templates/favoris.html` avec bouton retirer. **Merge dans `main`.**

## Fonctionnalité G — Finitions (branche `feat/finitions`)

- [ ] **24.** `GET /a-propos` + FAQ (4 questions du sujet).
- [ ] **25.** README complet (présentation, installation, routes, endpoints).
- [ ] **26.** Passe design (coins coupés, police, responsive). **Merge dans `main`.**

## Plus tard

- Bonus meta agents (autre source de données à trouver).
