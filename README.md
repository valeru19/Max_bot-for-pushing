# MAXbot (Go Skeleton)

Локальный скелет проекта чат-бота для MAX под задачу рассылок в конфе.

## Что уже реализовано

- Каркас проекта на Go с разделением по слоям.
- `MOCK_MODE=true` по умолчанию для разработки без токена.
- Обработка базовых событий:
  - добавление бота в чат (`added_to_chat`) -> приветствие в конфу;
  - команда `/broadcast` -> постановка рассылки в очередь и отправка в личку участникам;
  - команда `/help` -> список доступных команд;
  - команда `/status` -> текущий статус бота.
- Идемпотентность `/broadcast`: повтор команды в коротком окне в том же чате отклоняется как дубликат.
- Ключевые события пишутся в JSON-логи (`event`, `ts`, `chat_id`, счетчики доставки).
- Команда `/status` показывает базовые runtime-метрики рассылки.
- Опционально доступен metrics endpoint (`/metrics`, Prometheus text format) через `METRICS_ADDR`.
- Ограничение частоты запросов через `REQUEST_DELAY_MS` (по умолчанию 50 мс).
- Продолжение рассылки при ошибках отправки отдельным пользователям.
- Логирование результатов: успешно / ошибки.
- Тесты вынесены в отдельный модуль `tests/` с разделением на `unit/` и `integration/` (общие фикстуры в `testkit`).

## Быстрый старт (локально без токена)

```powershell
$env:MOCK_MODE="true"
go test ./...
go run ./cmd/bot
```

## Интеграционные тесты

По умолчанию пропускаются. Для запуска:

```powershell
$env:RUN_INTEGRATION_TESTS="true"
$env:BOT_TOKEN="<token>"
$env:INTEGRATION_CHAT_ID="<chat_id>"
$env:INTEGRATION_ADMIN_USER_ID="<admin_user_id>"
$env:INTEGRATION_ALLOW_SEND="true" # только если нужно проверять отправку сообщений
$env:INTEGRATION_ALLOW_DELETE="true" # опционально: авто-удаление тестового сообщения
$env:INTEGRATION_SEND_TAG="staging-smoke-1" # опционально, marker для тестового сообщения
go test ./tests/integration -v
```

При запуске send integration-теста в `-v` логе печатается `request_id` для корреляции с сообщением в чате.
После отправки тест дополнительно проверяет, что `request_id` виден в последних сообщениях чата.

## Контейнеризация (Docker)

Собрать образ:

```powershell
docker build -t maxbot:local .
```

Запустить контейнер в mock-режиме:

```powershell
docker run --rm `
  -e MOCK_MODE=true `
  -e REQUEST_DELAY_MS=50 `
  maxbot:local
```

Запуск через Compose:

```powershell
Copy-Item .env.example .env
docker compose up --build
```

Запуск с мониторингом (Prometheus + Grafana):

```powershell
Copy-Item .env.example .env
docker compose --profile monitoring up --build
```

- Prometheus: `http://localhost:9091`
- Grafana: `http://localhost:3000`
- Grafana поднимается с автопровижинингом:
  - datasource `Prometheus` (`http://prometheus:9090`);
  - dashboard `MAXbot Overview` в папке `MAXbot`.

## Конфигурация окружения

- `MOCK_MODE` (`true|false`) - режим моков, по умолчанию `true`
- `BOT_TOKEN` - обязателен только если `MOCK_MODE=false`
- `REQUEST_DELAY_MS` - задержка между запросами в мс, по умолчанию `50`
- `METRICS_ADDR` - адрес для HTTP metrics endpoint, например `:9090` (пусто = отключено)
- `PROMETHEUS_PORT` - порт публикации Prometheus на хосте (по умолчанию `9091`)
- `GRAFANA_PORT` - порт публикации Grafana на хосте (по умолчанию `3000`)
- `GRAFANA_ADMIN_USER` - логин администратора Grafana
- `GRAFANA_ADMIN_PASSWORD` - пароль администратора Grafana
- `COMMANDS_CONFIG_PATH` - путь к YAML-реестру команд (по умолчанию `configs/commands.yaml`)
- `COMMANDS_SCHEMA_PATH` - путь к JSON Schema для проверки YAML (по умолчанию `configs/commands.schema.json`)
- `COMMAND_POLICIES` - CSV-реестр команд и policy, пример: `/broadcast=admin_only,/help=any_user,/status=any_user`
- `WELCOME_MESSAGE` - приветствие после добавления в чат
- `BROADCAST_MESSAGE` - текст персональной рассылки

Приоритет конфигурации команд:
1. Если файл из `COMMANDS_CONFIG_PATH` существует и проходит проверку по `COMMANDS_SCHEMA_PATH` — используется он.
2. Если файл не найден — используется `COMMAND_POLICIES` из ENV.

## Документация проекта

- ТЗ и связанные материалы: `docs/tz`
- Архитектура и структура: `docs/architecture`
- Roadmap: `docs/roadmap/roadmap.md`
- Итерации разработки: `docs/iterations`

## Следующий шаг

Подключить production-режим через webhook (long polling уже подключен в `RealClient` для dev/staging) и добавить алерты в Prometheus/Grafana для базовых SLO по рассылкам.
