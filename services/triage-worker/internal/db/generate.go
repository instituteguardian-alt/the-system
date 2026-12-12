package db

//go:generate go run mirror_migrations.go
services/triage-worker/Dockerfile

dockerfile
FROM golang:1.23 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/triage-worker ./cmd/worker

FROM gcr.io/distroless/static:nonroot
WORKDIR /
COPY --from=build /out/triage-worker /triage-worker
USER nonroot:nonroot
EXPOSE 8081
ENTRYPOINT ["/triage-worker"]
services/ingestion-api/Dockerfile

dockerfile
FROM golang:1.23 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/ingestion-api ./cmd/api

FROM gcr.io/distroless/static:nonroot
WORKDIR /
COPY --from=build /out/ingestion-api /ingestion-api
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/ingestion-api"]
