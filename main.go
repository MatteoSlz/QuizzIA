package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	questionDuration = 30 * time.Second
	revealDuration   = 4 * time.Second
)

var pointsScale = []int{100, 80, 60, 40, 20, 10}

type Question struct {
	Question    string   `json:"question"`
	Options     []string `json:"options"`
	Answer      int      `json:"-"`
	Explanation string   `json:"explanation"`
}

type Player struct {
	Name        string `json:"name"`
	Score       int    `json:"score"`
	Choice      *int   `json:"choice"`
	AnsweredAt  int64  `json:"answeredAt"`
	LastCorrect bool   `json:"lastCorrect"`
	LastPoints  int    `json:"lastPoints"`
}

type PublicPlayer struct {
	Name        string `json:"name"`
	Score       int    `json:"score"`
	Answered    bool   `json:"answered"`
	Choice      *int   `json:"choice"`
	LastCorrect bool   `json:"lastCorrect"`
	LastPoints  int    `json:"lastPoints"`
}

type State struct {
	Phase        string         `json:"phase"`
	QuestionIdx  int            `json:"questionIdx"`
	Total        int            `json:"total"`
	Question     string         `json:"question"`
	Options      []string       `json:"options"`
	CorrectIndex int            `json:"correctIndex"`
	Explanation  string         `json:"explanation"`
	TimeLeft     int            `json:"timeLeft"`
	RevealLeft   int            `json:"revealLeft"`
	Players      []PublicPlayer `json:"players"`
}

var questions = []Question{
	{"Dans Pokémon Émeraude, quel duo de Pokémon légendaires oppose la terre et la mer ?", []string{"Kyogre et Groudon", "Latios et Latias", "Dialga et Palkia", "Reshiram et Zekrom"}, 0, "Kyogre représente les océans et Groudon les continents."},
	{"Dans League of Legends, quel champion est surnommé le Roi des rivières ?", []string{"Fizz", "Tahm Kench", "Nami", "Nautilus"}, 1, "Tahm Kench est connu sous le titre de Roi des rivières."},
	{"Quelle capacité Pokémon permet généralement d'éviter les attaques de type Sol ?", []string{"Lévitation", "Intimidation", "Pression", "Synchro"}, 0, "Lévitation rend normalement le Pokémon immunisé aux attaques de type Sol."},
	{"Quel est le nom de la région principale de Pokémon Noir et Blanc ?", []string{"Sinnoh", "Kalos", "Unys", "Alola"}, 2, "Pokémon Noir et Blanc se déroulent dans la région d'Unys."},
	{"Dans LoL, quel est le nom de la compétence ultime de Yasuo ?", []string{"Tempête d'acier", "Dernier souffle", "Lame du vagabond", "Mur de vent"}, 1, "L'ultime de Yasuo s'appelle Dernier souffle."},
	{"Quel Pokémon évolue en Nostenfer ?", []string{"Nosferapti", "Nosferalto", "Poissirène", "Aspicot"}, 1, "Nosferalto évolue en Nostenfer avec une forte amitié."},
	{"Quel champion de LoL utilise des cartes et peut lancer une carte dorée ?", []string{"Azir", "Twisted Fate", "Jhin", "Ryze"}, 1, "La carte dorée de Twisted Fate étourdit la cible."},
	{"Quel type est super efficace contre le type Dragon ?", []string{"Eau", "Insecte", "Fée", "Électrik"}, 2, "Le type Fée est super efficace contre le type Dragon."},
	{"Dans LoL, quelle région est associée à Demacia ?", []string{"Runeterra", "Un royaume de Runeterra", "Le Néant", "Ionia uniquement"}, 1, "Demacia est un royaume de Runeterra."},
	{"Quel Pokémon possède le talent Multiécaille ?", []string{"Dracolosse", "Drattak", "Carchacrok", "Altaria"}, 0, "Dracolosse peut avoir Multiécaille comme talent caché."},
	{"Quel champion de LoL peut se transformer en dragon ?", []string{"Shyvana", "Aurelion Sol", "Kennen", "Gnar"}, 0, "L'ultime de Shyvana lui permet de prendre sa forme de dragon."},
	{"Quelle statistique détermine principalement l'ordre d'action dans Pokémon ?", []string{"Défense", "Attaque spéciale", "Vitesse", "Précision"}, 2, "À priorité égale, le Pokémon le plus rapide agit généralement en premier."},
	{"Quel champion de LoL possède la compétence Conflagration ?", []string{"Brand", "Viktor", "Annie", "Malzahar"}, 0, "Conflagration est une compétence de Brand."},
	{"Comment Évoli évolue-t-il en Noctali ?", []string{"Pierre Nuit", "Pierre Lune", "Amitié élevée la nuit", "Échange"}, 2, "Évoli évolue avec une forte amitié lorsqu'il gagne un niveau la nuit."},
	{"Quelle récompense obtient une équipe après quatre dragons élémentaires ?", []string{"Dragon ancestral", "Âme du dragon", "Héraut", "Baron Nashor"}, 1, "Une équipe qui obtient quatre dragons élémentaires reçoit l'Âme du dragon."},
	{"Quel Pokémon est le numéro 001 du Pokédex national ?", []string{"Salamèche", "Bulbizarre", "Carapuce", "Pikachu"}, 1, "Bulbizarre est le premier Pokémon du Pokédex national."},
	{"Quel duo représente la Mort dans League of Legends ?", []string{"Kindred", "Jhin", "Aphelios", "Kayn"}, 0, "Kindred représente la Mort à travers l'Agneau et le Loup."},
	{"Quel type Pokémon a été introduit en sixième génération ?", []string{"Acier", "Fée", "Ténèbres", "Glace"}, 1, "Le type Fée a été introduit en sixième génération."},
	{"Quel champion de LoL possède la compétence Public captif ?", []string{"Caitlyn", "Jhin", "Teemo", "Shaco"}, 1, "Jhin pose des pièges avec sa compétence Public captif."},
	{"Quel Pokémon légendaire est associé au temps ?", []string{"Palkia", "Giratina", "Dialga", "Arceus"}, 2, "Dialga est associé au temps, tandis que Palkia est associé à l'espace."},
}

