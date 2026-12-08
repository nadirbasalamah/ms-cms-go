# ms-cms-go

Simplified CMS microservices app written in Go.

## How to Use

1. Clone this repository.

2. Copy the sample `.env` file.

```sh
cp .env.example .env
```

3. Fill the configuration in `.env` file.

4. Start the applications

- start auth service

```sh
go run ./auth/main.go
```

- start content service

```sh
go run ./content/main.go
```

- start gateway service

```sh
go run ./gateway/main.go
```

5. The application features are available through the API gateway. These are some request examples

- Register a new user

```sh
curl -X POST "http://localhost:8080/api/v1/auth/register" \
  -H "Content-Type: application/json" \
  -d '{"username":"testmail","email":"coba@mail.com","password":"!P4$w0rdisCool!"}'
```

- Create a new content

```sh
curl -X POST "http://localhost:8080/api/v1/contents" \
  -H "Authorization: Bearer token" \
  -H "Content-Type: application/json" \
  -d '{"title":"new post","content":"new post created"}'
```

## Notes for Docker Compose

The application can be started using docker compose. When using docker compose, ensure the application's hostname is changed to the service name that is defined in `docker-compose.yml`.

Start the application with docker compose

```sh
docker compose up -d
```

Stop the application

```sh
docker compose down
```
