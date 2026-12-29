# Dockerfile multistage para la API Template

# ETAPA 1: Compilación
FROM golang:1.27 AS builder

# En la carpeta /usr/src/app de Linux va el codigo fuente
WORKDIR /usr/src/app

# Primero copia go.mod y go.sum al WORKDIR, y si no cambia nada, no corre RUN go mod download. No copiamos todo de una, porque si cambiase una cosa aparte de las dependencias,
# se volvería a instalar todo porque se cancela la caché.
COPY go.mod go.sum ./
RUN go mod download

# Copiamos todo lo que queda
COPY . .

# Desactivamos CGO para obligar al compilador a usar implementaciones puras de Go, para que el archivo compilado no necesite ninguna librería externa del sistema operativo para correr.
# Compilamos el código fuente en /usr/local/bin/app, que es donde van las apps compiladas por el propio usuario en Linux
# La tag -v es verbose, es decir que muestra todos los paquetes que va compilando para que sepamos que está pasando
# La tag -o es output, que es la que nos permite especificar donde se va a guardar el  archivo ejecutable generado (sin esta y la ruta, se generaría donde se está parado)
RUN CGO_ENABLED=0 go build -v -o /usr/local/bin/app ./internal/cmd/main.go


# ETAPA 2: Imagen final
FROM alpine:latest

# Copiamos ÚNICAMENTE el binario compilado desde la etapa anterior, builder
COPY --from=builder /usr/local/bin/app /usr/local/bin/app

EXPOSE 8080
CMD ["app"]