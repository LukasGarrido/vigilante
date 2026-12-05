# syntax=docker/dockerfile:1

# Desarrollo: Go, el CLI de Laravel y Air. El código se monta desde el host.
FROM golang:1.27-trixie AS dev

# El instalador descomprime un .tar.xz
RUN apt-get update \
 && apt-get install -y --no-install-recommends xz-utils \
 && rm -rf /var/lib/apt/lists/*
RUN curl -fsSL https://laravel.com/install.sh | sh
ENV PATH="/root/.laravel/bin:${PATH}"
RUN go install github.com/air-verse/air@v1.67.4

WORKDIR /app

# Producción: compilar el binario.
FROM golang:1.27-trixie AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/app . \
 && mkdir -p /out/storage/app/private /out/storage/app/public /out/storage/logs /out/storage/framework/sessions

# Producción: imagen final. public/ y storage/ van junto al binario.
FROM gcr.io/distroless/static-debian12:nonroot AS prod
WORKDIR /app
COPY --from=build /out/app ./app
COPY --from=build --chown=nonroot:nonroot /out/storage ./storage
COPY --from=build /app/public ./public
ENV APP_ENV=production APP_DEBUG=false SERVER_HOST=0.0.0.0 SERVER_PORT=8000
EXPOSE 8000
ENTRYPOINT ["/app/app"]
