# Advent of Code 2026

## Résoudre une énigme avec Copilot

Le workflow manuel **Advent of Code with Copilot** télécharge l’énigme et
l’entrée personnelle AoC, demande à Copilot CLI de générer un solveur Go avec
ses tests, puis exécute les tests et le solveur. La réponse est publiée dans le
résumé du workflow. Une PR est ensuite ouverte avec le code et les tests sous
`solutions/<année>/day-<jour>-part-<part>/` (jour sur deux chiffres, par
exemple `day-04-part-1`). Le code généré est aussi disponible comme artefact du
run. L’entrée personnelle reste dans un fichier séparé et n’est pas fournie à
Copilot.

Copilot invoque explicitement les skills du dépôt
`.github/skills/aoc-puzzle-solving` et `.github/skills/go-best-practices` pour
appliquer les conventions de résolution AoC et de qualité Go. Le workflow ne
fixe pas le modèle: Copilot CLI utilise le modèle disponible pour le compte.
Le workflow autorise Copilot CLI à écrire uniquement `main.go` et
`main_test.go` dans son répertoire de travail.

Dans **Settings > Secrets and variables > Actions**, ajouter ces secrets:

- `AOC_SESSION`: valeur du cookie de session AoC (uniquement le jeton, sans
  `session=`). Elle est nécessaire pour télécharger l’entrée privée.
- `COPILOT_GITHUB_TOKEN`: PAT fine-grained avec la permission **Copilot
  Requests**, requis par Copilot CLI. Il n’a pas besoin de droits d’écriture
  sur le dépôt.
- `PR_REVIEW_TOKEN`: PAT fine-grained d’un compte distinct de
  `github-actions[bot]`, disposant d’un accès en écriture au dépôt et de la
  permission **Pull requests: write**. Il sert à publier les reviews et à
  approuver la PR; le token `GITHUB_TOKEN` ne peut pas approuver la PR créée
  par le workflow.

Lancer le workflow depuis l’onglet **Actions** avec **Run workflow**, puis
choisir l’année, le jour (1–25) et la partie (1 ou 2). La partie 2 doit être
débloquée sur Advent of Code. Le runner utilise un environnement éphémère et
n’accorde au jeton `GITHUB_TOKEN` `contents: read` pendant la résolution. Un
job de publication reçoit les droits nécessaires pour créer la branche et la
PR. Un job de revue utilise une nouvelle session Copilot, publie des commentaires
de review, puis lance une session de correction limitée aux deux fichiers Go.
Si les tests Go initiaux échouent, Copilot tente aussi une correction ciblée
jusqu’à deux fois avant la publication. Pour la partie 2, le contexte fourni à
Copilot comprend aussi l’énoncé de la partie 1. Après une passe de correction de
revue, une nouvelle revue approuve la PR si aucun problème actionnable ne
subsiste; sinon, elle laisse les demandes de changement sur la PR et le workflow
échoue pour signaler le problème. Dans les paramètres Actions du dépôt,
autoriser les workflows à créer des pull requests et à pousser sur la branche
créée.

L’outil Go peut être vérifié localement avec:

```sh
go test ./cmd/aoc-workflow
```
