# Как запустить и проверить проект

## Требования
- Docker Desktop (скачать: https://www.docker.com/products/docker-desktop/)
- Убедись что Docker запущен (значок кита в трее)

---

## Шаг 1 — Запустить проект

Открой терминал в папке проекта и выполни:

```bash
docker-compose up --build
```

Подожди пока появится строка:
```
app-1  | time=... level=INFO msg="http server started" addr=:8080
```

Это значит сервер запущен и готов принимать запросы.

> Оставь этот терминал открытым. Открой второй терминал для тестирования.

---

## Шаг 2 — Проверить что сервер работает

```bash
curl http://localhost:8080/api/v1/tasks
```

Должен вернуть пустой список:
```json
[]
```

---

## Шаг 3 — Создать задачу

```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d "{\"title\": \"Ежедневный обзвон пациентов\", \"status\": \"new\"}"
```

Ответ:
```json
{"id":1,"title":"Ежедневный обзвон пациентов","status":"new",...}
```

Запомни `id` — он понадобится дальше (обычно `1`).

---

## Шаг 4 — Протестировать все типы периодичности

### Тест 1: ЕЖЕДНЕВНО (каждые 2 дня)

```bash
curl -X PUT http://localhost:8080/api/v1/tasks/1/recurrence \
  -H "Content-Type: application/json" \
  -d "{\"type\":\"daily\",\"start_date\":\"2025-02-01\",\"end_date\":\"2025-02-10\",\"interval_days\":2}"
```

Потом посмотреть даты:
```bash
curl http://localhost:8080/api/v1/tasks/1/occurrences
```

Ожидаемый результат — 5 дат: 1, 3, 5, 7, 9 февраля:
```json
{"task_id":1,"total":5,"occurrences":["2025-02-01","2025-02-03","2025-02-05","2025-02-07","2025-02-09"]}
```

---

### Тест 2: ЕЖЕМЕСЯЧНО (1-е и 15-е каждого месяца)

```bash
curl -X PUT http://localhost:8080/api/v1/tasks/1/recurrence \
  -H "Content-Type: application/json" \
  -d "{\"type\":\"monthly\",\"start_date\":\"2025-01-01\",\"end_date\":\"2025-03-31\",\"month_days\":[1,15]}"
```

```bash
curl http://localhost:8080/api/v1/tasks/1/occurrences
```

Ожидается 6 дат: 1 янв, 15 янв, 1 фев, 15 фев, 1 мар, 15 мар:
```json
{"task_id":1,"total":6,"occurrences":["2025-01-01","2025-01-15","2025-02-01","2025-02-15","2025-03-01","2025-03-15"]}
```

---

### Тест 3: КОНКРЕТНЫЕ ДАТЫ

```bash
curl -X PUT http://localhost:8080/api/v1/tasks/1/recurrence \
  -H "Content-Type: application/json" \
  -d "{\"type\":\"specific_dates\",\"start_date\":\"2025-01-01\",\"end_date\":\"2025-12-31\",\"dates\":[\"2025-03-08\",\"2025-05-01\",\"2025-11-07\"]}"
```

```bash
curl http://localhost:8080/api/v1/tasks/1/occurrences
```

Ожидается ровно 3 даты:
```json
{"task_id":1,"total":3,"occurrences":["2025-03-08","2025-05-01","2025-11-07"]}
```

---

### Тест 4: ЧЁТНЫЕ ДНИ

```bash
curl -X PUT http://localhost:8080/api/v1/tasks/1/recurrence \
  -H "Content-Type: application/json" \
  -d "{\"type\":\"even_days\",\"start_date\":\"2025-02-01\",\"end_date\":\"2025-02-10\"}"
```

```bash
curl http://localhost:8080/api/v1/tasks/1/occurrences
```

Ожидается: 2, 4, 6, 8, 10 февраля:
```json
{"task_id":1,"total":5,"occurrences":["2025-02-02","2025-02-04","2025-02-06","2025-02-08","2025-02-10"]}
```

---

### Тест 5: НЕЧЁТНЫЕ ДНИ

```bash
curl -X PUT http://localhost:8080/api/v1/tasks/1/recurrence \
  -H "Content-Type: application/json" \
  -d "{\"type\":\"odd_days\",\"start_date\":\"2025-02-01\",\"end_date\":\"2025-02-10\"}"
```

```bash
curl http://localhost:8080/api/v1/tasks/1/occurrences
```

Ожидается: 1, 3, 5, 7, 9 февраля:
```json
{"task_id":1,"total":5,"occurrences":["2025-02-01","2025-02-03","2025-02-05","2025-02-07","2025-02-09"]}
```

---

### Тест 6: ПОЛУЧИТЬ НАСТРОЙКИ

```bash
curl http://localhost:8080/api/v1/tasks/1/recurrence
```

---

### Тест 7: УДАЛИТЬ ПЕРИОДИЧНОСТЬ

```bash
curl -X DELETE http://localhost:8080/api/v1/tasks/1/recurrence
```

Должен вернуть статус 204 (пустой ответ).

После удаления вхождения тоже исчезают:
```bash
curl http://localhost:8080/api/v1/tasks/1/occurrences
# → 404 Not Found (recurrence не найдена)
```

---

### Тест 8: ПРОВЕРКА ОШИБОК (валидация)

Неверный тип:
```bash
curl -X PUT http://localhost:8080/api/v1/tasks/1/recurrence \
  -H "Content-Type: application/json" \
  -d "{\"type\":\"weekly\",\"start_date\":\"2025-01-01\",\"end_date\":\"2025-01-31\"}"
# → 400 Bad Request
```

end_date раньше start_date:
```bash
curl -X PUT http://localhost:8080/api/v1/tasks/1/recurrence \
  -H "Content-Type: application/json" \
  -d "{\"type\":\"daily\",\"start_date\":\"2025-12-31\",\"end_date\":\"2025-01-01\",\"interval_days\":1}"
# → 400 Bad Request
```

interval_days = 0 для daily:
```bash
curl -X PUT http://localhost:8080/api/v1/tasks/1/recurrence \
  -H "Content-Type: application/json" \
  -d "{\"type\":\"daily\",\"start_date\":\"2025-01-01\",\"end_date\":\"2025-01-31\",\"interval_days\":0}"
# → 400 Bad Request
```

---

## Шаг 5 — Остановить проект

```bash
docker-compose down
```

Чтобы также удалить данные БД:
```bash
docker-compose down -v
```

---

## Если что-то не работает

**Порт 8080 занят:**
```bash
# Найти и убить процесс
lsof -i :8080
kill -9 <PID>
```

**Порт 5432 занят (локальный PostgreSQL):**
```bash
# Поменяй порт в docker-compose.yml: "5433:5432"
```

**Полный перезапуск с нуля:**
```bash
docker-compose down -v
docker-compose up --build
```
