const express = require("express");
const path = require("path");

const app = express();
const PORT = process.env.PORT || 8080;
const QUESTION_DURATION = 30;
const REVEAL_DURATION = 4;

// Barème dégressif selon l'ordre d'arrivée des bonnes réponses (10 pts min ensuite)
const POINTS_SCALE = new Array(100, 80, 60, 40, 20, 10);

app.use(express.json());
app.use(express.static(path.join(__dirname, "public")));

const QUESTIONS = new Array(
  {
    question: "Dans Pokémon Émeraude, quel duo de Pokémon légendaires oppose la terre et la mer ?",
    options: new Array("Kyogre et Groudon", "Latios et Latias", "Dialga et Palkia", "Reshiram et Zekrom"),
    correctIndex: 0,
    explanation: "Kyogre représente les océans et Groudon les continents."
  },
  {
    question: "Dans League of Legends, quel champion est surnommé « le Roi des rivières » ?",
    options: new Array("Fizz", "Tahm Kench", "Nami", "Nautilus"),
    correctIndex: 1,
    explanation: "Tahm Kench est connu sous le titre de Roi des rivières."
  },
  {
    question: "Quelle capacité de Pokémon permet généralement d'éviter les attaques de type Sol ?",
    options: new Array("Lévitation", "Intimidation", "Pression", "Synchro"),
    correctIndex: 0,
    explanation: "Lévitation rend normalement le Pokémon immunisé aux attaques de type Sol."
  },
  {
    question: "Quel est le nom de la région principale de Pokémon Noir et Blanc ?",
    options: new Array("Sinnoh", "Kalos", "Unys", "Alola"),
    correctIndex: 2,
    explanation: "Pokémon Noir et Blanc se déroulent dans la région d'Unys."
  },
  {
    question: "Dans LoL, quel est le nom de la compétence ultime de Yasuo ?",
    options: new Array("Tempête d'acier", "Dernier souffle", "Lame du vagabond", "Mur de vent"),
    correctIndex: 1,
    explanation: "L'ultime de Yasuo s'appelle Dernier souffle."
  },
  {
    question: "Quel Pokémon évolue en Nostenfer ?",
    options: new Array("Nosferapti", "Nosferalto", "Poissirène", "Aspicot"),
    correctIndex: 1,
    explanation: "Nosferalto évolue en Nostenfer lorsqu'il gagne un niveau avec une forte amitié."
  },
  {
    question: "Quel champion de LoL utilise des cartes et peut lancer une carte dorée pour étourdir ?",
    options: new Array("Azir", "Twisted Fate", "Jhin", "Ryze"),
    correctIndex: 1,
    explanation: "La carte dorée de Twisted Fate, issue de Pick a Card, étourdit la cible."
  },
  {
    question: "Quel type est super efficace contre le type Dragon dans les jeux Pokémon classiques ?",
    options: new Array("Eau", "Insecte", "Fée", "Électrik"),
    correctIndex: 2,
    explanation: "Le type Fée est super efficace contre le type Dragon."
  },
  {
    question: "Dans LoL, quelle région est associée à Demacia ?",
    options: new Array("Runeterra", "C'est un royaume de Runeterra", "Le Néant", "Ionia uniquement"),
    correctIndex: 1,
    explanation: "Demacia est un royaume de Runeterra, pas une région extérieure à cet univers."
  },
  {
    question: "Quel Pokémon possède les capacités spéciales Multiécaille et peut être de type Dragon/Vol ?",
    options: new Array("Dracolosse", "Drattak", "Carchacrok", "Altaria"),
    correctIndex: 0,
    explanation: "Dracolosse peut avoir Multiécaille comme talent caché."
  },
  {
    question: "Quel champion de LoL peut se transformer en dragon grâce à son ultime ?",
    options: new Array("Shyvana", "Aurelion Sol", "Kennen", "Gnar"),
    correctIndex: 0,
    explanation: "L'ultime de Shyvana lui permet de prendre sa forme de dragon."
  },
  {
    question: "Dans Pokémon, quelle statistique détermine principalement l'ordre d'action lorsque les priorités sont égales ?",
    options: new Array("Défense", "Attaque spéciale", "Vitesse", "Précision"),
    correctIndex: 2,
    explanation: "À priorité égale, le Pokémon le plus rapide agit généralement en premier."
  },
  {
    question: "Quel champion de LoL est connu pour sa compétence « Conflagration » ?",
    options: new Array("Brand", "Viktor", "Annie", "Malzahar"),
    correctIndex: 0,
    explanation: "Conflagration est une compétence de Brand."
  },
  {
    question: "Quel objet permet de faire évoluer Évoli en Noctali dans les jeux principaux ?",
    options: new Array("Pierre Nuit", "Pierre Lune", "Amitié élevée la nuit", "Échange avec un Pokémon Spectre"),
    correctIndex: 2,
    explanation: "Évoli évolue en Noctali avec une forte amitié lorsqu'il gagne un niveau la nuit."
  },
  {
    question: "Dans LoL, quel est le nom du dragon qui donne un bonus permanent d'âme après quatre dragons élémentaires d'équipe ?",
    options: new Array("Dragon ancestral", "Âme du dragon", "Héraut de la Faille", "Baron Nashor"),
    correctIndex: 1,
    explanation: "Une équipe qui obtient quatre dragons élémentaires reçoit l'Âme du dragon."
  },
  {
    question: "Quel Pokémon est le numéro 001 du Pokédex national ?",
    options: new Array("Salamèche", "Bulbizarre", "Carapuce", "Pikachu"),
    correctIndex: 1,
    explanation: "Bulbizarre est le premier Pokémon du Pokédex national."
  },
  {
    question: "Quel champion de LoL est lié à la mécanique des masques et aux quatre saisons dans son thème ?",
    options: new Array("Kindred", "Jhin", "Aphelios", "Kayn"),
    correctIndex: 0,
    explanation: "Kindred représente la Mort à travers l'Agneau et le Loup."
  },
  {
    question: "Quel type Pokémon a été introduit dans la sixième génération pour rééquilibrer notamment le type Dragon ?",
    options: new Array("Acier", "Fée", "Ténèbres", "Glace"),
    correctIndex: 1,
    explanation: "Le type Fée a été introduit en sixième génération."
  },
  {
    question: "Quel champion de LoL pose des pièges en forme de fleurs de lotus avec Public captif ?",
    options: new Array("Caitlyn", "Jhin", "Teemo", "Shaco"),
    correctIndex: 1,
    explanation: "Jhin pose des pièges invisibles avec sa compétence Public captif."
  },
  {
    question: "Quel Pokémon légendaire est associé au temps dans la mythologie de Sinnoh ?",
    options: new Array("Palkia", "Giratina", "Dialga", "Arceus"),
    correctIndex: 2,
    explanation: "Dialga est associé au temps, tandis que Palkia est associé à l'espace."
  }
);

