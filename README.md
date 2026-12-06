# API de tarefas com Laravel Go

Um CRUD JSON de tarefas com título e estado de conclusão. O Laravel Go registra as rotas, executa a migração e consulta o SQLite. O banco fica no arquivo local `tasks.sqlite`.

## Rodar localmente

Use Go 1.27 ou superior. Na pasta do projeto, execute:

```sh
cp -n .env.example .env
go run ./cmd/api migrate
go run ./cmd/api serve --host=127.0.0.1 --port=8000
```

A primeira execução baixa as dependências. A migração cria a tabela `tasks`.

## Experimentar com curl

Em outro terminal, rode os comandos na ordem. Os exemplos usam o ID `1`, que é o da primeira tarefa em um banco novo.

```sh
api=http://127.0.0.1:8000/api/tasks

# Criar (201)
curl -i -X POST "$api" -H 'Content-Type: application/json' \
  -d '{"title":"Experimentar Laravel Go"}'

# Listar (200)
curl -i "$api"

# Buscar por ID (200)
curl -i "$api/1"

# Atualizar (200)
curl -i -X PUT "$api/1" -H 'Content-Type: application/json' \
  -d '{"title":"Experimentar Laravel Go","done":true}'

# Excluir (204)
curl -i -X DELETE "$api/1"
```

O título é obrigatório e aceita até 255 caracteres. O campo `done` assume `false` quando omitido. O `PUT` substitui os dois campos. Uma tarefa que não existe retorna `404`.

## Estrutura do projeto

```text
cmd/
└── api/                    Executável da aplicação
internal/
├── httpapi/                Rotas e handlers HTTP
├── tasks/                  Serviço, modelo e interface do repositório
├── taskstore/              Repositório SQLite
└── database/migrations/     Migrações do banco
```

O [ponto de entrada](cmd/api/main.go) conecta o repositório, o serviço e os handlers. O [Laravel Go adiciona o prefixo `/api` às rotas](internal/httpapi/routes.go).
