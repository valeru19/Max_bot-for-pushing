# Архитектура (v0)

## Принципы

- Четкое разделение по слоям: `transport/api` -> `application` -> `domain service`.
- Инверсия зависимостей через интерфейс `maxapi.Client`.
- Возможность запускать весь сценарий без внешнего API (`MOCK_MODE`).
- Подготовка к переходу на production webhook/long polling без переписывания бизнес-логики.

## Слои

- `cmd/bot` - composition root (сборка зависимостей).
- `internal/config` - загрузка ENV-конфигурации.
- `internal/platform/maxapi` - клиент платформы (mock/real).
- `internal/bot` - orchestration и обработка апдейтов.
- `internal/services/members` - доступ к участникам чата.
- `internal/services/broadcast` - персональная рассылка + rate limiting + логи.
- `internal/model` - типы доменной отчетности по доставке.

## Почему такая схема

- Позволяет тестировать бизнес-логику без подключения к внешнему API.
- Упрощает замену транспорта (например, переход с long polling на webhook).
- Подходит для постепенного расширения функций деканата.

## C4-артефакты

- Контекст: `docs/architecture/diagrams/c4-context.puml`
- Контейнеры: `docs/architecture/diagrams/c4-containers.puml`
