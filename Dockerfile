# Etapa 1: Build
FROM golang:1.22.2 AS builder

WORKDIR /app

# Copiar dependencias
COPY go.mod ./
# COPY go.sum ./   # Descomenta si tienes go.sum
RUN go mod download

# Copiar el resto del código
COPY . .

# Compilar binario estático (sin dependencia de glibc)
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o sms-consumer ./cmd/sms-consumer

# Etapa 2: Imagen final mínima
FROM gcr.io/distroless/base-debian12

WORKDIR /app
COPY --from=builder /app/sms-consumer .

# Ejecutar el binario
CMD ["./sms-consumer"]
