# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Description

<!-- Décris ici le projet : objectif, utilisateurs, contraintes, ce qu'il doit faire / ne pas faire. -->
<!-- Plus c'est précis, mieux Claude pourra t'aider. -->

**Nom du projet** : pycreate

**But** : Faciliter grandement l'initialisation de projet en Python, en proposant une interface CLI qui permet de choisir son framework ( Flask ... ), ses dépendances princiaples ( Ruff / Black, pandas pour les projets ) et proposer des packs de dépendances ( pack data pandas + streamlit + csv ... ), pack IA ( pytorch ... ), les installe via UV, puis créer un squellette d'un projet pour un evironement prêt à dev 

**Utilisateurs visés** : Développeurs Python de novice à confirmé

**Fonctionnalités principales** :
- CLI interactive (TUI) qui guide l'utilisateur via des prompts
- Choix d'un framework Python (Flask, FastAPI, Django, vanilla, ...)
- Choix de dépendances individuelles (Ruff, Black, pandas, ...)
- Packs préconfigurés (ex. `data` = pandas + streamlit + csv ; `ia` = pytorch + numpy ; etc.)
- Installation des dépendances via `uv`
- Génération de la structure projet : dossiers + fichiers de base (src/, tests/, README, etc.)
- Init Git + premier commit
- Config qualité (pyproject.toml avec ruff/black, hooks pre-commit)
- Génération Dockerfile + docker-compose adaptés au framework choisi

