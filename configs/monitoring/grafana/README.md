# `configs/monitoring/grafana` — автопровижининг Grafana

## Назначение

Здесь находятся файлы, которые Grafana читает при старте для автоматической настройки.

## Содержимое

- `provisioning/` — декларативные настройки Grafana:
  - `datasources/` — источники данных (Prometheus).
  - `dashboards/` — провайдеры дашбордов.
- `dashboards/` — JSON-файлы самих дашбордов.

## Быстрые действия

После старта compose-профиля `monitoring` Grafana сразу получает:
- datasource `Prometheus`;
- папку и dashboard `MAXbot Overview`.

## Связи

- Монтируется в контейнер `grafana` через `compose.yaml`.
- Работает совместно с `configs/monitoring/prometheus.yml`.
