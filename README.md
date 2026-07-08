# wallet-ledger — Финансовый Ledger с двойной записью

Сервис бухгалтерского учёта (Double-Entry Bookkeeping) на Go. Все движения средств фиксируются транзакциями в PostgreSQL **на уровне изоляции Serializable** с автоматическими повторными попытками при конфликтах.

## Ключевые особенности

- **Double-Entry Accounting**: каждая транзакция состоит из минимум 2 проводок (дебет/кредит), дебет всегда равен кредиту
- **Идемпотентность**: защита от повторных списаний через заголовок `Idempotency-Key` (Redis, TTL 24ч)
- **Serializable**: максимальный уровень изоляции PostgreSQL + 10 повторных попыток при `serialization_failure`
- **Деньги в минимальных единицах**: целые числа (копейки/центы) — никаких ошибок округления float

## Быстрый старт

```bash
docker compose up --build -d
```

Сервис будет доступен на `http://localhost:8082`.

## API

### POST /api/v1/accounts — Создание счета

```bash
curl -X POST http://localhost:8082/api/v1/accounts \
  -H "Content-Type: application/json" \
  -d '{"name":"Пользовательский кошелек","type":"liability","currency":"USD"}'
```

### POST /api/v1/transactions — Создание транзакции

```bash
curl -X POST http://localhost:8082/api/v1/transactions \
  -H "Content-Type: application/json" \
  -H "Idempotency-Key: $(uuidgen)" \
  -d '{
    "description": "Пополнение кошелька",
    "entries": [
      {"account_id": "<asset_account_id>", "type": "debit", "amount": 1000},
      {"account_id": "<liability_account_id>", "type": "credit", "amount": 1000}
    ]
  }'
```

### GET /api/v1/accounts/{id}/balance — Баланс счета

```bash
curl http://localhost:8082/api/v1/accounts/<id>/balance
```

### GET /api/v1/accounts/{id}/statement — Выписка по счету

```bash
curl http://localhost:8082/api/v1/accounts/<id>/statement
```

## Архитектура

```
POST /transactions -> chi -> handler -> service (проверка баланса)
                                           |
                                    repository (Serializable TX)
                                           |
                                    PostgreSQL (CHECK constraints)
```

- **Слой хендлеров**: только HTTP (валидация JSON, статус-коды)
- **Слой сервиса**: бизнес-логика (проверка баланса проводок, идемпотентность)
- **Слой репозитория**: PostgreSQL (Serializable) + Redis (идемпотентность)

## Стек

| Компонент | Назначение |
|-----------|------------|
| Go 1.24 | Язык |
| PostgreSQL 16 | Уровень Serializble |
| Redis 7 | Хранение Idempotency-Key |
| pgx v5 | Драйвер PostgreSQL |
| chi v5 | HTTP-роутер |
| Docker Compose | Локальный запуск |

## Тесты

```bash
go test -count=1 -v ./...
```
