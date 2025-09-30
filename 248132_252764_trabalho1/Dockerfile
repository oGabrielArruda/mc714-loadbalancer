# Dockerfile para Load Balancer Simulator
FROM golang:1.25.1-alpine AS builder

# Instala dependências básicas
RUN apk add --no-cache git

# Define diretório de trabalho
WORKDIR /app

# Copia arquivos Go
COPY go.mod go.sum ./
RUN go mod download

# Copia código fonte
COPY . .

# Compila a aplicação
RUN go build -o loadbalancer ./cmd/app

# Stage final - imagem mínima
FROM alpine:latest

# Instala dependências mínimas
RUN apk add --no-cache ca-certificates

# Define diretório de trabalho
WORKDIR /app

# Copia o binário compilado
COPY --from=builder /app/loadbalancer .

# Cria diretório para dados
RUN mkdir -p data

# Expõe volume para dados
VOLUME ["/app/data"]

# Comando padrão
CMD ["./loadbalancer"]
