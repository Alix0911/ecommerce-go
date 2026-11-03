# ecommerce-go

API e-commerce en Go (`net/http` + `database/sql`) avec une base PostgreSQL dans Docker.

## Lancer avec Docker

```sh
docker compose up --build
```

- `db` : PostgreSQL 17 (port 5432, données dans le volume `pgdata`)
- `seed` : crée les comptes et produits de démo (idempotent), puis s'arrête
- `api` : serveur HTTP sur http://localhost:8080

Comptes de démo :

| Rôle   | Email           | Mot de passe |
|--------|-----------------|--------------|
| admin  | admin@shop.fr   | admin1234    |
| client | client@shop.fr  | client1234   |

Repartir d'une base vide : `docker compose down -v`.

## Développer en local (sans conteneuriser l'API)

```sh
docker compose up -d db
go run ./cmd/seed
go run ./cmd/server
```

Variables d'environnement :

| Variable       | Défaut                                                     |
|----------------|------------------------------------------------------------|
| `DATABASE_URL` | `postgres://shop:shop@localhost:5432/shop?sslmode=disable` |
| `PORT`         | `8080`                                                     |
