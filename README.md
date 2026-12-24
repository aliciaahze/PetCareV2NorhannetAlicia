# PETCARE V2

PETCARE est un projet étudiant DataDex (Ynov) dédié au bien-être des chiens. Son objectif est d'aider les propriétaires à comprendre leur animal, à s'informer et à mieux organiser son quotidien.

## Périmètre

- Comprendre son chien : collection de races, fiches individuelles et besoins spécifiques.
- Prévention : guides documentés sur les aliments dangereux et les risques du quotidien.
- Alimentation, santé et suivi personnel : extensions prévues après le socle obligatoire.

## Contraintes DataDex

Go, HTML et CSS uniquement ; bibliothèque standard Go. Recherche sur deux propriétés au minimum, trois filtres cumulables, pagination réglable, favoris persistants dans un seul fichier JSON côté serveur, gestion des erreurs, navigation commune, README et FAQ de retour d'expérience.

## API utilisée pour le prototype

[Dog API v2](https://dogapi.dog/docs/api-v2), testée dans PowerShell ; test Postman et validation de l'encadrant à confirmer :

| Méthode | Endpoint | Utilisation prévue |
| --- | --- | --- |
| GET | /api/v2/breeds | Collection de races |
| GET | /api/v2/breeds/{id} | Détails d'une race |
| GET | /api/v2/groups | Groupes de races pour les filtres |

Les critères de besoins et de santé devront être documentés séparément si l'API ne les renseigne pas. Aucun score arbitraire. Recherche, filtres et pagination réalisés en Go.

## Feuille de route

- [ ] Valider le thème et les endpoints.
- [x] Socle Go et accueil.
- [ ] Connexion API, collection et détails.
- [ ] Recherche, filtres, pagination.
- [ ] Favoris JSON.
- [ ] À propos, FAQ, pages d'erreur et tests.
- [ ] Prévention et autres fonctionnalités bonus.

## Installation et lancement

Prérequis : Go 1.22 ou version ultérieure et Git.

```powershell
git clone https://github.com/aliciaahze/PetCareV2.git
cd PetCareV2
go test ./...
go run .
```

Ouvrir http://localhost:8080. Le serveur doit être lancé depuis la racine du dépôt.

## Routes disponibles

| Route | Description |
| --- | --- |
| GET / | Accueil et présentation du site |
| GET /chiens | Catalogue, recherche, filtres et pagination réalisés côté Go |
| GET /chien?id=… | Détail d'une race par son identifiant Dog API |
| GET /static/… | Feuilles de style |
| Route inconnue | Page d'erreur 404 |

Le catalogue et les fiches sont accessibles depuis l'accueil. Les groupes sont traduits à partir de la classification Dog API ; descriptions et tempéraments sont encore dans la langue source. Les prédispositions de santé restent à documenter. La page Prévention est prévue dans une étape suivante. La photographie d'accueil provient d'Unsplash, comme dans la V1.

## Organisation Git

Une branche par fonctionnalité ; commits réguliers et descriptifs en français avec la convention Conventional Commits. Tester avant de fusionner dans main.

## Identité visuelle

Adaptation de l'identité visuelle de PETCARE V1 (projet d'Alicia et Norhann).
