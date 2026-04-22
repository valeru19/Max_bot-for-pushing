# `configs/monitoring` — мониторинг и метрики

## Назначение

Каталог объединяет конфигурацию стека мониторинга для локального запуска через Docker Compose.

## Содержимое

- `prometheus.yml` — scrape-конфиг Prometheus (сбор метрик с `maxbot:9090/metrics`).
- `grafana/` — provisioning Grafana (datasource, dashboard-провайдеры и готовые dashboard JSON).

## Быстрые действия

- Подключается в `compose.yaml` при запуске профиля `monitoring`.
- Позволяет поднимать мониторинг без ручной настройки через UI.

## Связи

- Используется сервисами `prometheus` и `grafana` в `compose.yaml`.
- Потребляет метрики приложения из `cmd/bot` (`/metrics`).
