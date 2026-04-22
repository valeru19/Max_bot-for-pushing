# `configs/monitoring/grafana/dashboards` — JSON-дашборды

## Назначение

В каталоге лежат готовые dashboard-файлы Grafana в формате JSON.

## Содержимое

- `maxbot-overview.json` — базовый обзор состояния бота:
  - счетчики очереди и дедупликации рассылок;
  - успешные/ошибочные доставки;
  - жизненный цикл broadcast-задач.

## Быстрые действия

- Редактируйте через UI Grafana и экспортируйте обратно в JSON, либо правьте JSON вручную.
- После изменения проверяйте JSON на валидность.

## Связи

- Загружается провайдером из `configs/monitoring/grafana/provisioning/dashboards/dashboards.yml`.
- Использует datasource `Prometheus`.
