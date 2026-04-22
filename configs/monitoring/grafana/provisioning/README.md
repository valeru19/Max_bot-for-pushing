# `configs/monitoring/grafana/provisioning` — provisioning-правила Grafana

## Назначение

Каталог содержит декларативные настройки, которые применяются Grafana автоматически при запуске контейнера.

## Содержимое

- `datasources/` — источники данных (какие системы опрашивать).
- `dashboards/` — провайдеры dashboard-файлов (откуда читать JSON).

## Быстрые действия

- Файлы здесь не рисуют графики напрямую — они говорят Grafana, **какие** ресурсы подключить и **где** искать dashboard JSON.

## Связи

- Монтируется в контейнер `grafana` через `compose.yaml`.
- Читает JSON-дашборды из `configs/monitoring/grafana/dashboards`.