**Hors scope** :
- Pas de gestion de versions Python (laisser à `uv`)
- Pas de déploiement / CI/CD generation (pour l'instant)
- Pas d'édition de projets existants : pycreate ne fait que créer

**Contraintes techniques** :
- `uv` doit être disponible sur le système (le binaire l'invoque en sous-processus)
- `git` doit être disponible
- Un seul binaire distribuable (toutes les définitions de packs sont embarquées)

---

## Architecture

### Stack CLI

- **Cobra** : structure de commandes (`pycreate new <nom>`, `pycreate list`, etc.) et parsing flags.
- **Viper** : config si nécessaire (peu probable au début — à n'introduire que si une vraie config persistante apparaît).
- **Bubble Tea / Huh** (Charm) : prompts interactifs pour la TUI (sélection framework, deps, packs).
- **embed.FS** : les définitions de packs et templates de projet Python sont embarquées dans le binaire via `//go:embed`.

### Flux d'exécution

1. `pycreate new <nom>` → Cobra parse la commande.
2. Si flags suffisants → mode non-interactif. Sinon → prompts Huh interactifs.
3. Le moteur de génération lit les templates embarqués, les rend avec les choix utilisateur.
4. Création de l'arborescence sur disque.
5. Invocation de `uv` (sous-processus) pour init et installer les deps.
6. Invocation de `git init` + premier commit.
7. Résumé final affiché à l'utilisateur.

### Découpage des packages (`internal/`)

- `internal/cli` : commandes Cobra, parsing arguments.
- `internal/prompt` : prompts TUI (Huh), wrappers pour collecter les choix utilisateur.
- `internal/catalog` : chargement des packs/frameworks/deps depuis `embed.FS`, exposés comme types Go.
- `internal/generator` : moteur de rendu des templates + écriture disque.
- `internal/runner` : exécution de sous-processus (`uv`, `git`) avec gestion d'erreurs propre.
- `internal/project` : type central représentant un "projet à générer" (nom, framework, deps choisies, options).

### Fichiers embarqués

- `assets/packs/*.yaml` : définitions des packs (nom, description, liste de deps).
- `assets/frameworks/*.yaml` : définitions des frameworks (nom, deps de base, fichiers spécifiques).
- `assets/templates/` : templates de fichiers Python (main.py, README.md, pyproject.toml, Dockerfile, docker-compose.yml, .gitignore, ...).

### Sous-processus

Toute invocation de `uv` ou `git` passe par `internal/runner`. Pas de `exec.Command` éparpillé. Le runner :
- vérifie la présence du binaire avant exécution,
- capture stdout/stderr,
- retourne une erreur typée incluant la commande et la sortie.

---

## Stack

- Langage : Go (voir `go.mod` pour la version)
- Module : `github.com/LeroyM084/pycreate.git`
- Libs principales : `spf13/cobra`, `spf13/viper`, `charmbracelet/huh` (TUI), `charmbracelet/bubbletea` (si TUI avancée)
- Dépendances système requises au runtime : `uv`, `git`

## Commands

```bash
go build ./...           # compile tout
go run ./cmd/pycreate    # exécute le binaire principal (adapter au chemin réel)
go test ./...            # lance tous les tests
go test -run TestNom ./chemin/du/package   # un seul test
go test -race ./...      # détection de race conditions
go vet ./...             # analyse statique
gofmt -w .               # formate le code
go mod tidy              # nettoie / ajoute les dépendances
```

## Project Layout

Convention Go standard (https://github.com/golang-standards/project-layout) :

- `cmd/<nom>/main.go` : point d'entrée du binaire. Logique minimale, délègue à `internal/`.
- `internal/` : code privé au module, non importable depuis l'extérieur. C'est ici que va l'essentiel de la logique.
- `pkg/` : code public réutilisable. À n'introduire que si une autre application est censée l'importer. Sinon, rester dans `internal/`.
- `api/` : schémas (OpenAPI, proto, JSON Schema), si applicable.
- `test/` : fixtures et tests d'intégration. Les tests unitaires restent à côté du code (`foo_test.go`).

Pour un projet simple, un `main.go` racine suffit. Ne pas créer `cmd/internal/pkg` "au cas où".

## Go Best Practices

### Style et conventions

- `gofmt` non négociable. Pas de discussion sur le style.
- Nommage : `MixedCaps` (exporté) ou `mixedCaps` (privé), jamais `snake_case`.
- Nom de package = nom du dossier, court, en minuscules, sans underscore. Pas de `utils`, `common`, `helpers` — ces noms ne décrivent rien.
- Un fichier `doc.go` par package pour la doc de package si elle est longue.
- Commentaires de fonction exportée : commencent par le nom de la fonction.

### Erreurs

- Les erreurs sont des valeurs. Retourner `error` explicitement, pas de panic pour du contrôle de flux.
- Wrapper avec `fmt.Errorf("contexte: %w", err)` pour préserver la chaîne.
- Pas de `if err != nil { return nil }` qui avale l'erreur.
- `errors.Is` / `errors.As` pour comparer, jamais `==` sur l'erreur.

### Concurrence

- Goroutine = doit avoir une fin claire. Toujours répondre à la question "qui ferme cette goroutine ?".
- `context.Context` en premier paramètre des fonctions qui font I/O ou peuvent être annulées.
- Channels pour communiquer, mutex pour protéger un état. Pas l'inverse.
- `go test -race` sur tout code concurrent.

### Interfaces

- Définir les interfaces côté consommateur, pas côté producteur.
- Petites interfaces (1-3 méthodes). `io.Reader`, `io.Writer` sont les modèles.
- Pas d'interface "au cas où". On extrait une interface quand on a au moins deux implémentations ou un besoin de test.

### Tests

- Fichier `_test.go` à côté du code testé.
- Table-driven tests par défaut (`tests := []struct{...}`).
- `t.Run(name, func(t *testing.T){...})` pour des sous-tests nommés.
- Pas de framework externe tant que le `testing` standard suffit. Éventuellement `testify/require` si les assertions deviennent verbeuses.

## Dépendances

- **Garder le minimum.** La stdlib Go est large : `net/http`, `encoding/json`, `database/sql`, `log/slog` couvrent énormément de cas.
- Avant d'ajouter une dépendance : vérifier qu'elle est maintenue (commits récents), largement utilisée, et qu'elle apporte vraiment plus que 50 lignes de stdlib.
- `go mod tidy` après chaque ajout/retrait.
- Pas de `replace` dans `go.mod` sans raison documentée.
- Versions épinglées via `go.sum` — ne jamais le modifier à la main.

## DRY & KISS

- **KISS d'abord, DRY ensuite.** Trois lignes dupliquées valent mieux qu'une mauvaise abstraction.
- N'extraire une fonction que quand le besoin se répète vraiment, et que les cas partagent la même *raison de changer*. Sinon, on couple des choses qui n'ont rien à voir.
- Pas de générique prématuré. `any` / `interface{}` est un signal d'alarme : si on perd le typage, on perd l'intérêt de Go.
- Une fonction = une chose. Si le nom contient "And", c'est probablement deux fonctions.
- Préférer la composition à l'héritage simulé (embedding utilisé avec parcimonie).
- Pas de couche d'abstraction sans deuxième implémentation réelle.

## Ce qu'il ne faut PAS faire

- Pas de `init()` qui fait du travail non-trivial.
- Pas de variables globales mutables.
- Pas de `panic` dans du code de bibliothèque.
- Pas de `interface{}` quand un type concret suffit.
- Pas de structure de dossiers façon Java (`services/`, `controllers/`, `models/`) : organiser par domaine, pas par couche technique.
- Pas de génération de code, de mocks, de frameworks DI tant qu'aucun problème concret ne les justifie.
