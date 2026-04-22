# `configs/monitoring/grafana/provisioning/datasources` — источники данных Grafana

## Назначение

Здесь описываются datasource-конфиги для Grafana.

## Содержимое

- `prometheus.yml` — создаёт datasource `Prometheus`:
  - URL: `http://prometheus:9090`;
  - datasource по умолчанию (`isDefault: true`);
  - редактирование в UI отключено (`editable: false`).

## Быстрые действия

- Исключает ручное создание datasource после каждого запуска окружения.

## Связи

- Используется Grafana provisioning loader.
- Ориентирован на сервис `prometheus` из `compose.yaml`.
