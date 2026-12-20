# link-shortener

## Local database

Install and start Docker, then create a `.env` file in the project root:

```dotenv
PORT=8000
DB_HOST=localhost
DB_PORT=5433
DB_NAME=link_shortener
DB_USER=link_user
DB_PASSWORD=choose-a-password
DB_SSLMODE=disable
```

Start PostgreSQL with `docker compose up -d`, then run the app with
`go run . serve`. The application runs on the host and connects to PostgreSQL
on port 5433; the PostgreSQL data is stored in the `postgres_data` volume.

The database, user, and password are initialized only when the volume is
first created. Changing them in `.env` later does not update an existing database.
