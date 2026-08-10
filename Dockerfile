# Etapa de construcción
FROM golang:1.26.5-alpine AS builder

WORKDIR /app

# Copiar módulos y descargar dependencias
COPY backend/go.mod backend/go.sum ./
RUN go mod download

# Copiar código fuente
COPY backend/ .

# Compilar binario estático
RUN go build -o biblioteca-app .

# Etapa final (imagen liviana)
FROM alpine:latest

WORKDIR /root/

# Copiar el binario compilado
COPY --from=builder /app/biblioteca-app .

# Exponer puerto
EXPOSE 8080

# Ejecutar
CMD ["./biblioteca-app"]