var (
	mu          sync.Mutex
	players     = map[string]*Player{}
	phase       = "waiting"
	questionIdx = -1
	deadline    time.Time
	revealUntil time.Time
)

func settleQuestionLocked() {
	if phase != "question" || questionIdx < 0 || questionIdx >= len(questions) {
		return
	}

	q := questions[questionIdx]

	for _, p := range players {
		p.LastCorrect = false
		p.LastPoints = 0
	}

	correct := []*Player{}

	for _, p := range players {
		if p.Choice != nil && *p.Choice == q.Answer {
			correct = append(correct, p)
		}
	}

	sort.SliceStable(correct, func(i, j int) bool {
		return correct[i].AnsweredAt < correct[j].AnsweredAt
	})

	for i := 0; i < len(correct); {
		j := i + 1

		for j < len(correct) &&
			correct[j].AnsweredAt-correct[i].AnsweredAt <= int64(100*time.Millisecond) {
			j++
		}

		points := 10
		if i < len(pointsScale) {
			points = pointsScale[i]
		}

		for k := i; k < j; k++ {
			p := correct[k]
			p.LastCorrect = true
			p.LastPoints = points
			p.Score += points
		}

		i = j
	}

	phase = "reveal"
	revealUntil = time.Now().Add(revealDuration)
}

func updatePhaseLocked() {
	now := time.Now()

	if phase == "question" && !now.Before(deadline) {
		settleQuestionLocked()
	}

	if phase == "reveal" && !now.Before(revealUntil) {
		phase = "waiting"
		deadline = time.Time{}
		revealUntil = time.Time{}
	}
}

func stateLocked() State {
	updatePhaseLocked()

	s := State{
		Phase:        phase,
		QuestionIdx:  questionIdx + 1,
		Total:        len(questions),
		CorrectIndex: -1,
	}

	if questionIdx >= 0 && questionIdx < len(questions) {
		q := questions[questionIdx]
		s.Question = q.Question
		s.Options = q.Options

		if phase == "reveal" || phase == "finished" {
			s.CorrectIndex = q.Answer
			s.Explanation = q.Explanation
		}
	}

	if phase == "question" {
		s.TimeLeft = max(0, int(time.Until(deadline).Seconds()+0.999))
	}

	if phase == "reveal" {
		s.RevealLeft = max(0, int(time.Until(revealUntil).Seconds()+0.999))
	}

	for _, p := range players {
		s.Players = append(s.Players, PublicPlayer{
			Name:        p.Name,
			Score:       p.Score,
			Answered:    p.Choice != nil,
			Choice:      p.Choice,
			LastCorrect: p.LastCorrect,
			LastPoints:  p.LastPoints,
		})
	}

	sort.Slice(s.Players, func(i, j int) bool {
		if s.Players[i].Score == s.Players[j].Score {
			return strings.ToLower(s.Players[i].Name) < strings.ToLower(s.Players[j].Name)
		}
		return s.Players[i].Score > s.Players[j].Score
	})

	return s
}

