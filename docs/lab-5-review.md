# Pull request ЛР5 · lab-5 → main

**Заголовок:** `implement login and role-based ticket access for CR-1`

## Описание PR

Вариант 1А, CR-1. [Запрос на изменение](https://github.com/relationskat/helpdesk-go/blob/lab-5/docs/issues/cr-1.md) · [разбор CR-1](https://github.com/relationskat/helpdesk-go/blob/lab-5/docs/02-validation.md#cr-1-вход-и-применение-роли-из-сессии) · [схема](https://github.com/relationskat/helpdesk-go/blob/lab-5/docs/03-architecture.md#cr-1-вход-и-доступ-к-заявкам).

На исходном коммите `3999cb675b869314ec38f76ea5f7d1ebd4477d14` US-1 прерывался на передаче логина и пароля. Запущенное приложение возвращало 404 на `POST /login`, хотя `GET /healthz` отвечал 200. По уточнению FR-1 вход с корректными данными должен выдавать 200, токен и роль; неверный пароль должен давать 401 без сессии.

Реализован [вход](https://github.com/relationskat/helpdesk-go/blob/lab-5/src/internal/api/http/auth.go) с [серверными сессиями](https://github.com/relationskat/helpdesk-go/blob/lab-5/src/internal/service/auth.go). Заявитель создаёт и просматривает свои заявки, специалист просматривает всю очередь. Изменения в [контракте POST /tickets](https://github.com/relationskat/helpdesk-go/blob/lab-5/docs/interface-contract.md#51-ошибки-доступа) описывают токен и ошибки доступа.

[HTTP-тесты входа и прав](https://github.com/relationskat/helpdesk-go/blob/lab-5/src/internal/api/http/auth_test.go) · [проверка отсутствия сессии после отказа](https://github.com/relationskat/helpdesk-go/blob/lab-5/src/internal/service/auth_test.go) · [регрессия создания заявки](https://github.com/relationskat/helpdesk-go/blob/lab-5/src/internal/api/http/tickets_test.go) · [протокол ЛР5](https://github.com/relationskat/helpdesk-go/blob/lab-5/docs/04-testing.md#лабораторная-5).

## Индивидуальная проверка и сдача

- Перед публикацией PR открыть [форму GitHub](https://github.com/relationskat/helpdesk-go/issues/new?title=CR-1.%20%D0%92%D1%85%D0%BE%D0%B4%20%D0%B8%20%D0%BF%D1%80%D0%B8%D0%BC%D0%B5%D0%BD%D0%B5%D0%BD%D0%B8%D0%B5%20%D1%80%D0%BE%D0%BB%D0%B8%20%D0%B8%D0%B7%20%D1%81%D0%B5%D1%81%D1%81%D0%B8%D0%B8&labels=change-request), вставить [текст CR-1](issues/cr-1.md) и опубликовать issue с меткой `change-request`. Добавить URL опубликованного issue в описание PR.
- После отправки коммита открыть PR из `lab-5` в `main`. Проверить для последнего коммита workflow **Go checks** из ЛР4. В нём должны пройти **Run tests** и **Static analysis**. Добавить ссылку на прогон в описание PR.
- Для защиты показать `POST /login`, проверку токена в `authHandler.require` и выбор заявок в `ticketsService.List`. Объяснить выбор серверной сессии при хранении данных в одном процессе.
- После слияния поставить тег `lab-5` на итоговый коммит `main` и отправить тег в репозиторий.
