# Room Booking Service

Проект реализует роли `admin` и `user`: администратор управляет переговорками и расписаниями, пользователь бронирует доступные 30-минутные слоты и отменяет свои брони.

## Реализованный функционал

- API для переговорок, расписаний, слотов и броней по OpenAPI-спецификации.
- JWT-авторизация.
- Идемпотентная отмена брони.
- Генерация слотов по расписанию на скользящее окно дат.
- Мок внешнего Conference Service и обработка сбоев.

## Стек

Go, PostgreSQL, Docker Compose, OpenAPI, ogen, pgx, chi, goose, mockery, Vegeta.

## Запуск проекта

```bash
make up
```

После запуска:

- API: `http://localhost:8080`
- Swagger UI: `http://localhost:8080/docs`
- Healthcheck: `GET /_info`

## Полезные команды

```bash
make seed       # заполнить БД тестовыми данными
make test-unit  # юнит-тесты + покрытие
make test-e2e   # e2e/integration сценарии
make test       # все тесты
make loadtest   # нагрузочный тест
```

## Что проверяется в бизнес-логике

- Только `admin` создает переговорки и расписания.
- Только `user` создает и отменяет свои брони.
- Один слот = максимум одна активная бронь.
- Нельзя бронировать слот в прошлом.
- `/bookings/my` возвращает только будущие брони.
- Если расписания нет, переговорка недоступна для бронирования.

## Архитектурные решения

- **API-first:** сервер, клиент и модели генерируются из OpenAPI через [ogen](https://github.com/ogen-go/ogen).
- **Sliding Window для слотов:** слоты заранее создаются на горизонт `SLOT_GENERATION_DAYS`, а фоновый worker регулярно догенерирует их дальше. Это снижает latency на чтении доступных слотов и убирает генерацию "на лету" в горячем эндпоинте.
- **Изоляция внешнего сервиса:** мок Conference Service вынесен в отдельный контейнер для проверки timeout/retry (Exponential Backoff + Jitter).

## Результаты нагрузочного тестирования

```bash
Running SLI validation test: duration=10s, rate=100 req/s

=== Test Results ===
Requests: 1000
Success Rate: 100.0000%
Mean Latency: 1.130133ms
P95 Latency: 1.53509ms
P99 Latency: 1.79835ms
Max Latency: 11.0333ms

--- Status Codes ---
200: 1000

=== SLI Validation ===
Success Rate: 100.0000% (target: >= 99.900%) [PASS]
P95 Latency: 1.53509ms (target: <= 200ms) [PASS]

✓ All SLI targets met successfully
```

## Дополнения к API

В `openapi/api.yaml` добавлены и уточнены:

- `GET /_info` (healthcheck)
- дополнительные 400/409-ответы для отдельных сценариев
- `uniqueItems: true` для `daysOfWeek`
- дополнительные валидации входных данных

## Важные примечания

- Все даты и время передаются и хранятся в UTC.
- При создании расписания проверяется кратность интервала 30 минутам и корректность `roomId` (path/body должны совпадать).
- В логах email при авторизации оставлен открытым текстом только для целей тестового задания; для production это нужно маскировать.
