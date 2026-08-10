# Etapa 1: Construcción del frontend con pnpm
FROM node:20-alpine AS frontend-builder
WORKDIR /frontend

# Instalar pnpm globalmente
RUN npm install -g pnpm

# Copiar archivos de dependencias
COPY frontend/package*.json ./
COPY frontend/pnpm-lock.yaml ./

# Instalar dependencias con pnpm (usando frozen lockfile para consistencia)
RUN pnpm install --frozen-lockfile

# Copiar el resto del código fuente del frontend
COPY frontend/ .

# Compilar el frontend
RUN pnpm run build

# Etapa 2: Construcción del backend Go
FROM golang:1.26.5-alpine AS backend-builder
WORKDIR /app

# Copiar módulos del backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download

# Copiar el resto del código fuente del backend
COPY backend/ .

# Compilar binario estático
RUN go build -o biblioteca-app .

# Etapa 3: Imagen final
FROM alpine:latest
WORKDIR /root/

# Copiar el binario compilado
COPY --from=backend-builder /app/biblioteca-app .

# Copiar el frontend compilado a la carpeta ./static
COPY --from=frontend-builder /frontend/dist ./static

# Exponer puerto
EXPOSE 8080

# Ejecutar la aplicación
CMD ["./biblioteca-app"]