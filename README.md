# mdserve

Un petit serveur web local qui affiche joliment les fichiers Markdown d'un dossier.
Les styles, les scripts et Mermaid sont embarqués dans le binaire : il suffit de le lancer.

> [!IMPORTANT]
> **Ce projet a été écrit par un LLM** (grand modèle de langage) : le code Go, le
> JavaScript, les styles et la documentation (2026), à la demande de Guillaume
> Delhumeau.

## Installation

Il faut [Go](https://go.dev/) 1.25.3 ou plus récent.

```bash
git clone https://github.com/gdelhumeau/mdserve.git
cd mdserve
go build
```

## Utilisation

```bash
./mdserve                      # le dossier courant
./mdserve ~/notes              # un autre dossier
./mdserve -port 9000 ~/notes   # un autre port
./mdserve -open=false          # sans ouvrir le navigateur
```

Le serveur écoute sur `http://127.0.0.1:8765/`, et prend le port libre suivant si celui-ci est occupé.
`Ctrl+C` l'arrête.

## Fonctions

- Liste des fichiers `.md` et `.markdown`, sous-dossiers compris, avec un filtre (raccourci `/`)
- Sommaire de la page à partir de trois titres
- Markdown façon GitHub (tableaux, cases à cocher…) et notes de bas de page
- Encadrés façon Obsidian / GitHub (`> [!info] Titre`)
- Diagrammes [Mermaid](https://mermaid.js.org/)
- Rechargement automatique quand un fichier change
- Thème clair ou sombre selon le système, mise en page adaptée au mobile

## Limites et sécurité

- Le serveur n'écoute que sur la machine locale et n'a pas d'authentification.
- Le HTML contenu dans les fichiers Markdown est interprété tel quel, scripts compris :
  ne l'utilisez que sur des fichiers de confiance.
- Les fichiers et dossiers cachés ne sont pas servis. Les dossiers `node_modules` et `Library`
  n'apparaissent pas dans la liste.
- L'exploration s'arrête à une profondeur limitée de sous-dossiers et à 5 000 fichiers.

## Licence

[MIT](LICENSE). Le fichier `static/mermaid.min.js` est [Mermaid](https://github.com/mermaid-js/mermaid)
11.4.1, sous sa propre [licence MIT](THIRD_PARTY_LICENSES.md).
