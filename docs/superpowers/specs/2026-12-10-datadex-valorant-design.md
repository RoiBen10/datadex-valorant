# DataDex Valorant — Design

## Intention

Projet scolaire « DataDex : fetch & show » (Ynov). Répertoire des skins, agents et maps de Valorant, alimenté par une API REST JSON. Le but est de manipuler les données à la main en Go : recherche, filtres, pagination et favoris.

## Contraintes (sujet)

- Go (bibliothèque standard uniquement), HTML, CSS. **Aucun JavaScript.**
- Au moins 3 endpoints exploités.
- Recherche, filtres et pagination codés en Go. On n'utilise jamais ceux de l'API.
- Favoris persistants dans un seul fichier `.json` côté serveur, communs à tous les visiteurs.
- Le site ne doit pas planter si l'API est hors ligne : gestion des erreurs, codes HTTP, pages d'erreur.
- Chaque page a un header avec menu de navigation et un footer.
- README : présentation, installation, routes, endpoints. Page À propos avec une FAQ de retour d'expérience.
- Git : Conventional Commits, une branche par fonctionnalité, `main` toujours stable.

## API

valorant-api.com, sans clé ni quota. Tous les appels ajoutent `?language=fr-FR`.

| Endpoint | Usage |
|---|---|
| `GET /v1/agents` | Liste et détail des agents |
| `GET /v1/maps` | Liste et détail des maps |
| `GET /v1/weapons` | Armes et leurs skins imbriqués (donne l'arme de chaque skin) |
| `GET /v1/contenttiers` | Raretés des skins (nom, couleur, icône) |

Les réponses sont gardées en mémoire 1h. Si un rafraîchissement échoue, on sert les dernières données chargées. Sans aucune donnée, on affiche la page « API indisponible » (HTTP 503).

## Fonctionnalités

### Skins (collection principale)
- La collection est aplatie depuis `/v1/weapons`. Chaque skin garde son arme et la catégorie de cette arme.
- Les skins « Standard » sont exclus (pas de rareté).
- **Recherche** sur 2 propriétés : nom du skin + nom de l'arme, insensible à la casse.
- **3 filtres cumulables** : arme, rareté, catégorie d'arme.
- **Pagination** : 10, 20 ou 30 par page, choisie par l'utilisateur.
- **Détail** : variantes de couleur (chromas), vidéos de preview (`<video>`), skins du même thème.

### Agents
- Liste sans filtres. Le doublon non jouable est écarté en Go.
- L'accueil met des agents en vedette.
- **Détail** : rôle + description, les 4 compétences, grand portrait, voice line (`<audio>`).

### Maps
- Toutes les maps. Badge « Compétitif » si la map a des callouts, « Autre » sinon.
- **Détail** : splash, minimap, callouts groupés par zone.

### Favoris
- Skins uniquement.
- Bouton ★ dans un `<form method="post">`. Go met à jour `favoris.json` puis redirige vers la page d'origine.
- La page Favoris liste les skins et permet de les retirer.

## Routes

| Méthode | Route | Rôle |
|---|---|---|
| GET | `/` | Accueil (agents en vedette) |
| GET | `/skins` | Collection skins (filtres + pagination) |
| GET | `/skins/{id}` | Détail skin |
| GET | `/recherche?q=` | Résultats de recherche skins |
| GET | `/agents` | Liste agents |
| GET | `/agents/{id}` | Détail agent |
| GET | `/maps` | Liste maps |
| GET | `/maps/{id}` | Détail map |
| GET | `/favoris` | Page favoris |
| POST | `/favoris/ajouter` | Ajoute un skin |
| POST | `/favoris/retirer` | Retire un skin |
| GET | `/a-propos` | À propos + FAQ |
| — | 404 / 503 | Route inexistante / API indisponible |

## Structure

Un seul package `main`, routage `net/http` de Go 1.22+ (motifs `{id}`), `html/template`.

```
main.go       serveur + routes
api.go        appels API, cache 1h, structs
skins.go      recherche, filtres, pagination
favoris.go    lecture/écriture favoris.json (protégée par mutex)
handlers.go   une fonction par page + pages d'erreur
templates/    layout.html + une page par route
static/style.css
favoris.json
```

## Design visuel

Fidèle à Valorant : fond sombre, rouge `#FF4655`, police angulaire, coins coupés.

## Approches envisagées

1. **Un package, fichiers à la racine** (choisie) : simple à lire et à présenter, suffisant pour la taille du projet.
2. Plusieurs packages (`api/`, `data/`, `handlers/`) : plus propre à grande échelle, mais trop lourd ici. Rejetée par l'utilisateur.

## Hors périmètre (pour l'instant)

- Bonus « meta agents » : valorant-api n'a aucune statistique, il faudra une autre source plus tard.
- Favoris sur les agents et les maps.
- Recherche globale (agents, maps).

## Laissé au développeur

- Police exacte (Google Fonts via `<link>` CSS, sans JS).
- Agents mis en vedette sur l'accueil : sélection fixe ou tirage aléatoire en Go.
- Valeur par défaut de la pagination (20 proposé).
