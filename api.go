package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"
)

// baseURL est l'adresse de l'API. C'est une variable (et pas une constante)
// pour que les tests puissent la remplacer par un faux serveur local.
var baseURL = "https://valorant-api.com/v1"

// langue des données renvoyées par l'API.
const langue = "fr-FR"

// client HTTP partagé : un timeout évite qu'une API lente bloque le site.
var client = &http.Client{Timeout: 10 * time.Second}

// reponseAPI est l'enveloppe commune de toutes les réponses de valorant-api.com :
// {"status": 200, "data": ...}.
type reponseAPI[T any] struct {
	Status int `json:"status"`
	Data   T   `json:"data"`
}

// Agent est un agent jouable de Valorant.
type Agent struct {
	UUID            string    `json:"uuid"`
	Nom             string    `json:"displayName"`
	Description     string    `json:"description"`
	Icone           string    `json:"displayIcon"`
	Portrait        string    `json:"fullPortrait"`
	PortraitBuste   string    `json:"bustPortrait"`
	Fond            string    `json:"background"`
	CouleursDegrade []string  `json:"backgroundGradientColors"`
	EstJouable      bool      `json:"isPlayableCharacter"`
	Role            *Role     `json:"role"`
	Competences     []Ability `json:"abilities"`
}

// Role est le rôle d'un agent (Duelliste, Initiateur, Sentinelle, Contrôleur).
type Role struct {
	UUID        string `json:"uuid"`
	Nom         string `json:"displayName"`
	Description string `json:"description"`
	Icone       string `json:"displayIcon"`
}

// Ability est une compétence d'un agent.
type Ability struct {
	Slot        string `json:"slot"`
	Nom         string `json:"displayName"`
	Description string `json:"description"`
	Icone       string `json:"displayIcon"`
}

// recuperer appelle un endpoint de l'API et décode le champ "data" dans dest.
// Toute erreur (réseau, code HTTP, JSON invalide) est renvoyée : c'est
// à l'appelant de décider quoi afficher.
func recuperer[T any](endpoint string, dest *T) error {
	url := fmt.Sprintf("%s/%s?language=%s", baseURL, endpoint, langue)

	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("appel %s : %w", endpoint, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("appel %s : code HTTP %d", endpoint, resp.StatusCode)
	}

	var rep reponseAPI[T]
	if err := json.NewDecoder(resp.Body).Decode(&rep); err != nil {
		return fmt.Errorf("décodage %s : %w", endpoint, err)
	}

	*dest = rep.Data
	return nil
}

// ---------- Cache mémoire ----------

// dureeCache : les données Valorant changent rarement, on les garde 1h.
const dureeCache = time.Hour

// entreeCache est une donnée gardée en mémoire avec son heure de chargement.
type entreeCache struct {
	donnees  any
	chargeLe time.Time
}

var (
	cacheMu sync.Mutex // protège cache : plusieurs visiteurs en même temps
	cache   = map[string]entreeCache{}
)

// enCache renvoie la donnée rangée sous cle si elle a moins d'une heure.
// Sinon elle appelle charger() et garde le résultat. Si charger() échoue
// mais qu'une ancienne donnée existe, on sert l'ancienne donnée : le site
// reste utilisable même quand l'API est hors ligne.
// Le verrou est gardé pendant le chargement pour qu'un seul visiteur
// appelle l'API à la fois.
func enCache[T any](cle string, charger func() (T, error)) (T, error) {
	cacheMu.Lock()
	defer cacheMu.Unlock()

	ancienne, existe := cache[cle]
	if existe && time.Since(ancienne.chargeLe) < dureeCache {
		return ancienne.donnees.(T), nil
	}

	donnees, err := charger()
	if err != nil {
		if existe {
			log.Printf("cache %s : API en erreur, ancienne donnée servie (%v)", cle, err)
			return ancienne.donnees.(T), nil
		}
		var vide T
		return vide, err
	}

	cache[cle] = entreeCache{donnees: donnees, chargeLe: time.Now()}
	return donnees, nil
}

// ---------- Agents ----------

// getAgents renvoie les agents jouables, depuis le cache si possible.
func getAgents() ([]Agent, error) {
	return enCache("agents", chargerAgents)
}

// chargerAgents appelle l'API. Le filtre est fait à la main en Go :
// l'API renvoie aussi un doublon non jouable, qu'on écarte ici.
func chargerAgents() ([]Agent, error) {
	var tous []Agent
	if err := recuperer("agents", &tous); err != nil {
		return nil, err
	}

	jouables := make([]Agent, 0, len(tous))
	for _, a := range tous {
		if a.EstJouable {
			jouables = append(jouables, a)
		}
	}
	return jouables, nil
}
