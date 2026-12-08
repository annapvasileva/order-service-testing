# Практическая работа 6: TDD, Команда 3

## Группа и участники
- Васильева Анна – @annapvasileva
- Грибов Артём – @jpegMushrum
- Жданов Иван – @SkyWhyWaIker
- Клименко Алина – @RainyNoodle

## Распределение работы:

| ФИО |компонент |
|--|--|
|Грибов Артем Дмитриевич|Структура, интерфейсы|
|Васильева Анна Павловна|клиент GeoService, geostub, contract-тесты C1-C4 (и C5/C6 через ссылку на API-тесты)|
|Жданов Иван Денисович|TO DO|
|Клименко Алина Андреевна|TO DO|

## Что реализовано
Сервис расчёта стоимости доставки (вариант 3): `POST /delivery/quote`.
Стоимость зависит от зоны, веса и суммы заказа. Зону определяет внешний `GeoService`.
Единицы: вес в граммах, деньги в тугриках. Координаты = адрес доставки.

[Отчет команды](https://docs.google.com/document/d/1q3uz9_c_U-wU5x-qKnoy9TaDMt6_lSPQ/edit)

## Требования

- https://drive.google.com/file/d/1WXF4pGpuvQ8dX4nmtX8cmM4hRsk38kUm/view?usp=drive_link
- https://drive.google.com/file/d/1hGo0J8mParG1ulZIJSlcPTaOZDjLityR/view?usp=drive_link

## Запуск
Окружение: Go 1.27.4, внешних сервисов для тестов не нужно (GeoService – заглушка).

## Установка зависимостей

```bash
go mod download
```

## Запуск приложения

```bash
go run ./cmd
```

## Запуск всех обязательных тестов

```bash
go test ./...
```

### Тесты
| Уровень | Где находятся | Команда запуска | Что проверяют |
|---|---|---|---|
| Unit | ... | ... | ... |
| API | ... | ... | ... |
| Contract | `internal/geoservice/geoserviceadapter_test.go` (C1-C4); C5/C6 – `internal/adapters/httpadapter_test.go` | `go test ./internal/geoservice/...` | Исходящий контракт с GeoService: формат запроса/ответа, нарушения контракта, таймаут. Входящий контракт API (успех/отказ) закрыт API-тестами |
| System | ... | ... | ... |

### Пулл-реквесты и TDD
PR в порядке разработки. Все изменения обязательной части залиты в `main`.

| PR | Что сделано | Пример TDD-цикла |
|---|---|---|
| [PR 1](https://github.com/annapvasileva/order-service-testing/pull/1) | Клиент GeoService, geostub, contract-тесты C1-C4 | [Red](https://github.com/annapvasileva/order-service-testing/commit/971ee11) --> [Green](https://github.com/annapvasileva/order-service-testing/commit/8cd951a) --> [Refactor](https://github.com/annapvasileva/order-service-testing/commit/ecb8210) |
| ... | ... | ... |

Итоговый коммит: `<hash>`

### CI/CD и ограничения
CI: [GitHub Actions](.github/workflows/go-tests.yml) запускает `go test -count=1 -v ./...` для всех четырёх уровней тестов при создании и обновлении PR, а также при push в `main`. Версия Go берётся из `go.mod`; внешний GeoService для тестов не нужен. Результат запуска после публикации изменений можно посмотреть во вкладке [Actions](https://github.com/annapvasileva/order-service-testing/actions).
Известные проблемы: нет / описание
