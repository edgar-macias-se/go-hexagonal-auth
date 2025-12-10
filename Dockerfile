# --------------------------------------------------------
# ETAPA 1: BUILDER (El Taller)
# Usamos una imagen oficial de Go con Alpine (ligera)
# --------------------------------------------------------
FROM golang:1.23-alpine AS builder

# Establecemos el directorio de trabajo dentro del contenedor
WORKDIR /app

# Copiamos solo los archivos de dependencias primero
# Esto permite a Docker cachear las librerías si no han cambiado
COPY go.mod go.sum ./

# Descargamos las dependencias
RUN go mod download

# Ahora copiamos el resto del código fuente
COPY . .

# COMPILACIÓN (El paso clave)
# CGO_ENABLED=0: Desactiva dependencias de C. Crea un binario 100% estático.
# GOOS=linux: Compila para Linux (incluso si estás en Mac/Windows).
# -o auth-service: Nombre del ejecutable.
RUN CGO_ENABLED=0 GOOS=linux go build -o auth-service ./cmd/api

# --------------------------------------------------------
# ETAPA 2: RUNNER (La Tienda / Producción)
# Usamos "Distroless". Es una imagen de Google que NO TIENE nada.
# No tiene shell, no tiene rm, no tiene ls. Solo lo mínimo para ejecutar.
# ¡Es súper segura porque si un hacker entra, no tiene herramientas!
# --------------------------------------------------------
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /

# Copiamos SOLO el binario desde la etapa "builder"
COPY --from=builder /app/auth-service .

# Copiamos el .env (OJO: En prod real se usan variables de entorno del sistema, 
# pero para que te funcione Docker Compose local, lo copiamos).
COPY .env .

# Usamos un usuario que NO es root (Seguridad básica)
USER nonroot:nonroot

# Exponemos el puerto
EXPOSE 8080

# Comando para arrancar
ENTRYPOINT ["/auth-service"]
