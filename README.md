# Kahoot Go — Pokémon & League of Legends

## Prérequis
- Node.js 18 ou plus récent
- npm

## Installation
1. Décompresse le ZIP.
2. Ouvre un terminal dans le dossier `kahoot_go`.
3. Lance `npm install`.
4. Lance `npm start`.
5. Ouvre http://localhost:3000 pour les joueurs.
6. Ouvre http://localhost:3000/admin pour le panneau administrateur.

Pour jouer sur plusieurs appareils du même réseau Wi-Fi, remplace `localhost` par l'adresse IP locale de l'ordinateur qui lance le serveur.

## Sons
Les fichiers `Faux.mp3` et `Validation.mp3` sont facultatifs. Place tes propres fichiers audio portant exactement ces noms à la racine du projet. Sans eux, le quiz fonctionne quand même.

## Notes
- 20 questions difficiles mélangent Pokémon et League of Legends.
- Chaque bonne réponse rapporte 100 points.
- Le chrono est de 30 secondes.
- Le serveur utilise Express. Les fichiers Go ne sont pas nécessaires pour cette version.
- Le serveur garde les scores en mémoire : un redémarrage remet la partie à zéro.
