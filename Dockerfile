# --- Stage 1: build ---
FROM golang:1.22-alpine AS builder

WORKDIR /app
RUN apk add --no-cache ca-certificates upx

# Лучше кешировать зависимости
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходники
COPY . .

# Сборка статического бинарника
ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64
RUN go build -trimpath -ldflags="-s -w -buildid=" -o /out/app ./main.go \
 && upx -q /out/app

# --- Stage 2: runtime ---
FROM scratch

# Корневые сертификаты (нужны не всегда, но пусть будут)
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /out/app /app

ENTRYPOINT ["/app"]
