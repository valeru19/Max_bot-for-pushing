# `tests/integration` — интеграционные тесты

## Назначение

Проверка работы `RealClient` и ключевых API-сценариев на реальном MAX API в безопасном режиме.

## Содержимое

- `real_client_integration_test.go` — тесты `GetUpdates`, `ListChatMembers`, `IsChatAdmin`, `SendChatMessage` и post-send smoke-check.

## Быстрые действия

По умолчанию интеграционные тесты пропускаются. Для запуска:

```powershell
$env:RUN_INTEGRATION_TESTS="true"
$env:BOT_TOKEN="<token>"
$env:INTEGRATION_CHAT_ID="<chat_id>"
$env:INTEGRATION_ADMIN_USER_ID="<admin_user_id>"
$env:INTEGRATION_ALLOW_SEND="true" # только если хотите реально отправлять сообщения
$env:INTEGRATION_ALLOW_DELETE="true" # опционально: удалить тестовое сообщение после проверки
$env:INTEGRATION_SEND_TAG="staging-smoke-1" # опционально, marker в тексте сообщения
go test ./tests/integration -v
```

## Текущий охват

- `real_client_integration_test.go`
  - проверка, что `RealClient.GetUpdates` корректно завершает каналы после отмены контекста.
  - проверка `ListChatMembers` на тестовом чате (`INTEGRATION_CHAT_ID`).
  - проверка `IsChatAdmin` для известного админа (`INTEGRATION_ADMIN_USER_ID`).
  - проверка `SendChatMessage` в тестовый чат (требует `INTEGRATION_ALLOW_SEND=true`).
  - отправляемое тестовое сообщение содержит marker и `request-id` для трассировки.
  - `go test -v` печатает `request_id` в лог, чтобы можно было быстро найти сообщение в чате.
  - после отправки выполняется smoke-check: поиск `request-id` в последних сообщениях чата.
  - при `INTEGRATION_ALLOW_DELETE=true` тест удаляет отправленное тестовое сообщение.

## Связи

- Использует реализацию из `internal/platform/maxapi/real_client.go`.
- Вспомогательные материалы: `tests/testkit`, `docs/iterations`.