let players = new Array();
let phase = "waiting";
let questionIdx = -1;
let deadline = null;
let revealUntil = null;
let answered = new Set();

function publicState() {
  const q = QUESTIONS.at(questionIdx);
  const now = Date.now();
  let timeLeft = phase === "question" && deadline
    ? Math.max(0, Math.ceil((deadline - now) / 1000))
    : 0;

  return {
    phase,
    questionIdx: questionIdx + 1,
    total: QUESTIONS.length,
    timeLeft,
    question: q ? q.question : "",
    options: q ? q.options : new Array(),
    correctIndex: phase === "reveal" || phase === "finished" ? (q ? q.correctIndex : -1) : -1,
    explanation: phase === "reveal" || phase === "finished" ? (q ? q.explanation : "") : "",
    players: players
      .map(p => ({
        name: p.name,
        score: p.score,
        answered: answered.has(p.name),
        choice: p.choice,
        answeredAt: p.answeredAt,
        lastCorrect: p.lastCorrect,
        lastPoints: p.lastPoints || 0
      }))
      .sort((a, b) => b.score - a.score)
  };
}

function settleQuestion() {
  if (phase !== "question") return;
  const q = QUESTIONS.at(questionIdx);

  for (const p of players) {
    p.lastCorrect = false;
    p.lastPoints = 0;
  }

  const correctPlayers = players
    .filter(p => p.choice === q.correctIndex && p.answeredAt !== null)
    .sort((a, b) => a.answeredAt - b.answeredAt);

  correctPlayers.forEach((p, rank) => {
    const pts = rank < POINTS_SCALE.length ? POINTS_SCALE.at(rank) : 10;
    p.lastCorrect = true;
    p.lastPoints = pts;
    p.score += pts;
  });

  phase = "reveal";
  revealUntil = Date.now() + REVEAL_DURATION * 1000;
}

function startQuestion() {
  if (phase === "question") settleQuestion();
  if (questionIdx + 1 >= QUESTIONS.length) {
    phase = "finished";
    deadline = null;
    return;
  }
  questionIdx++;
  players.forEach(p => {
    p.choice = null;
    p.answeredAt = null;
    p.lastCorrect = false;
    p.lastPoints = 0;
  });
  answered = new Set();
  phase = "question";
  deadline = Date.now() + QUESTION_DURATION * 1000;
  revealUntil = null;
}

app.get("/api/state", (req, res) => {
  if (phase === "question" && deadline && Date.now() >= deadline) settleQuestion();
  if (phase === "reveal" && revealUntil && Date.now() >= revealUntil) {
    phase = "waiting";
    deadline = null;
    revealUntil = null;
  }
  res.json(publicState());
});

app.get("/api/join", (req, res) => {
  const name = String(req.query.name || "").trim().slice(0, 15);
  if (!name) return res.status(400).json({ error: "Pseudo obligatoire." });
  const existing = players.find(p => p.name.toLowerCase() === name.toLowerCase());
  if (!existing) {
    players.push({
      name,
      score: 0,
      choice: null,
      answeredAt: null,
      lastCorrect: false,
      lastPoints: 0
    });
  }
  res.json({ ok: true, name });
});

app.get("/api/answer", (req, res) => {
  if (phase !== "question") return res.status(400).json({ error: "Aucune question en cours." });
  const name = String(req.query.name || "").trim();
  const choice = Number(req.query.choice);

  const player = players.find(p => p.name.toLowerCase() === name.toLowerCase());
  if (!player) return res.status(404).json({ error: "Joueur introuvable." });
  if (answered.has(player.name)) return res.status(400).json({ error: "Déjà répondu." });

  player.choice = choice;
  player.answeredAt = Date.now();
  answered.add(player.name);

  if (answered.size >= players.length && players.length > 0) {
    settleQuestion();
  }

  res.json({ ok: true });
});

app.get("/api/next", (req, res) => {
  startQuestion();
  res.json({ ok: true, phase });
});

app.get("/api/reset", (req, res) => {
  players = new Array();
  phase = "waiting";
  questionIdx = -1;
  deadline = null;
  revealUntil = null;
  answered = new Set();
  res.json({ ok: true });
});

app.listen(PORT, () => {
  console.log("Serveur lancé :");
  console.log(`- Écran Joueur : http://localhost:${PORT}`);
  console.log(`- Écran Admin  : http://localhost:${PORT}/admin.html`);
});
