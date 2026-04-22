# Структура файлов

```text
MAXbot/
  .dockerignore
  .env.example
  compose.yaml
  Dockerfile
  configs/
    commands.yaml
    commands.schema.json
    monitoring/
      prometheus.yml
      grafana/
        provisioning/
          datasources/
            prometheus.yml
          dashboards/
            dashboards.yml
        dashboards/
          maxbot-overview.json
  cmd/
    bot/
      main.go
  internal/
    bot/
      app.go
    config/
      config.go
    model/
      types.go
    platform/
      maxapi/
        client.go
        mock_client.go
        real_client.go
    services/
      broadcast/
        service.go
      members/
        service.go
  tests/
    unit/
      bot_app_test.go
      broadcast_service_test.go
      members_service_test.go
    integration/
      README.md
    testkit/
      client_stub.go
      fixtures.go
  docs/
    tz/
    architecture/
      diagrams/
        c4-context.puml
        c4-containers.puml
        README.md
    roadmap/
    iterations/
  README.md
  go.mod
```

## Связи между модулями

- `main.go` создает `Client`, `members.Service`, `broadcast.Service`, затем запускает `bot.App`.
- `bot.App` получает апдейты, делегирует получение участников и рассылку сервисам.
- Сервисы работают через интерфейс `maxapi.Client`, не зная о конкретной реализации.
