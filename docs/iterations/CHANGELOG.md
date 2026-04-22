# Журнал итераций

Формат ведения:

- Каждая новая итерация добавляется отдельным файлом `YYYY-MM-DD-iteration-N.md`.
- В этом файле фиксируются:
  - цель итерации;
  - изменения в коде;
  - изменения в документации;
  - результаты тестирования;
  - риски и следующий шаг.

Текущее состояние:

- `2026-04-22-iteration-0.md` - инициализация проекта и скелета.
- `2026-04-22-iteration-1.md` - подготовка C4-диаграмм контекста и контейнеров.
- `2026-04-22-iteration-2.md` - контейнеризация и подключение реального Long Polling клиента.
- `2026-04-22-iteration-3.md` - role-guard команды broadcast и retry/backoff для MAX API.
- `2026-04-22-iteration-4.md` - конфигурируемый реестр разрешенных команд.
- `2026-04-22-iteration-5.md` - декларативный роутер команд и policy-модель доступа.
- `2026-04-22-iteration-6.md` - перенос тестов в отдельный модуль `tests`.
- `2026-04-22-iteration-7.md` - разделение тестов на unit/integration и добавление fixtures.
- `2026-04-22-iteration-8.md` - команды help/status и policy по командам через `COMMAND_POLICIES`.
- `2026-04-22-iteration-9.md` - строгая валидация `COMMAND_POLICIES` и проверка unknown-команд при старте.
- `2026-04-22-iteration-10.md` - выделение YAML-реестра команд с fallback на ENV и тестами загрузки.
- `2026-04-22-iteration-11.md` - JSON Schema для command registry и schema-валидация на старте.
- `2026-04-22-iteration-12.md` - integration test-контур для `RealClient` с управляемым запуском.
- `2026-04-22-iteration-13.md` - integration-тесты реальных методов `ListChatMembers` и `IsChatAdmin`.
- `2026-04-22-iteration-14.md` - integration-тест отправки `SendChatMessage` с безопасным gating-флагом.
- `2026-04-22-iteration-15.md` - marker/request-id для трассировки integration send-сообщений.
- `2026-04-22-iteration-16.md` - `t.Logf` с request-id для корреляции send-теста и сообщения в чате.
- `2026-04-22-iteration-17.md` - post-send smoke-check по `request-id` в истории сообщений чата.
- `2026-04-22-iteration-18.md` - опциональная авто-очистка integration-сообщения после smoke-check.
- `2026-04-22-iteration-19.md` - базовый планировщик/очередь рассылок по chatID (мульти-конф).
- `2026-04-22-iteration-20.md` - идемпотентность `/broadcast` (дедупликация дублей по chatID).
- `2026-04-22-iteration-21.md` - структурированные JSON-логи и базовые runtime-метрики.
- `2026-04-22-iteration-22.md` - Prometheus endpoint `/metrics` и smoke-test рендера метрик.
- `2026-04-23-iteration-23.md` - monitoring-профиль compose: Prometheus + Grafana.
- `2026-04-23-iteration-24.md` - автопровижининг Grafana: datasource + dashboard.
- `2026-04-23-iteration-25.md` - унификация README во всех рабочих каталогах.
