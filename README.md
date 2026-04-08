# Task Tracker API — Модуль периодичности задач

## Описание реализации

В проект добавлена возможность задавать настройки периодичности (recurrence) для задач.
При установке периодичности система автоматически вычисляет и сохраняет все конкретные даты
выполнения задачи в рамках указанного диапазона — так называемые *вхождения* (occurrences).

---

## Новые API endpoints

| Метод    | URL                              | Описание                                               |
|----------|----------------------------------|--------------------------------------------------------|
| `PUT`    | `/api/v1/tasks/{id}/recurrence`  | Создать или полностью заменить настройки периодичности |
| `GET`    | `/api/v1/tasks/{id}/recurrence`  | Получить текущие настройки периодичности               |
| `DELETE` | `/api/v1/tasks/{id}/recurrence`  | Удалить настройки (и все вхождения)                    |
| `GET`    | `/api/v1/tasks/{id}/occurrences` | Получить список дат выполнения задачи                  |

---

## Типы периодичности

### `daily` — ежедневно, каждые N дней

```json
{
  "type": "daily",
  "start_date": "2025-01-01",
  "end_date": "2025-01-31",
  "interval_days": 2
}
```
Задача будет запланирована на: 1 янв, 3 янв, 5 янв … 31 янв.

---

### `monthly` — на конкретные числа каждого месяца

```json
{
  "type": "monthly",
  "start_date": "2025-01-01",
  "end_date": "2025-03-31",
  "month_days": [1, 15, 28]
}
```
Задача создаётся на 1-е, 15-е и 28-е число каждого месяца в диапазоне.
Числа задаются от 1 до 30 (31-е исключено — см. допущения).

---

### `specific_dates` — на конкретные даты

```json
{
  "type": "specific_dates",
  "start_date": "2025-01-01",
  "end_date": "2025-12-31",
  "dates": ["2025-03-08", "2025-05-01", "2025-11-07"]
}
```
Задача создаётся только на указанные даты. Все даты должны попадать в `[start_date, end_date]`.

---

### `even_days` — чётные числа месяца

```json
{
  "type": "even_days",
  "start_date": "2025-02-01",
  "end_date": "2025-02-28"
}
```
Задача создаётся на 2, 4, 6 … числа в диапазоне.

---

### `odd_days` — нечётные числа месяца

```json
{
  "type": "odd_days",
  "start_date": "2025-02-01",
  "end_date": "2025-02-28"
}
```
Задача создаётся на 1, 3, 5 … числа в диапазоне.

---

## Пример полного сценария

```bash
# 1. Создать задачу
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{"title": "Ежедневный обзвон пациентов", "status": "new"}'
# → {"id": 1, ...}

# 2. Установить периодичность — каждый день в течение месяца
curl -X PUT http://localhost:8080/api/v1/tasks/1/recurrence \
  -H "Content-Type: application/json" \
  -d '{
    "type": "daily",
    "start_date": "2025-02-01",
    "end_date": "2025-02-28",
    "interval_days": 1
  }'

# 3. Посмотреть все даты выполнения
curl http://localhost:8080/api/v1/tasks/1/occurrences
# → {"task_id":1,"total":28,"occurrences":["2025-02-01","2025-02-02",...]}

# 4. Заменить периодичность (переключить на чётные дни)
curl -X PUT http://localhost:8080/api/v1/tasks/1/recurrence \
  -H "Content-Type: application/json" \
  -d '{"type":"even_days","start_date":"2025-02-01","end_date":"2025-02-28"}'

# 5. Удалить периодичность
curl -X DELETE http://localhost:8080/api/v1/tasks/1/recurrence
```

---

## Архитектурные решения и допущения

### Шаблон + предварительно вычисленные вхождения

Периодичность хранится в двух таблицах:

- **`task_recurrences`** — правило повторения (тип + параметры + диапазон дат).
- **`task_occurrences`** — конкретные даты, сгенерированные из правила.

Даты генерируются в момент `PUT /recurrence` и сохраняются в БД, а не вычисляются на лету при каждом запросе. Это позволяет делать простые SQL-запросы вида «все задачи на сегодня» без сложной логики в запросе:

```sql
SELECT t.* FROM tasks t
JOIN task_occurrences o ON o.task_id = t.id
WHERE o.scheduled_date = CURRENT_DATE;
```

### PUT-семантика (upsert)

`PUT /tasks/{id}/recurrence` всегда заменяет настройки целиком. Если recurrence уже существует — она удаляется вместе со всеми вхождениями и создаётся заново. Клиенту не нужно знать, есть ли уже настройки — один запрос решает всё.

### month_days ограничены 1–30

31-е число отсутствует в феврале, апреле, июне, сентябре и ноябре. Чтобы избежать непоследовательного поведения («вхождение есть в январе, но не в феврале»), допустимый диапазон ограничен 1–30. Если потребуется «последний день месяца» — это можно добавить отдельным типом.

### Даты хранятся без времени суток

Вхождения (`scheduled_date`) хранятся как тип `DATE` (только год-месяц-день). Конкретное время начала задачи внутри дня определяется на уровне планировщика или через поле `scheduled_at` — это выходит за рамки модуля периодичности.

### Каскадное удаление

`task_recurrences` и `task_occurrences` ссылаются на `tasks` через `ON DELETE CASCADE`. При удалении задачи все её recurrence-данные удаляются автоматически. При удалении recurrence все вхождения также удаляются каскадно.

### Валидация в доменном слое

Метод `Recurrence.Validate()` живёт в `internal/domain/task/recurrence.go` и является единственным местом валидации бизнес-правил. Usecase вызывает его перед сохранением и оборачивает ошибку в `ErrInvalidInput`, которая транслируется в HTTP 400.

---

## Структура изменений

```
internal/
  domain/task/
    recurrence.go                ← новый: модель + логика GenerateOccurrences()
  repository/postgres/
    recurrence_repository.go     ← новый: CRUD recurrences и occurrences
  usecase/task/
    ports.go                     ← расширен: новые методы в Repository и Usecase
    service.go                   ← расширен: Set/Get/Delete Recurrence, ListOccurrences
  transport/http/
    handlers/
      dto.go                     ← расширен: DTO для recurrence
      recurrence_handler.go      ← новый: HTTP-хэндлеры
    router.go                    ← расширен: 4 новых маршрута
migrations/
  0002_add_recurrence.up.sql     ← новый
  0002_add_recurrence.down.sql   ← новый (откат)
```

---

## Запуск

```bash
# Поднять PostgreSQL
docker-compose up -d

# Применить миграции
psql $DATABASE_URL -f migrations/0001_create_tasks.up.sql
psql $DATABASE_URL -f migrations/0002_add_recurrence.up.sql

# Запустить сервер
go run ./cmd/api
```

Swagger UI: `http://localhost:8080/swagger/`
