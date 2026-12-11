# Контракт интерфейса создания заявки

Версия **2.0**, выпуск ЛР6. Операция `POST /tickets` реализует [FR-2 / US-2](01-requirements.md#us-2-создание-заявки). [Контракт версии 1.0 в ЛР3](https://github.com/relationskat/helpdesk-go/blob/e68a060d3f52929bffe4d388947e8ce00837193f/docs/interface-contract.md) и [уточнение CR-1 в ЛР5](02-validation.md#cr-1-вход-и-применение-роли-из-сессии) описывают предыдущие версии.

## Вызов

Клиент входит через `POST /login` с ролью заявителя и передаёт `Authorization: Bearer <token>` и `Content-Type: application/json`. Тело содержит один JSON-объект, максимум 4096 байт.

| Поле | Тип | Условие |
| --- | --- | --- |
| `title` | string | Непустой заголовок после удаления внешних пробелов |
| `description` | string | Непустое описание после удаления внешних пробелов |
| `category_id` | integer | Существующий ID, доступный через `GET /categories` |

ID автора берётся из сессии. Сервер сохраняет одну заявку с уникальным ID, возвращает **201 Created**, `Content-Type: application/json` и объект заявки. Для пустой БД и первого запроса из примера результат выглядит так:

```json
{"id":1,"title":"Не работает VPN","description":"Ошибка подключения 691","category_id":1,"author_id":1,"assignee_id":null,"status":"open"}
```

## Ошибки

Ответы имеют формат `{"error":"код"}`. Все отказы оставляют БД без изменений.

| HTTP | Код | Условие |
| --- | --- | --- |
| 400 | `invalid_request` | Неверный или лишний JSON, неизвестное или пустое поле, отсутствующая категория |
| 401 | `unauthorized` | Токен отсутствует, неизвестен или истёк |
| 403 | `forbidden` | В сессии роль специалиста |
| 413 | `payload_too_large` | Тело превышает 4096 байт |

## Примеры

Запустите приложение, получите токен Анны и сохраните его в `anna` по [инструкции](05-deployment.md#сценарий-демонстрации).

```sh
curl -i http://127.0.0.1:8080/tickets \
  -H "Authorization: Bearer $anna" -H 'Content-Type: application/json' \
  --data '{"title":"  Не работает VPN  ","description":"Ошибка подключения 691","category_id":1}'

curl -i http://127.0.0.1:8080/tickets \
  -H "Authorization: Bearer $anna" -H 'Content-Type: application/json' \
  --data '{"title":"   ","description":"Ошибка подключения 691","category_id":1}'
```

Первый вызов возвращает 201 и добавляет заявку. Второй возвращает 400 и `{"error":"invalid_request"}`. `GET /tickets` с тем же токеном сохраняет только результат первого вызова в пустой до примера базе. [Тесты T-1 и T-2](../src/internal/api/http/tickets_test.go) проверяют ответы, отсутствие записи и сохранение следующего ID.
