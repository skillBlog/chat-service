# chat-service

gRPC-сервис с двумя API: управление пользователями и чатами.  
Сейчас реализована холостая логика — входные данные пишутся в лог, ответы заглушечные.

## API

**UserService** (`api/proto/user/v1/user.proto`)

| Метод | Описание |
|-------|----------|
| `Create` | Создание пользователя (name, email, password, role) |
| `Get` | Получение пользователя по id |
| `Update` | Обновление name/email по id |
| `Delete` | Удаление пользователя по id |

**ChatService** (`api/proto/chat/v1/chat.proto`)

| Метод | Описание |
|-------|----------|
| `Create` | Создание чата по списку usernames |
| `Delete` | Удаление чата по id |
| `SendMessage` | Отправка сообщения (from, text, timestamp) |

## Структура

```
api/proto/          — proto-контракты
gen/                — сгенерированный Go-код
internal/handler/   — реализация gRPC-методов
cmd/server/         — точка входа
```

## Запуск

Требуется Go 1.25+.

```bash
go mod download
go run ./cmd/server
```

Сервер слушает порт **50051**.

Сборка бинарника:

```bash
go build -o bin/server ./cmd/server
```

## Генерация из proto

Нужна только при изменении `.proto`-файлов. Плагины:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

Генерация (через Makefile):

```bash
make generate
```

Или вручную с локальным `tools/protoc`:

```bash
protoc -I api/proto -I tools/protoc/include \
  --go_out=gen --go_opt=paths=source_relative \
  --go-grpc_out=gen --go-grpc_opt=paths=source_relative \
  api/proto/user/v1/user.proto \
  api/proto/chat/v1/chat.proto
```
