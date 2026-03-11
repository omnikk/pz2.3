# Практическое занятие №3 — Структурированное логирование

**Студент:** Выборнов Олег Андреевич  
**Группа:** ЭФМО-02-25  
**Дисциплина:** Технологии программирования  

---

## Описание

Реализация структурированного логирования в микросервисной архитектуре на Go.  
Два сервиса — `auth` (порт 8081) и `tasks` (порт 8082) — используют общую библиотеку логирования на базе **logrus**.

---

## Выбор логгера

Использован **logrus** — популярная библиотека структурированного логирования для Go.  
Причины выбора:
- простая настройка JSON-формата
- удобный API с полями (`WithField`, `WithFields`)
- широкое применение в учебных и production-проектах

---

## Стандарт полей логов

| Поле | Описание |
|------|----------|
| `ts` | Время события |
| `level` | Уровень (info / warn / error) |
| `msg` | Текст сообщения |
| `service` | Имя сервиса (auth / tasks) |
| `request_id` | ID запроса (из заголовка или сгенерированный) |
| `method` | HTTP метод |
| `path` | Путь запроса |
| `status` | Код ответа |
| `duration_ms` | Длительность обработки в мс |
| `error` | Текст ошибки (только для ERROR/WARN) |
| `component` | Слой приложения (handler / auth_client) |

---

## Структура проекта
```
pz3/
├── shared/
│   ├── logger/
│   │   └── logger.go        # настройка logrus, JSON-формат
│   └── middleware/
│       ├── requestid.go     # получение/генерация X-Request-ID
│       └── accesslog.go     # логирование каждого HTTP-запроса
├── auth/
│   ├── cmd/main.go          # точка входа, порт 8081
│   └── internal/handler/
│       └── handler.go       # эндпоинт /v1/auth/verify
├── tasks/
│   ├── cmd/main.go          # точка входа, порт 8082
│   └── internal/handler/
│       └── handler.go       # эндпоинты GET/POST /v1/tasks
├── images/
│   ├── 1.png                # успешный запрос
│   ├── 2.png                # запрос без токена (401)
│   └── 3.png                # создание задачи (межсервисный вызов)
├── go.mod
└── go.sum
```

---

## Запуск

**Терминал 1 — сервис auth:**
```powershell
cd D:\mirea\tip\pz3
go run .\auth\cmd\main.go
```

**Терминал 2 — сервис tasks:**
```powershell
cd D:\mirea\tip\pz3
go run .\tasks\cmd\main.go
```

---

## Примеры команд для проверки

**1. Успешный запрос — список задач:**
```powershell
curl.exe -i http://localhost:8082/v1/tasks -H "Authorization: Bearer demo-token" -H "X-Request-ID: pz3-001"
```

**2. Запрос без токена — ошибка 401:**
```powershell
curl.exe -i http://localhost:8082/v1/tasks -H "X-Request-ID: pz3-002"
```

**3. Создание задачи — межсервисный вызов:**
```powershell
[System.IO.File]::WriteAllText("body.json", '{"title":"Logs","description":"Implement logrus","due_date":"2026-01-12"}')
cmd /c "curl.exe -i -X POST http://localhost:8082/v1/tasks -H ""Content-Type: application/json"" -H ""Authorization: Bearer demo-token"" -H ""X-Request-ID: pz3-003"" --data-binary @body.json"
```

---

## Скриншоты

**1. Успешный запрос GET /v1/tasks (200 OK)**

![Успешный запрос](images/1.png)

**2. Запрос без токена (401 Unauthorized)**

![Ошибка авторизации](images/2.png)

**3. Создание задачи POST /v1/tasks — request-id pz3-003 в обоих сервисах**

![Межсервисный вызов](images/3.png)

---

## Примеры лог-событий

**Успешный запрос:**
```json
{"component":"handler","duration_ms":2,"level":"info","method":"GET","msg":"request completed","path":"/v1/tasks","request_id":"pz3-001","service":"tasks","status":200,"ts":"2026-03-11T13:20:12.000+03:00"}
```

**Запрос с ошибкой (неверный токен):**
```json
{"component":"handler","level":"warn","msg":"unauthorized request to list tasks","request_id":"pz3-002","service":"tasks","ts":"2026-03-11T13:22:20.000+03:00"}
```

**Межсервисный вызов (один request_id в обоих сервисах):**
```json
{"level":"info","msg":"request completed","request_id":"pz3-003","service":"auth","status":200,"ts":"2026-03-11T13:24:46.000+03:00"}
{"level":"info","msg":"task created successfully","request_id":"pz3-003","service":"tasks","ts":"2026-03-11T13:24:46.000+03:00"}
```

---

## Контрольные вопросы

**1. Почему структурированные логи удобнее строковых?**  
Структурированные логи (JSON) содержат именованные поля, которые можно фильтровать, агрегировать и анализировать инструментами (ELK, Grafana Loki). Строковые логи требуют парсинга регулярными выражениями.

**2. Что такое request-id и как он помогает при диагностике?**  
Request-id — уникальный идентификатор запроса, который передаётся между сервисами. Позволяет по одному ID найти все связанные события во всех сервисах цепочки вызовов.

**3. Какие поля вы считаете обязательными для access log?**  
`request_id`, `method`, `path`, `status`, `duration_ms`. Они описывают полный жизненный цикл запроса.

**4. Почему нельзя писать токены и пароли в логи?**  
Логи хранятся длительное время и доступны широкому кругу лиц (DevOps, аналитики). Попадание секретов в логи создаёт критическую уязвимость — компрометацию учётных данных.

**5. Что логировать в ERROR, а что в INFO/WARN?**  
- `INFO` — штатные события: запрос принят, задача создана, сервис запущен  
- `WARN` — ожидаемые отклонения: неверный токен, запрос отклонён  
- `ERROR` — непредвиденные сбои: недоступен auth-сервис, ошибка декодирования, падение БД