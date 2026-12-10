package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

// fauxServeur lance un serveur local qui imite valorant-api.com
// et redirige baseURL vers lui le temps du test.
func fauxServeur(t *testing.T, code int, corps string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("language"); got != langue {
			t.Errorf("paramètre language = %q, attendu %q", got, langue)
		}
		w.WriteHeader(code)
		w.Write([]byte(corps))
	}))
	t.Cleanup(srv.Close)

	ancien := baseURL
	baseURL = srv.URL
	t.Cleanup(func() { baseURL = ancien })
	viderCache()
	t.Cleanup(viderCache)
}

// viderCache remet le cache à zéro pour que les tests restent indépendants.
func viderCache() {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	cache = map[string]entreeCache{}
}

// expirerCache vieillit toutes les entrées comme si elles avaient plus d'une heure.
func expirerCache() {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	for cle, e := range cache {
		e.chargeLe = e.chargeLe.Add(-2 * dureeCache)
		cache[cle] = e
	}
}

const unAgent = `{"status":200,"data":[{"uuid":"1","displayName":"Jett","isPlayableCharacter":true}]}`

func TestCacheEviteLesAppelsRepetes(t *testing.T) {
	appels := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		appels++
		w.Write([]byte(unAgent))
	}))
	defer srv.Close()
	fauxServeur(t, http.StatusOK, "") // remet baseURL et le cache en place après le test
	baseURL = srv.URL

	for i := 0; i < 3; i++ {
		if _, err := getAgents(); err != nil {
			t.Fatalf("appel %d : %v", i, err)
		}
	}
	if appels != 1 {
		t.Fatalf("%d appels à l'API, attendu 1 grâce au cache", appels)
	}
}

func TestCacheRechargeApresExpiration(t *testing.T) {
	appels := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		appels++
		w.Write([]byte(unAgent))
	}))
	defer srv.Close()
	fauxServeur(t, http.StatusOK, "")
	baseURL = srv.URL

	getAgents()
	expirerCache()
	getAgents()
	if appels != 2 {
		t.Fatalf("%d appels à l'API, attendu 2 après expiration", appels)
	}
}

func TestCacheServAncienneDonneeSiAPIHorsLigne(t *testing.T) {
	enPanne := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if enPanne {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte(unAgent))
	}))
	defer srv.Close()
	fauxServeur(t, http.StatusOK, "")
	baseURL = srv.URL

	if _, err := getAgents(); err != nil {
		t.Fatalf("premier appel : %v", err)
	}
	enPanne = true
	expirerCache()

	agents, err := getAgents()
	if err != nil {
		t.Fatalf("l'ancienne donnée aurait dû être servie, erreur : %v", err)
	}
	if len(agents) != 1 || agents[0].Nom != "Jett" {
		t.Fatalf("agents = %+v, attendu l'ancienne liste", agents)
	}
}

func TestGetAgentsFiltreLesNonJouables(t *testing.T) {
	fauxServeur(t, http.StatusOK, `{"status":200,"data":[
		{"uuid":"1","displayName":"Jett","isPlayableCharacter":true,
		 "role":{"displayName":"Duelliste"},
		 "abilities":[{"slot":"Ultimate","displayName":"Tempête de lames"}]},
		{"uuid":"2","displayName":"KAY/O","isPlayableCharacter":false},
		{"uuid":"3","displayName":"Sage","isPlayableCharacter":true}
	]}`)

	agents, err := getAgents()
	if err != nil {
		t.Fatalf("erreur inattendue : %v", err)
	}
	if len(agents) != 2 {
		t.Fatalf("%d agents, attendu 2 (le non jouable doit être écarté)", len(agents))
	}
	if agents[0].Nom != "Jett" || agents[0].Role.Nom != "Duelliste" {
		t.Errorf("premier agent = %+v", agents[0])
	}
	if agents[0].Competences[0].Nom != "Tempête de lames" {
		t.Errorf("compétence mal décodée : %+v", agents[0].Competences)
	}
}

func TestGetAgentsErreurHTTP(t *testing.T) {
	fauxServeur(t, http.StatusServiceUnavailable, ``)

	if _, err := getAgents(); err == nil {
		t.Fatal("une erreur était attendue quand l'API répond 503")
	}
}

func TestGetAgentsJSONInvalide(t *testing.T) {
	fauxServeur(t, http.StatusOK, `pas du json`)

	if _, err := getAgents(); err == nil {
		t.Fatal("une erreur était attendue pour un JSON invalide")
	}
}

// TestGetAgentsVraieAPI appelle la vraie API. Désactivé par défaut :
// lancer avec DATADEX_LIVE=1 go test -run VraieAPI
func TestGetAgentsVraieAPI(t *testing.T) {
	if os.Getenv("DATADEX_LIVE") == "" {
		t.Skip("définir DATADEX_LIVE=1 pour appeler la vraie API")
	}
	agents, err := getAgents()
	if err != nil {
		t.Fatalf("erreur : %v", err)
	}
	if len(agents) < 20 {
		t.Fatalf("seulement %d agents jouables", len(agents))
	}
	for _, a := range agents {
		if !a.EstJouable || a.Role == nil {
			t.Errorf("agent invalide : %s", a.Nom)
		}
	}
	t.Logf("%d agents jouables, premier : %s (%s)", len(agents), agents[0].Nom, agents[0].Role.Nom)
}
