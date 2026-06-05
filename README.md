# stockpile-sim

Симулятор формирования усреднительного склада (УС) золоторудного месторождения.

Реализует четыре алгоритма построения блочной модели и сравнивает их по коэффициенту усреднения η.

## Контекст

На золоторудном месторождении самосвалы выгружают руду в точки площадки УС.
Каждый рейс несёт известное содержание Au (г/т) и тоннаж.
Задача — построить блочную модель склада, которая отображает пространственное
распределение содержания, и оценить насколько хорошо склад усредняет руду.

## Алгоритмы

| Метод | Описание |
|---|---|
| **Nearest Neighbour** | Каждый блок получает grade ближайшего рейса |
| **IDW (p=2)** | Обратно-взвешенная интерполяция по всем рейсам |
| **Block Averaging** | Взвешенное среднее рейсов, попавших внутрь блока |
| **Gaussian Kernel (RBF)** | Гауссово сглаживание: вес `exp(−d²/2σ²)`, полоса σ ≈ ячейка |

## Метрика

**Коэффициент усреднения η = CV_вход / CV_выход**

- CV = StdDev / Mean (коэффициент вариации)
- η > 1 — склад усредняет (вариабельность снизилась)
- η > 2 — хорошее усреднение
- η > 3 — отличное усреднение

## Сборка и запуск

```bash
go build -o stockpile-sim ./cmd/stockpile/

# Запустить сравнение алгоритмов
./stockpile-sim run

# Экспортировать данные в CSV
./stockpile-sim export output/
```

## Структура проекта

```
stockpile-sim/
├── cmd/stockpile/       # CLI entrypoint
├── internal/
│   ├── generator/       # генерация синтетических рейсов
│   ├── model/           # блочная модель (Nearest, IDW, Block Avg, Gaussian)
│   └── stats/           # статистика, коэффициент усреднения
└── output/              # CSV-выгрузки
```

## Параметры симуляции (generator.DefaultConfig)

| Параметр | Значение |
|---|---|
| Площадка | 100 × 60 м |
| Рейсов | 200 |
| Сетка блоков | 10 × 6 (ячейки 10×10 м) |
| Среднее содержание Au | 3.5 г/т |
| StdDev содержания | 1.8 г/т |
| Средний тоннаж рейса | 90 т |

Данные генерируются с пространственно-коррелированным распределением —
3 рудные зоны разного качества, как в реальных месторождениях.

## История разработки (git)

Проект ведётся по строгой схеме из `dev-rules` (вариант **strict**, поверх
`team`): `main` защищён, всё попадает в него только через промоушен
`feat/* → dev → release/* → main`. Подробная интерактивная визуализация —
`docs/history.html`.

```mermaid
gitGraph
   commit id: "scaffold"
   branch dev
   checkout dev
   branch feat/generator
   commit id: "feat(generator)"
   checkout dev
   merge feat/generator
   branch feat/model
   commit id: "feat(model)"
   checkout dev
   merge feat/model
   branch feat/stats
   commit id: "feat(stats)"
   checkout dev
   merge feat/stats
   branch feat/cli
   commit id: "feat(cli)"
   checkout dev
   merge feat/cli
   branch release/1.0
   checkout release/1.0
   commit id: "release 1.0"
   checkout main
   merge release/1.0 tag: "v1.0.0"
   checkout dev
   branch feat/gaussian
   commit id: "feat(gaussian)"
   checkout dev
   merge feat/gaussian
   branch release/1.1
   checkout release/1.1
   commit id: "release 1.1"
   checkout main
   merge release/1.1 tag: "v1.1.0"
```

| Тип ветки | Назначение | В `main`? |
|---|---|---|
| `feat/*` | новая функциональность | через `dev → release` |
| `bug/*` | исправление поведения | через `dev → release` |
| `refactor/*` | реструктуризация без смены поведения | через `dev → release` |
| `chore/*` | обслуживание (зависимости, конфиг, форматирование) | через `dev → release` |
| `release/*` | стабилизация и промоушен в `main` | да, с тегом |
| `spike/*`, `poc/*` | разведка — одноразовые | нет |
| `hotfix/*` | экстренный фикс в `main` | да (владелец) |
