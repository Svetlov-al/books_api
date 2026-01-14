# Books API

REST API для управления книгами на Go с использованием MongoDB.

## Описание

Books API предоставляет CRUD операции для управления книгами. API использует Basic Authentication и поддерживает операции создания, чтения, обновления и удаления книг.

## Технологии

- **Go 1.25.5** - язык программирования
- **MongoDB** - база данных
- **Chi** - HTTP роутер
- **Cleanenv** - загрузка конфигурации
- **in-memory-cache** - in-memory кеширование

## Кеширование

Используется in-memory кеш для ускорения чтения:

- **GET `/book/{id}`**: кешируется книга по ключу `book:{id}`, TTL 5 минут
- **GET `/book`**: кешируется список по ключу `books:all`, TTL 5 минут

Инвалидация кеша:

- **POST `/book`**: удаляется `books:all` (и `book:{id}` если ID известен)
- **PUT `/book/{id}`**: удаляются `book:{id}` и `books:all`
- **DELETE `/book/{id}`**: удаляются `book:{id}` и `books:all`

## Структура проекта

```
books-api/
├── cmd/
│   └── books/          # Точка входа приложения
├── config/             # Конфигурационные файлы
├── internal/
│   ├── config/         # Загрузка конфигурации
│   ├── http-server/    # HTTP сервер и handlers
│   ├── models/         # Модели данных
│   └── storage/        # Слой работы с БД
├── pkg/
│   └── logger/         # Логирование
└── go.mod
```

## Требования

- Go 1.25.5 или выше
- MongoDB 7 или выше
- Docker и Docker Compose (опционально)

## Установка

### Локальная установка

1. Клонируйте репозиторий:

```bash
git clone <repository-url>
cd books-api
```

2. Установите зависимости:

```bash
make deps
# или
go mod download
```

3. Установите линтер (опционально):

```bash
make lint-install
# или
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

4. Настройте конфигурацию:
   Создайте файл `config/config.yaml` на основе `config/config.yaml.example` (если есть) или используйте существующий.

5. Запустите MongoDB:

```bash
docker run -d -p 27017:27017 --name mongodb mongo:7
```

6. Запустите приложение:

```bash
make run
# или
go run ./cmd/books
```

### Docker

1. Для Docker используйте конфигурацию с правильным URL MongoDB:

   - Используйте `config/config.docker.yaml` или обновите `config/config.yaml` с URL `mongodb://mongodb:27017`

2. Соберите и запустите контейнеры:

```bash
make docker
# или
docker-compose up -d
```

3. Проверьте логи:

```bash
make docker-logs
# или
docker-compose logs -f
```

Примечание: В Docker Compose MongoDB доступен по имени сервиса `mongodb`, поэтому URL должен быть `mongodb://mongodb:27017`.

## Конфигурация

Конфигурация загружается из файла `config/config.yaml`:

```yaml
env: "local"
storage:
  mongodb:
    url: "mongodb://localhost:27017"
    database: "books"
    collection: "books-collection"

http_server:
  user: "admin"
  password: "admin"
  address: "0.0.0.0:8082"
  timeout: 10
  idle_timeout: 60
```

## API Endpoints

Все endpoints требуют Basic Authentication.

### Создать книгу

```http
POST /book
Content-Type: application/json
Authorization: Basic <base64(user:password)>

{
  "title": "Название книги",
  "author": "Автор",
  "year": 2024
}
```

**Ответ:**

```json
{
  "book": {
    "id": "507f1f77bcf86cd799439011",
    "title": "Название книги",
    "author": "Автор",
    "year": 2024
  }
}
```

### Получить книгу

```http
GET /book/{id}
Authorization: Basic <base64(user:password)>
```

**Ответ:**

```json
{
  "book": {
    "id": "507f1f77bcf86cd799439011",
    "title": "Название книги",
    "author": "Автор",
    "year": 2024
  }
}
```

### Обновить книгу

```http
PUT /book/{id}
Content-Type: application/json
Authorization: Basic <base64(user:password)>

{
  "title": "Новое название",
  "author": "Новый автор",
  "year": 2025
}
```

**Ответ:**

```json
{
  "book": {
    "id": "507f1f77bcf86cd799439011",
    "title": "Новое название",
    "author": "Новый автор",
    "year": 2025
  }
}
```

### Удалить книгу

```http
DELETE /book/{id}
Authorization: Basic <base64(user:password)>
```

**Ответ:**

```json
{
  "message": "book deleted successfully"
}
```

## Коды ответов

- `200 OK` - успешный запрос
- `201 Created` - книга создана
- `400 Bad Request` - неверный запрос
- `401 Unauthorized` - требуется аутентификация
- `404 Not Found` - книга не найдена
- `409 Conflict` - книга уже существует
- `500 Internal Server Error` - внутренняя ошибка сервера

## Примеры использования

### cURL

Создать книгу:

```bash
curl -X POST http://localhost:8082/book \
  -u admin:admin \
  -H "Content-Type: application/json" \
  -d '{"title":"1984","author":"George Orwell","year":1949}'
```

Получить книгу:

```bash
curl -X GET http://localhost:8082/book/{id} \
  -u admin:admin
```

Обновить книгу:

```bash
curl -X PUT http://localhost:8082/book/{id} \
  -u admin:admin \
  -H "Content-Type: application/json" \
  -d '{"title":"1984","author":"George Orwell","year":1949}'
```

Удалить книгу:

```bash
curl -X DELETE http://localhost:8082/book/{id} \
  -u admin:admin
```

## Makefile команды

- `make build` - собрать приложение
- `make run` - собрать и запустить
- `make clean` - очистить артефакты
- `make fmt` - форматировать код
- `make lint` - проверить код линтером
- `make lint-install` - установить golangci-lint
- `make deps` - обновить зависимости
- `make docker` - собрать и запустить Docker контейнеры
- `make docker-up` - запустить контейнеры
- `make docker-down` - остановить контейнеры
- `make docker-logs` - показать логи
- `make docker-restart` - перезапустить контейнеры
- `make help` - показать справку

## Разработка

### Форматирование кода

```bash
make fmt
```

### Линтинг

```bash
make lint
```

Перед первым использованием установите линтер:

```bash
make lint-install
```

Линтер использует конфигурацию из `.golangci.yml`.

## Лицензия

MIT
