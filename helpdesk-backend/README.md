# Help Desk Backend API

Sistema backend para gerenciamento de Help Desk de TI. 
Construído com Golang (Go), Gin Framework, GORM ORM, PostgreSQL e Docker.

## Funcionalidades e Regras de Negócio

* Autenticação via JWT (Expiração 24h)
* Criação de Senhas com hash BCRYPT (custo 12)
* Perfis de Acesso: `usuario` (comum) e `tecnico`.
* Usuário comum vê apenas seus próprios chamados. Técnico vê todos os chamados.
* Técnicos podem alterar o status ou assumir o chamado.
* Apenas o autor ou o técnico responsável podem enviar mensagens vinculadas a um chamado.
* Ao assumir chamado, o status muda automaticamente para `Em andamento`.
* Um chamado resolvido ou fechado não recebe novas mensagens.

## Como rodar com Docker

1. Crie o arquivo `.env` a partir do `.env.example` (se ainda não existir):
   ```bash
   cp .env.example .env
   ```
2. Inicialize o cluster com os containers de Banco de Dados e API via `docker-compose`:
   ```bash
   docker-compose up --build
   ```

A API estará rodando em `http://localhost:8080`.

## Como rodar localmente (Sem Docker)

1. Suba uma instância local do PostgreSQL.
2. Altere as credenciais no arquivo `.env` para a sua conexão local (Ex: `DB_HOST=localhost`).
3. Baixe as dependências:
   ```bash
   go mod tidy
   ```
4. Rode a aplicação:
   ```bash
   go run cmd/main.go
   ```

## Endpoints da API

### `[AUTH]` (Público)

* `POST /auth/register`
  * **Body**: `{ "nome": "Lucas", "email": "lucas@teste.com", "senha": "123", "tipo": "usuario" }`
  * **Retorno**: `{ "token": "...", "usuario": {...} }`
* `POST /auth/login`
  * **Body**: `{ "email": "lucas@teste.com", "senha": "123" }`
  * **Retorno**: `{ "token": "...", "usuario": {...} }`

### `[CHAMADOS]` (Header `Authorization: Bearer <TOKEN>`)

* `GET /chamados`
  * Parâmetros Opcionais (Query): `?status=Aberto&prioridade=Alta&categoria=Rede`
* `GET /chamados/:id`
  * Retorna o chamado e suas mensagens anexadas.
* `POST /chamados` (Apenas tipo `usuario`)
  * **Body**: `{ "titulo": "PC estragou", "descricao": "Não liga", "categoria": "Hardware", "prioridade": "Alta" }`
* `PUT /chamados/:id/status` (Apenas tipo `tecnico`)
  * **Body**: `{ "status": "Resolvido" }`
* `PUT /chamados/:id/assumir` (Apenas tipo `tecnico`)
  * Define o tecnico_id para o técnico atualizado e altera o status.

### `[MENSAGENS]` (Header `Authorization: Bearer <TOKEN>`)

* `GET /chamados/:id/mensagens`
* `POST /chamados/:id/mensagens`
  * **Body**: `{ "mensagem": "Pode me ajudar?" }`

## Padrão de Respostas

**Sucesso**:
```json
{
  "success": true,
  "data": { ... },
  "message": "mensagem descritiva de sucesso"
}
```

**Erro**:
```json
{
  "success": false,
  "error": "mensagem do erro técnico ou de violação de regra do negócio"
}
```
