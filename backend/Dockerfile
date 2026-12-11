# syntax=docker/dockerfile:1

# --- build ---
FROM golang:1.27 AS build
WORKDIR /src

# Dependencias primero: esta capa se cachea mientras go.mod/go.sum no cambien.
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
# Binario estático (sin cgo) para correr en distroless/static.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

# --- runtime ---
# distroless/static: sin shell ni gestor de paquetes. Trae certificados CA
# (para hablar HTTPS con el BCRA) y corre como usuario sin privilegios.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/api /api
ENV APP_ENV=production PORT=8080
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/api"]
