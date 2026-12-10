# DataDex

DataDex est une application web écrite en Go pour explorer des dinosaures, des périodes géologiques et des sites de fouilles. Les données sont récupérées depuis l’API DinoFYI.

## Fonctionnalités

- Page d’accueil avec accès aux différentes rubriques.
- Consultation et recherche de dinosaures, de périodes et de sites.
- Ajout et retrait de dinosaures dans les favoris.
- Page dédiée aux favoris.

Les favoris sont enregistrés dans `favoris.json` sur le serveur. Ils sont donc partagés entre les visiteurs de cette instance.

## Prérequis

- Go 1.27.1 ou une version compatible avec `go.mod`.
- Une connexion Internet pour contacter l’API DinoFYI.

Aucune dépendance Go externe n’est nécessaire.

## Lancer l’application

Depuis la racine du dépôt :

```powershell
go run ./main
```

Le serveur écoute sur le port `6001`. Ouvrez ensuite [http://localhost:6001](http://localhost:6001).

Lancez les tests avec :

```powershell
go test ./...
```

## Configuration de l’API

Par défaut, DataDex utilise `https://dinofyi.com/api/v1`. Pour utiliser une autre URL de base, définissez `API_URL` avant de lancer l’application. La valeur ne doit pas se terminer par `/`.

Une clé API peut être fournie avec la variable `API_KEY`; elle est envoyée à l’API comme jeton Bearer. Ces deux variables sont facultatives.

Exemple PowerShell :

```powershell
$env:API_URL = "https://dinofyi.com/api/v1"
$env:API_KEY = "votre-cle-api"
go run ./main
```

Ne publiez pas une vraie clé API dans le dépôt.

## Pages

| Adresse | Contenu |
| --- | --- |
| `/` | Accueil |
| `/dinosaurs` | Dinosaures et recherche (`?q=...`) |
| `/periods` | Périodes et recherche (`?q=...`) |
| `/sites` | Sites de fouilles et recherche (`?q=...`) |
| `/favoris` | Dinosaures enregistrés |

## Organisation du projet

- `main/main.go` : création du serveur HTTP et déclaration des routes.
- `handlers.go` : handlers, appels à l’API et rendu des pages.
- `fav.go` : lecture et mise à jour du fichier de favoris.
- `api/` : modèles et accès aux données de l’API.
- `page/` : templates HTML, feuille de style et image de fond.
