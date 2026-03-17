# Stage 1 (builder): Construção do binário
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Inicializar cache de dependências
COPY go.mod go.sum ./
RUN go mod download

# Copiar os códigos para a build
COPY . .

# Fazendo a compilação garantindo build estático multiplataforma Linux
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/helpdesk-api ./cmd/main.go

# Stage 2 (runner): Imagem leve apenas com o binário minimalista
FROM alpine:latest

WORKDIR /app

# Copia o binário final
COPY --from=builder /app/helpdesk-api .

# Expõe a porta
EXPOSE 8080

CMD ["./helpdesk-api"]
