# Сборка, выпуск и демонстрация

## Подготовка данных

В корне репозитория один [Compose-файл](../docker-compose.yaml) описывает сервисы `tests` и `app`. Файл учётных записей монтируется только для чтения. SQLite хранит категории, заявки и комментарии в томе `helpdesk-data`. При первом старте приложение само создаёт схему и три категории. Перед запуском не нужны отдельная СУБД, миграционная команда или ручная загрузка справочника.

Демонстрационные пароли приведены в [README](../README.md#демонстрационные-учётные-записи). Для другого окружения передайте собственный `USERS_FILE` с записями как в [образце](../tests/fixtures/accounts.json). В каждой записи стабильно сохраняйте уникальные положительные ID, логин и роль. Используйте случайную 16-байтовую соль и 32-байтовый PBKDF2-HMAC-SHA256 хеш с 600 000 итераций. Соль и хеш записываются в hex. За пределами localhost требуется TLS. Сессии хранятся в процессе, после перезапуска надо войти снова.

## Режимы запуска и остановка

```sh
docker compose config --quiet
docker compose run --build --rm -T tests
docker compose up --build app
```

Сервис `tests` создаёт временную SQLite для каждого теста, печатает число проверок и возвращает код `go test`. Приложение готово, когда `curl -fsS http://127.0.0.1:8080/healthz` возвращает `{"status":"ok"}`. Если порт 8080 занят, задайте другой через `HELPDESK_PORT` и обновите адрес в командах ниже. Остановите приложение клавишами Ctrl+C и выполните `docker compose down`. При следующем запуске данные из тома доступны.

Для чистой демонстрации можно задать новое имя проекта: `export COMPOSE_PROJECT_NAME=helpdesk-demo`. Чтобы удалить данные именно этого демонстрационного проекта по окончании, выполните `docker compose down --volumes` с тем же именем проекта.

## Сценарий демонстрации

После запуска приложения откройте второй терминал. В новом томе заявки отсутствуют, поэтому первая созданная заявка имеет ID 1. Если в томе есть данные, возьмите `id` из ответа 201 и подставьте его вместо 1.

```sh
base=http://127.0.0.1:8080
login() {
  curl -fsS "$base/login" -H 'Content-Type: application/json' \
    --data "{\"username\":\"$1\",\"password\":\"$1-lab5\"}" |
    sed -n 's/.*"token":"\([0-9a-f]*\)".*/\1/p'
}
anna=$(login anna)
maria=$(login maria)
ilya=$(login ilya)
oleg=$(login oleg)
test -n "$anna" && test -n "$maria" && test -n "$ilya" && test -n "$oleg"

api() {
  token=$1
  shift
  curl -sS -i -H "Authorization: Bearer $token" -H 'Content-Type: application/json' "$@"
}
```

| Действие | Запрос | Что показать |
| --- | --- | --- |
| Отказ при входе | `curl -si "$base/login" -H 'Content-Type: application/json' --data '{"username":"anna","password":"wrong"}'` | 401, `invalid_credentials`, токена нет |
| Получить категории | `api "$anna" "$base/categories"` | 200, категория 1 «Доступ к сервисам» |
| Создать заявку | `api "$anna" "$base/tickets" --data '{"title":"Не работает VPN","description":"Ошибка подключения 691","category_id":1}'` | 201, автор 1, категория 1, статус `open`, исполнитель `null` |
| Отклонить неизвестную категорию | `api "$anna" "$base/tickets" --data '{"title":"VPN","description":"Ошибка","category_id":999}'` | 400, `invalid_request`, заявка не добавляется |
| Сравнить списки | `api "$anna" "$base/tickets"`, затем тот же запрос с `"$maria"` и `"$ilya"` | Анна и Илья видят заявку, список Марии пуст |
| Открыть карточку | `api "$anna" "$base/tickets/1"`, затем тот же запрос с `"$maria"` | Анна видит поля и `comments: []`, Мария получает 404 |
| Назначить себя | `api "$ilya" -X POST "$base/tickets/1/assign"`; повторить, затем вызвать с `"$oleg"` | У Ильи два ответа 200, исполнитель 2, статус `open`; у Олега 409 `already_assigned` |
| Проверить переходы | `api "$ilya" -X PATCH "$base/tickets/1/status" --data '{"status":"closed"}'`, затем повторить с `in_progress` | Пропуск этапа даёт 409, переход в `in_progress` — 200 |
| Добавить комментарий | `api "$anna" "$base/tickets/1/comments" --data '{"text":"VPN заработал"}'` | 201, ID, автор 1 и время. Карточка содержит сообщение |
| Закрыть заявку | `api "$ilya" -X PATCH "$base/tickets/1/status" --data '{"status":"closed"}'`, затем повторить отправку комментария | 200, статус `closed`; запись комментария даёт 409 `ticket_closed` |

Для проверки сохранности выполните `docker compose restart app`, дождитесь 200 на `GET /healthz`, заново получите `anna=$(login anna)` и сравните карточку с прочитанной до перезапуска. [Таблица требований и проверки](04-testing.md#лабораторная-6).

## Нагрузочная проверка

Запускайте с пустым томом отдельного проекта. Compose ограничивает ресурсы приложения двумя CPU и 2 ГиБ. Генератор создаёт 1000 заявок через API. Затем 10 клиентов 60 секунд запрашивают очередь специалиста и ещё 60 секунд запрашивают карточку. Время включает чтение тела ответа.

```sh
export COMPOSE_PROJECT_NAME=helpdesk-load HELPDESK_PORT=18082
docker compose up --build -d app
curl -fsS http://127.0.0.1:18082/healthz
docker compose run --build --rm -T tests go run ./scripts/loadcheck.go
docker compose down --volumes
```

## Pull request lab-6 → main

Заголовок: `release HelpDesk Go with Compose and SQLite`.

> ЛР6. Реализованы FR-1–FR-8, включая полный цикл заявки и сохранение в SQLite. Приложение и одноразовые тесты запускаются одним Compose-файлом. Проверки наследуют сценарий входа из CR-1.
>
> [Инструкция запуска и демонстрации](https://github.com/relationskat/helpdesk-go/blob/lab-6/docs/05-deployment.md) · [Таблица проверок FR-1–FR-8](https://github.com/relationskat/helpdesk-go/blob/lab-6/docs/04-testing.md#лабораторная-6)

В PR проверьте результаты `Go checks` на последнем коммите для amd64 и arm64. Оба задания запускают тесты через Compose, `go vet` и smoke. После слияния приложите результаты финальной проверки комментарием.

## Финальная проверка после слияния

Запишите SHA итогового коммита PR в `main`. Сделайте новый клон и перейдите на этот коммит.

```sh
git clone https://github.com/relationskat/helpdesk-go.git helpdesk-go-release
cd helpdesk-go-release
git switch --detach <SHA>
docker compose run --build --rm -T tests
docker compose up --build app
```

Выполните сценарий из таблицы, проверьте готовность по `GET /healthz` и число успешных тестов в выводе. После проверки остановите сервисы. Поставьте тег на проверенный SHA и укажите в комментарии к слитому PR тег, SHA, ссылку на успешный CI, количество тестов и результат проверки готовности.

```sh
git tag lab-6
git push origin refs/tags/lab-6
```
