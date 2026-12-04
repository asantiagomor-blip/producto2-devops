#Etapa 1: Construir la aplicación Go
FROM golang:1.27-alpine AS builder

WORKDIR /src

COPY go.mod ./
COPY app/ ./app/

RUN go build -o servidor ./app

#Etapa 2: Preparar la imagen final
FROM alpine:latest

WORKDIR /app

COPY --from=builder /src/servidor ./servidor

EXPOSE 8080

CMD ["./servidor"]