func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(data)
}

func handleState(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()
	writeJSON(w, stateLocked())
}

func handleJoin(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.URL.Query().Get("name"))

	if len([]rune(name)) > 15 {
		name = string([]rune(name)[:15])
	}

	if name == "" {
		http.Error(w, `{"error":"Pseudo obligatoire."}`, 400)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	for existing := range players {
		if strings.EqualFold(existing, name) {
			writeJSON(w, map[string]string{
				"ok":   "true",
				"name": existing,
			})
			return
		}
	}

	if phase == "question" || phase == "reveal" {
		http.Error(w, `{"error":"Attends la prochaine partie pour rejoindre."}`, 409)
		return
	}

	players[name] = &Player{Name: name}

	writeJSON(w, map[string]string{
		"ok":   "true",
		"name": name,
	})
}

func handleAnswer(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	choice, err := strconv.Atoi(r.URL.Query().Get("choice"))

	if err != nil {
		http.Error(w, "Réponse invalide", 400)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	updatePhaseLocked()

	p, exists := players[name]

	if !exists || phase != "question" ||
		questionIdx < 0 ||
		choice < 0 ||
		choice >= len(questions[questionIdx].Options) ||
		p.Choice != nil {

		http.Error(w, "Réponse impossible ou déjà envoyée", 400)
		return
	}

	p.Choice = &choice
	p.AnsweredAt = time.Now().UnixNano()

	answered := 0

	for _, player := range players {
		if player.Choice != nil {
			answered++
		}
	}

	if answered == len(players) {
		settleQuestionLocked()
	}

	writeJSON(w, map[string]bool{"ok": true})
}

func handleNext(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	updatePhaseLocked()

	if questionIdx+1 >= len(questions) {
		phase = "finished"
		deadline = time.Time{}
		revealUntil = time.Time{}
		writeJSON(w, map[string]bool{"ok": true})
		return
	}

	questionIdx++

	for _, p := range players {
		p.Choice = nil
		p.AnsweredAt = 0
		p.LastCorrect = false
		p.LastPoints = 0
	}

	phase = "question"
	deadline = time.Now().Add(questionDuration)
	revealUntil = time.Time{}

	writeJSON(w, map[string]bool{"ok": true})
}

func handleReveal(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	updatePhaseLocked()

	if phase == "question" {
		settleQuestionLocked()
	}

	writeJSON(w, map[string]bool{"ok": true})
}

// Affiche immédiatement le classement final à tous les joueurs.
func handleLeaderboard(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	updatePhaseLocked()

	// Comptabilise les bonnes réponses déjà reçues pendant la question.
	if phase == "question" {
		settleQuestionLocked()
	}

	phase = "finished"
	deadline = time.Time{}
	revealUntil = time.Time{}

	writeJSON(w, map[string]bool{"ok": true})
}

func handleReset(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	players = map[string]*Player{}
	phase = "waiting"
	questionIdx = -1
	deadline = time.Time{}
	revealUntil = time.Time{}

	writeJSON(w, map[string]bool{"ok": true})
}

func localIPs() []string {
	var result []string

	ifaces, _ := net.Interfaces()

	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 ||
			iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, _ := iface.Addrs()

		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok && ipnet.IP.To4() != nil {
				ip := ipnet.IP.To4()

				if ip[0] != 169 || ip[1] != 254 {
					result = append(result, ip.String())
				}
			}
		}
	}

	return result
}

func main() {
	http.Handle("/", http.FileServer(http.Dir("./public")))

	http.HandleFunc("/api/state", handleState)
	http.HandleFunc("/api/join", handleJoin)
	http.HandleFunc("/api/answer", handleAnswer)

	http.HandleFunc("/api/admin/next", handleNext)
	http.HandleFunc("/api/admin/reveal", handleReveal)
	http.HandleFunc("/api/admin/leaderboard", handleLeaderboard)
	http.HandleFunc("/api/admin/reset", handleReset)

	port := "8080"

	fmt.Println("===================================")
	fmt.Printf("ADMIN : http://localhost:%s/admin.html\n", port)
	fmt.Printf("JOUEURS : http://localhost:%s\n", port)

	for _, ip := range localIPs() {
		fmt.Printf("RÉSEAU : http://%s:%s\n", ip, port)
	}

	fmt.Println("===================================")

	log.Fatal(http.ListenAndServe("0.0.0.0:"+port, nil))
}