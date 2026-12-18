# ecommerce-go

Plateforme e-commerce en ligne de commande : une API HTTP en Go (`net/http` + `database/sql`,
PostgreSQL), un CLI client et un CLI admin (Charmbracelet), accessibles aussi par SSH.

## Lancer avec Docker

```sh
cp .env.example .env    # puis y mettre la clé Stripe de test (voir « Paiement »)
docker compose up --build -d
```

Sans `.env`, le projet se lance avec les valeurs de démo ; seul le paiement est désactivé.
Les variables sont décrites dans [`.env.example`](.env.example) et dans la section « Configuration ».

- `db` : PostgreSQL 17 (port 5432, joignable seulement depuis la machine ; données dans le volume `pgdata`)
- `seed` : crée les comptes et produits de démo (idempotent), puis s'arrête
- `api` : serveur HTTP sur http://localhost:8080 (routes sous `/api/…`, `/` renvoie 404)
- `ssh` : interfaces client (port 2222) et admin (port 2223) par SSH

Comptes de démo (mots de passe par défaut, modifiables avec `SEED_ADMIN_PASSWORD` et
`SEED_CLIENT_PASSWORD`) :

| Rôle   | Email           | Mot de passe |
|--------|-----------------|--------------|
| admin  | admin@shop.fr   | admin1234    |
| client | client@shop.fr  | client1234   |

Repartir d'une base vide : `docker compose down -v` (efface toutes les données).

## Utiliser l'application

Par SSH (rien à installer) :

```sh
ssh -p 2222 localhost   # client
ssh -p 2223 localhost   # admin
```

Ou avec les CLI terminal :

```sh
API_URL=http://localhost:8080 go run ./cmd/client
API_URL=http://localhost:8080 go run ./cmd/admin
```

