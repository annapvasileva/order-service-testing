# Практическая работа 6: TDD, Команда 3

## Группа и участники
- Васильева Анна – @annapvasileva
- Грибов Артём – @jpegMushrum
- Жданов Иван – @SkyWhyWaIker
- Клименко Алина – @RainyNoodle

## Распределение работы:

| ФИО |компонент |
|--|--|
|Грибов Артем Дмитриевич | Подготовил структуру, реализацию core |
|Васильева Анна Павловна | клиент GeoService, geostub, contract-тесты C1-C4 (и C5/C6 через ссылку на API-тесты)|
|Жданов Иван Денисович| Тесты для core, main, github flows|
|Клименко Алина Андреевна| Handler `POST /delivery/quote`, api тесты |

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

Перед запуском задайте `GEOSERVICE_URL` — базовый адрес работающего GeoService. Клиент сам добавляет путь `/zone`. Пример для PowerShell:

По умолчанию сервис принимает запросы на `http://localhost:8080/delivery/quote`. Адрес прослушивания можно изменить через `HTTP_ADDR`.

```powershell
$env:GEOSERVICE_URL = "http://localhost:8081"
go run ./cmd
```

## Запуск всех обязательных тестов

```bash
go test ./...
```

### Тесты

| Уровень | Где находятся | Команда запуска | Что проверяют |
|---|---|---|---|
| Unit | `internal/calculating-core/calculating_test.go` | `go test ./internal/calculating-core` | Суммарный вес заказа, округление доплаты за вес сверх 5 кг, границу 30 кг, признак `pickup_only` и отказ при нулевом весе позиции. |
| API | `internal/adapters/httpadapter_test.go` | `go test ./internal/adapters` | HTTP-обработчик с подменой расчётчика. Проверяются некорректный JSON, передача данных в ядро, поля успешного ответа, HTTP-статусы и тела ошибок. |
| Contract | `internal/geoservice/geoserviceadapter_test.go` (C1–C4), `internal/adapters/httpadapter_test.go` (C5/C6) | `go test ./internal/geoservice ./internal/adapters` | C1–C4 проверяют формат запроса к GeoService, поддерживаемые зоны, нарушения контракта и таймаут. C5/C6 проверяют формат успешного ответа и отказа публичного API. |
| System | `tests/system/delivery_test.go` | `go test ./tests/system` | HTTP-обработчик, ядро и клиент GeoService работают вместе. Внешний GeoService заменён тестовым HTTP-сервером. Четыре сценария: бесплатная доставка `LOCAL` при сумме 5 000, доплата 50 при увеличении веса с 5 000 до 5 001 г, перегруз и `pickup_only`. |

### Пулл-реквесты и TDD

PR в порядке слияния. Все изменения обязательной части залиты в `main`.

| PR | Что сделано | Пример TDD-цикла или ключевой коммит |
|---|---|---|
| [PR 1](https://github.com/annapvasileva/order-service-testing/pull/1) | Клиент GeoService, geostub, contract-тесты C1–C4 | [Red](https://github.com/annapvasileva/order-service-testing/commit/971ee11) → [Green](https://github.com/annapvasileva/order-service-testing/commit/8cd951a) → [Refactor](https://github.com/annapvasileva/order-service-testing/commit/ecb8210) |
| [PR 3](https://github.com/annapvasileva/order-service-testing/pull/3) | HTTP-адаптер и API-тесты | [Red — тесты обработчика](https://github.com/annapvasileva/order-service-testing/commit/b71f713) → [Green — реализация обработчика](https://github.com/annapvasileva/order-service-testing/commit/00b6a43) |
| [PR 4](https://github.com/annapvasileva/order-service-testing/pull/4) | Ядро расчёта доставки и системные сценарии из [PR 2](https://github.com/annapvasileva/order-service-testing/pull/2) | [Системные тесты](https://github.com/annapvasileva/order-service-testing/commit/1f3f3ca) → [Red — каркас ядра](https://github.com/annapvasileva/order-service-testing/commit/7b1c275) → [Green — реализация расчёта](https://github.com/annapvasileva/order-service-testing/commit/74b8dbc) |
| [PR 6](https://github.com/annapvasileva/order-service-testing/pull/6) | Подключение компонентов в `main`, доработка системных тестов и валидации веса | [Подключение компонентов и тесты](https://github.com/annapvasileva/order-service-testing/commit/2b45e10) → [Исправление проверки веса](https://github.com/annapvasileva/order-service-testing/commit/d22bb8c) |
| [PR 5](https://github.com/annapvasileva/order-service-testing/pull/5) | Автоматический запуск тестов в GitHub Actions | [Добавление workflow](https://github.com/annapvasileva/order-service-testing/commit/3abc472) |

Итоговый коммит реализации: [`d69aa758b2562e00a339ebbcbfcc33aac25d2762`](https://github.com/annapvasileva/order-service-testing/commit/d69aa758b2562e00a339ebbcbfcc33aac25d2762).

Итоговый коммит: `<hash>`

### CI/CD и ограничения
CI: [GitHub Actions](.github/workflows/go-tests.yml) запускает `go test -count=1 -v ./...` для всех четырёх уровней тестов при создании и обновлении PR, а также при push в `main`. Версия Go берётся из `go.mod`; внешний GeoService для тестов не нужен. Результат запуска после публикации изменений можно посмотреть во вкладке [Actions](https://github.com/annapvasileva/order-service-testing/actions).
Известные проблемы: нет
