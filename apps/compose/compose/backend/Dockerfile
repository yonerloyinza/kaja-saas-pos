FROM golang:1.22 AS builder

WORKDIR /app

# Copiar go.mod y go.sum primero (cache de capas)
COPY go.mod go.sum ./

# Descargar dependencias
RUN go mod download

# Copiar todo el código fuente
COPY . .

# Construir la aplicación estáticamente (sin dependencias de libc)
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o kaja-backend ./cmd/api/

# Etapa final: imagen ligera
FROM alpine:3.19

WORKDIR /root/

# Copiar el binario compilado
COPY --from=builder /app/kaja-backend .

# Exponer el puerto de la aplicación
EXPOSE 3000

# Comando por defecto
CMD ["./kaja-backend"]

# Metadata
LABEL org.opencontainers.image.source=https://github.com/kaja/saas-pos
LABEL org.containers.image.version=1.0.0
