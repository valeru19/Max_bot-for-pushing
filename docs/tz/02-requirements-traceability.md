# Трассировка требований

| Требование | Реализация в проекте | Статус |
|---|---|---|
| FR-01 | `internal/bot/app.go`: обработка `UpdateAddedToChat` -> `SendChatMessage` | Реализовано в скелете |
| FR-02 | `internal/services/members/service.go`: получение участников через `ListChatMembers` | Реализовано в скелете |
| FR-03 | `internal/services/broadcast/service.go`: отправка `SendDirectMessage` каждому участнику | Реализовано в скелете |
| FR-04 | `internal/services/broadcast/service.go` и `internal/bot/app.go`: логирование доставки/ошибок | Реализовано в скелете |
| FR-05 | Архитектурно поддерживается через `chatID` в update, требуется развитие очередей/хранилища | Частично |
| NFR-01 | `internal/config/config.go`: `BOT_TOKEN` только через ENV | Реализовано |
| NFR-02 | `internal/config/config.go` + `broadcast/service.go`: `REQUEST_DELAY_MS` >= 50 мс по умолчанию | Реализовано |
| NFR-03 | `broadcast/service.go`: continue при ошибке отправки | Реализовано |
| NFR-04 | `MOCK_MODE` + `internal/platform/maxapi/mock_client.go` | Реализовано |
| NFR-05 | `internal/services/broadcast/service_test.go`, `internal/services/members/service_test.go` | Реализовано |

## Внешние источники требований

- [Подготовка и настройка бота](https://dev.max.ru/docs/chatbots/bots-coding/prepare)
- [Создание чат-бота](https://dev.max.ru/docs/chatbots/bots-create)
- [Библиотека Golang](https://dev.max.ru/docs/chatbots/bots-coding/library/go)
- [Hello Bot (Go)](https://dev.max.ru/docs/chatbots/bots-coding/hellobot/go)
