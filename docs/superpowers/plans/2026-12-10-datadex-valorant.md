# DataDex Valorant Implementation Plan

> **For agentic workers:** une tâche par créneau de 30 min. Chaque tâche : branche dédiée → commits → merge `--no-ff` dans `main` → push. Cases `- [ ]` cochées au fil de l'eau.

**Goal:** Site Go + HTML/CSS (sans JS) qui affiche skins, agents et maps de Valorant depuis valorant-api.com, avec recherche, filtres, pagination et favoris codés à la main.

**Architecture:** Un seul package `main`. `api.go` récupère et met en cache les données (1h). `skins.go` contient la logique pure (recherche/filtres/pagination), testée avec `testing`. `handlers.go` rend les templates `html/template` à partir d'un `layout.html` commun.

**Tech Stack:** Go 1.22+ (stdlib uniquement : `net/http`, `html/template`, `encoding/json`, `sync`, `testing`), HTML, CSS.

**Spec:** `docs/superpowers/specs/2026-12-10-datadex-valorant-design.md`

## Global Constraints

- Aucun JavaScript, aucune dépendance externe (`go.mod` sans `require`).
- Tous les appels API avec `?language=fr-FR`, timeout client 10 s.
- Jamais de paramètres de recherche/filtre/pagination de l'API.
- Couleur principale `#FF4655`, fond sombre.
- Conventional Commits en français, une branche par tâche, `main` toujours fonctionnel.
- Port d'écoute : `:8080`.

## Review Focus

- API hors ligne au premier lancement → page 503, le serveur ne plante pas (Tâche 2).
- `?page=999`, `?page=abc`, `?parPage=7` → valeurs ramenées dans les bornes (page 1..max, parPage ∈ {10,20,30}, défaut 20) (Tâche 6).
- Recherche vide ou sans résultat → message « Aucun skin trouvé », pas de page blanche (Tâche 6).
- `/agents/{id}` ou `/skins/{id}` inconnu → 404 (Tâches 3, 5).
- `favoris.json` absent ou vide → liste vide, fichier recréé à l'écriture ; doublon ignoré (Tâche 7).

---

### Tâche 1 (10h15) : Socle serveur — branche `feat/socle`

**Files:** Create `go.mod`, `main.go`, `handlers.go`, `templates/layout.html`, `templates/accueil.html`, `templates/erreur.html`, `static/style.css`

**Produces:** `render(w http.ResponseWriter, page string, data any)` ; `renderErreur(w http.ResponseWriter, code int, msg string)`.

- [ ] `go mod init datadex-valorant`
- [ ] `main.go` : `http.NewServeMux`, `GET /static/` (FileServer), `GET /{$}` → accueil, `/` → 404.
- [ ] `layout.html` : header (logo + nav Accueil/Skins/Agents/Maps/Favoris/À propos + barre de recherche `GET /recherche`) et footer.
- [ ] `style.css` : variables couleurs, fond sombre, rouge `#FF4655`, header/footer.
- [ ] Vérif : `go run .` puis `curl -s -o /dev/null -w "%{http_code}" localhost:8080/` → `200`, `/nimporte` → `404`.
- [ ] Commit `feat: socle serveur Go avec layout header/footer`, merge, push.

### Tâche 2 (10h45) : Client API + cache + liste agents — branche `feat/api-agents`

**Files:** Create `api.go`, `templates/agents.html` ; Modify `main.go`, `handlers.go`

**Produces:** structs `Agent`, `Role`, `Ability`, `Map`, `Callout`, `Weapon`, `Skin`, `Chroma`, `ContentTier` ; `getAgents() ([]Agent, error)` (filtre `isPlayableCharacter`), `getMaps() ([]Map, error)`, `getWeapons() ([]Weapon, error)`, `getTiers() ([]ContentTier, error)`. Cache : map protégée par `sync.Mutex`, TTL 1h, sert l'ancienne donnée si le refresh échoue.

- [ ] `GET /agents` : grille portrait + nom + rôle.
- [ ] Erreur API sans cache → `renderErreur(w, 503, "API Valorant indisponible")`.
- [ ] Vérif : `/agents` → 200 avec ~28 agents ; couper le réseau au premier lancement → 503.
- [ ] Commit, merge, push.

### Tâche 3 (11h15) : Détail agent + accueil — branche `feat/agents-detail`

**Files:** Create `templates/agent.html` ; Modify `handlers.go`, `templates/accueil.html`

- [ ] `GET /agents/{id}` : grand portrait sur fond coloré, rôle + description, 4 compétences, `<audio controls>` voice line. Id inconnu → 404.
- [ ] Accueil : hero + 4 agents en vedette (tirage aléatoire `math/rand/v2`).
- [ ] Commit, merge, push.

### Tâche 4 (11h45) : Maps — branche `feat/maps`

**Files:** Create `templates/maps.html`, `templates/map.html` ; Modify `handlers.go`

- [ ] `GET /maps` : toutes les maps, badge « Compétitif » si `len(callouts) > 0`, sinon « Autre ».
- [ ] `GET /maps/{id}` : splash, minimap, callouts groupés par `regionName` (map → slice, trié). Id inconnu → 404.
- [ ] Commit, merge, push.

### Tâche 5 (12h15) : Collection skins + détail — branche `feat/skins`

**Files:** Create `skins.go`, `templates/skins.html`, `templates/skin.html` ; Modify `handlers.go`

**Produces:** `type SkinItem struct{ ID, Nom, Arme, Categorie, Rarete, CouleurRarete, Icone, Theme string; Chromas []Chroma; Videos []string }` ; `buildSkins(weapons []Weapon, tiers []ContentTier) []SkinItem` (exclut `contentTierUuid` vide et noms « Standard »/« Aléatoire »).

- [ ] `GET /skins` : grille (sans filtres pour l'instant), tri alphabétique.
- [ ] `GET /skins/{id}` : chromas, `<video controls>` des niveaux/chromas qui ont `streamedVideo`, skins du même thème (même `themeUuid`). Id inconnu → 404.
- [ ] Commit, merge, push.

### Tâche 6 (12h45) : Recherche, filtres, pagination — branche `feat/recherche-filtres`

**Files:** Modify `skins.go`, `handlers.go`, `templates/skins.html` ; Create `skins_test.go`, `templates/recherche.html`

**Produces:** `rechercher(skins []SkinItem, q string) []SkinItem` ; `filtrer(skins []SkinItem, arme, rarete, categorie string) []SkinItem` ; `paginer(skins []SkinItem, page, parPage int) (res []SkinItem, page, totalPages int)`.

- [ ] Tests d'abord : `TestRechercherNomEtArme` (« prime » trouve « Vandal Prime » ; « vandal » trouve tous les skins Vandal ; insensible à la casse), `TestFiltrerCumulable` (arme + rareté réduit l'ensemble), `TestPaginerBornes` (page 999 → dernière, parPage 7 → 20).
- [ ] `go test ./...` → FAIL, implémenter, → PASS.
- [ ] Formulaire GET dans `skins.html` : 3 `<select>` + `parPage`, liens de pagination qui conservent les paramètres.
- [ ] `GET /recherche?q=` réutilise filtres + pagination, message si 0 résultat.
- [ ] Commit, merge, push.

### Après 12h45 (non planifié aujourd'hui)

- Tâche 7 : favoris (`favoris.go`, `sync.Mutex`, POST ajouter/retirer, page `/favoris`).
- Tâche 8 : `/a-propos` + FAQ, README complet, design final.
- Tâche 9 : bonus meta agents.
