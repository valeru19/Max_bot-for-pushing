# `configs/monitoring/grafana/provisioning/dashboards` — провайдеры дашбордов

## Назначение

Этот каталог содержит файлы, которые описывают, откуда Grafana должна загружать dashboard JSON.

## Содержимое

- `dashboards.yml` — регистрирует провайдер `MAXbot Dashboards` и указывает путь:
  - `/etc/grafana/provisioning/dashboards-json`.

## Быстрые действия

- Позволяет автоматически импортировать дашборды из каталога проекта при старте Grafana.

## Связи

- Ссылается на каталог `configs/monitoring/grafana/dashboards`.
- Работает совместно с datasource-настройками из `datasources/`.