Les emails (code de confirmation d'inscription, code de réinitialisation du mot de passe) ne sont
pas envoyés : ils sont écrits dans les logs de l'API.

```sh
docker compose logs api | grep EMAIL
```

## Paiement (Stripe, mode test)

Le paiement d'un panier passe par l'API Stripe en **mode test** : aucune vraie carte n'est débitée,
et les paiements apparaissent dans le tableau de bord Stripe (mode test).

1. Créer un compte sur https://dashboard.stripe.com, activer le « Mode test ».
2. Copier la clé secrète de test (`sk_test_…`) dans `.env` : `STRIPE_SECRET_KEY=sk_test_…`
3. Relancer : `docker compose up -d api`

Sans clé, l'application fonctionne mais le paiement est refusé. Une clé live (`sk_live_…`) est
refusée au démarrage.

Stripe interdit d'envoyer un numéro de carte depuis un serveur : le serveur vérifie la carte
saisie, puis la traduit vers le moyen de paiement de test Stripe correspondant. Seules ces
cartes sont acceptées (expiration future au format MM/AA, CVC de 3 chiffres au choix) :

| Carte                 | Résultat            |
|-----------------------|---------------------|
| `4242 4242 4242 4242` | acceptée (Visa)     |
| `5555 5555 5555 4444` | acceptée (Mastercard) |
| `4000 0000 0000 0002` | refusée             |
| `4000 0000 0000 9995` | fonds insuffisants  |

Le numéro complet et le CVC ne sont jamais stockés : la commande garde les 4 derniers chiffres
et l'identifiant du paiement Stripe (`pi_…`).

**Paiement sans commande.** Si un paiement est encaissé mais que la commande n'a pas pu être
créée (base en panne, réponse de Stripe trop lente), il est remboursé automatiquement :
le serveur liste ses paiements Stripe de plus de `REFUND_AFTER` (24 h par défaut) et de moins
de 7 jours, et rembourse ceux qu'aucune commande ne référence. La vérification a lieu au
démarrage puis 24 fois par délai (toutes les heures pour 24 h). Seuls les paiements marqués
`metadata[source]=ecommerce-go` sont concernés : les autres projets du compte Stripe ne sont
jamais touchés. Les remboursements apparaissent dans `docker compose logs api` et dans Stripe.

Pour le montrer en direct :

1. Dans `.env`, `REFUND_AFTER=2m`, puis `docker compose up -d api`.
2. Côté client, payer un panier (carte `4242 4242 4242 4242`).
3. Côté admin, menu « Commandes » : sélectionner la commande, `x`, puis `o` pour la supprimer.
4. Environ 2 minutes après le paiement : `docker compose logs api | grep remboursé`, et le
   paiement apparaît remboursé dans Stripe. Remettre ensuite `REFUND_AFTER=24h`.

> Vider la base (`docker compose down -v`) rend orphelins tous les paiements des 7 derniers
> jours : ils seront remboursés au délai `REFUND_AFTER`.

**Annulation par un admin.** Passer une commande payée par carte au statut « annulé » la
rembourse immédiatement chez Stripe (le formulaire l'annonce). Si le remboursement échoue, la
commande n'est pas annulée. Une commande remboursée affiche « remboursée » et son statut ne peut
plus changer. Une commande créée par un admin, sans paiement, s'annule sans remboursement.

## Configuration

Fichier `.env`, lu par `docker compose` (modèle : [`.env.example`](.env.example)) :

| Variable                | Défaut       | Rôle                                                                  |
|-------------------------|--------------|-----------------------------------------------------------------------|
| `POSTGRES_USER`         | `shop`       | utilisateur de la base                                                |
| `POSTGRES_PASSWORD`     | `shop`       | mot de passe de la base (lettres et chiffres)                         |
| `POSTGRES_DB`           | `shop`       | nom de la base                                                        |
| `SEED_ADMIN_PASSWORD`   | `admin1234`  | mot de passe de admin@shop.fr à sa création                           |
| `SEED_CLIENT_PASSWORD`  | `client1234` | mot de passe de client@shop.fr à sa création                          |
| `STRIPE_SECRET_KEY`     | vide         | clé Stripe de test ; vide = paiement désactivé                        |
| `REFUND_AFTER`          | `24h`        | délai avant remboursement d'un paiement sans commande (1m minimum)    |

> **Piège : les identifiants Postgres ne sont lus qu'à la création de la base.** Les changer
> sur une base existante donne « password authentication failed for user ». Il faut alors
> `docker compose down -v`, qui efface toutes les données. De même, les mots de passe du seed
> ne s'appliquent qu'aux comptes pas encore créés.

## Développer en local (sans conteneuriser l'API)

Les programmes Go ne lisent pas `.env` : hors Docker, on passe les variables à la commande.

```sh
docker compose up -d db
go run ./cmd/seed
STRIPE_SECRET_KEY=sk_test_… go run ./cmd/server
go test ./...
```

| Variable            | Utilisée par       | Défaut                                                     |
|---------------------|--------------------|------------------------------------------------------------|
| `DATABASE_URL`      | server, seed       | `postgres://shop:shop@localhost:5432/shop?sslmode=disable` |
| `PORT`              | server             | `8080`                                                     |
| `STRIPE_SECRET_KEY` | server             | vide : paiement désactivé                                  |
| `REFUND_AFTER`      | server             | `24h`                                                      |
| `SEED_ADMIN_PASSWORD`, `SEED_CLIENT_PASSWORD` | seed | `admin1234`, `client1234`                         |
| `API_URL`           | client, admin, ssh | `http://localhost:8080`                                    |
| `SSH_CLIENT_PORT`   | ssh                | `2222`                                                     |
| `SSH_ADMIN_PORT`    | ssh                | `2223`                                                     |
| `SSH_HOST_KEY`      | ssh                | `ssh_host_key` (créée au premier lancement)                |

## Déploiement sur un VPS

Sur un serveur Linux avec Docker installé :

```sh
git clone <dépôt> ecommerce-go && cd ecommerce-go
cp .env.example .env && nano .env
docker compose up --build -d
```

Dans `.env`, **avant le premier lancement** (ces valeurs ne sont lues qu'à la création) :
un vrai `POSTGRES_PASSWORD`, des `SEED_ADMIN_PASSWORD` et `SEED_CLIENT_PASSWORD` différents de
ceux du README (sinon n'importe qui peut se connecter en admin), et la clé Stripe de test.

Ouvrir dans le pare-feu les ports **2222** et **2223** (SSH de l'application) et **8080** (API,
pour les CLI terminal lancés depuis un autre poste). Le port 22 reste celui du SSH d'administration
du serveur ; PostgreSQL n'est pas exposé.

```sh
ssh -p 2222 <ip-du-serveur>                         # client
ssh -p 2223 <ip-du-serveur>                         # admin
API_URL=http://<ip-du-serveur>:8080 go run ./cmd/client
```

La clé d'hôte SSH est gardée dans le volume `sshkey` : elle ne change pas entre deux
redémarrages, donc pas d'avertissement « host key changed » côté utilisateurs.
