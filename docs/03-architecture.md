# Архитектура

Общая структура и функции приложения описаны в [паспорте проекта](00-project.md#карта-функций).

## CR-1. Вход и доступ к заявкам

Схема развивает [контекстную диаграмму ЛР2](diagrams/context.png), [варианты использования](diagrams/use-cases.png) и первые шаги [последовательности создания заявки](diagrams/sequence-create.png). Показан путь HTTP-запроса в реализации ЛР5. Ниже описана архитектура выпуска ЛР6.

```mermaid
flowchart LR
    Client["Заявитель / специалист"]
    Main["main: создание зависимостей"]
    Accounts["Файл учётных записей: ID, логин, роль, соль и хеш"]
    Routes["HTTP-роутер"]
    Login["Обработчик входа"]
    Access["Проверка Bearer-токена"]
    Auth["Сервис входа и сессий"]
    Sessions["Сессии в памяти процесса"]
    TicketsHTTP["Обработчики заявок"]
    Tickets["Сервис заявок"]
    Store["Заявки и ID авторов в памяти"]

    Main -->|загрузка| Accounts
    Main -->|учётные записи| Auth
    Client -->|HTTP/JSON| Routes
    Routes -->|POST /login| Login
    Routes -->|GET /tickets и POST /tickets| Access
    Login -->|логин и пароль| Auth
    Login -->|200 с токеном и ролью или ошибка| Client
    Access -->|токен| Auth
    Auth <-->|пользователь и срок| Sessions
    Access -->|пользователь с ролью; POST только для заявителя| TicketsHTTP
    Access -->|401 или 403| Client
    TicketsHTTP -->|пользователь и поля заявки| Tickets
    Tickets <-->|запись с автором или чтение списка| Store
    TicketsHTTP -->|результат HTTP| Client
```

| Компонент | Изменение по CR-1 |
| --- | --- |
| [main.go](../src/cmd/helpdesk/main.go), [config/accounts.go](../src/internal/config/accounts.go) | Загрузить учётные записи, создать сервис сессий и передать его HTTP-серверу. |
| [router.go](../src/internal/api/http/router.go), [auth.go в HTTP-слое](../src/internal/api/http/auth.go) | Зарегистрировать вход, обернуть маршруты заявок проверкой сессии и права на создание. |
| [auth.go в сервисном слое](../src/internal/service/auth.go) | Проверять пароль, выдавать токен и сверять срок сессии. |
| [Обработчик заявок](../src/internal/api/http/tickets.go), [сервис заявок](../src/internal/service/tickets.go) | Передавать автора из сессии при создании, фильтровать список для заявителя. |
| [Модель заявки](../src/internal/domain/ticket.go), [memory.go в ЛР5](https://github.com/relationskat/helpdesk-go/blob/3b17d907666bdffd5218eca7bb1ebaf485c540ea/src/internal/store/memory.go) | Сохранять ID автора вместе с заявкой. |

Связанный [разбор CR-1](02-validation.md#cr-1-вход-и-применение-роли-из-сессии).

## Выпуск ЛР6

Выпуск сохраняет проверку Bearer и ролей из CR-1. Для остальных действий HTTP-роутер передаёт роль и ID из сессии, а сервис проверяет переходы статусов, назначение и условия комментариев. SQLite хранит заявки и комментарии в томе, определённом в Compose. [Роутер](../src/internal/api/http/router.go) · [Сервис заявок](../src/internal/service/tickets.go) · [SQLite](../src/internal/store/sqlite.go) · [Схема SQLite](../src/internal/store/schema.sql).

```mermaid
flowchart LR
    Client["Клиент curl с Bearer"] --> API["HTTP: маршруты и JSON"]
    API --> Auth["Роль и ID из сессии в памяти"]
    API --> Service["Сервис заявок"]
    Service --> DB["SQLite: категории, заявки, комментарии"]
    DB --> Volume["Том Compose helpdesk-data"]
```
