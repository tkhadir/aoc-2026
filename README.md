# Advent of Code 2026

## Résoudre une énigme avec Copilot

Le workflow manuel **Advent of Code with Copilot** télécharge l’énigme et
l’entrée personnelle AoC, demande à Copilot CLI de générer un solveur Go, puis
exécute ce solveur. La réponse est publiée dans le résumé du workflow. Le fichier
`main.go` généré est disponible comme artefact du run; il n’est pas commité dans
le dépôt. L’entrée personnelle reste dans un fichier séparé et n’est pas fournie
à Copilot.

Dans **Settings > Secrets and variables > Actions**, ajouter ces secrets:

- `AOC_SESSION`: valeur du cookie de session AoC (uniquement le jeton, sans
  `session=`). Elle est nécessaire pour télécharger l’entrée privée.
- `COPILOT_GITHUB_TOKEN`: PAT fine-grained avec la permission **Copilot
  Requests**, requis par Copilot CLI.

Lancer le workflow depuis l’onglet **Actions** avec **Run workflow**, puis
choisir l’année, le jour (1–25) et la partie (1 ou 2). La partie 2 doit être
débloquée sur Advent of Code. Le runner utilise un environnement éphémère et
n’accorde au jeton `GITHUB_TOKEN` que la permission `contents: read`.

L’outil Go peut être vérifié localement avec:

```sh
go test ./cmd/aoc-workflow
```
