# Матрица прав доступа

## Правила формирования ожидаемых кодов:
- `anon` → `401`
- чужой тенант / невидимый объект → `404`
- недостаточная роль → `403`
- разрешено → `200` / `201` / `204`

## Пользователи

| persona | роль | метод | путь | объект | ожидается |
|---------|------|-------|------|--------|-----------|
| anon | - | GET | /users/me | - | 401 |
| alice | owner | GET | /users/me | - | 200 |
| carol | member | GET | /users/me | - | 200 |
| anon | - | PATCH | /users/me | - | 401 |
| carol | member | PATCH | /users/me | {name, bio} | 200 |
| carol | member | PATCH | /users/me | {role: owner} | 200 (но роль НЕ меняется) |
| anon | - | GET | /users | - | 401 |
| alice | owner | GET | /users | свой тенант | 200 (без секретов) |
| bob | manager | GET | /users | свой тенант | 200 (без секретов) |
| carol | member | GET | /users | свой тенант | 403 |
| dave | guest | GET | /users | свой тенант | 403 |
| anon | - | GET | /users/{id} | - | 401 |
| alice | owner | GET | /users/1 | свой тенант | 200 (без секретов) |
| bob | manager | GET | /users/1 | свой тенант | 200 (без секретов) |
| carol | member | GET | /users/1 | свой тенант, не себя | 404 |
| carol | member | GET | /users/3 | свой тенант, себя | 200 (без секретов) |
| carol | member | GET | /users/5 | чужой тенант | 404 |
| anon | - | POST | /users | - | 401 |
| alice | owner | POST | /users | {role: manager} | 201 |
| alice | owner | POST | /users | {role: owner} | 400 |
| alice | owner | POST | /users | {tenant_id: 2} | 201 (но tenant_id=1) |
| bob | manager | POST | /users | - | 403 |
| carol | member | POST | /users | - | 403 |

## Проекты

| persona | роль | метод | путь | объект | ожидается |
|---------|------|-------|------|--------|-----------|
| anon | - | GET | /projects | - | 401 |
| alice | owner | GET | /projects | - | 200 (только видимые) |
| carol | member | GET | /projects | - | 200 (только видимые) |
| anon | - | GET | /projects/{id} | - | 401 |
| alice | owner | GET | /projects/1 | свой тенант, виден | 200 |
| carol | member | GET | /projects/1 | свой тенант, участник | 200 |
| carol | member | GET | /projects/2 | свой тенант, не участник | 404 |
| bob | manager | GET | /projects/3 | чужой тенант | 404 |
| anon | - | POST | /projects | - | 401 |
| alice | owner | POST | /projects | {name, description} | 201 |
| bob | manager | POST | /projects | {name, description} | 201 |
| carol | member | POST | /projects | - | 403 |
| anon | - | PATCH | /projects/{id} | - | 401 |
| alice | owner | PATCH | /projects/1 | {name} | 200 |
| bob | manager | PATCH | /projects/1 | {name} | 200 |
| carol | member | PATCH | /projects/1 | {name} | 403 |
| anon | - | PUT | /projects/{id} | - | 401 |
| alice | owner | PUT | /projects/1 | {name, description} | 200 |
| bob | manager | PUT | /projects/1 | {name, description} | 200 |
| carol | member | PUT | /projects/1 | {name, description} | 403 |
| anon | - | DELETE | /projects/{id} | - | 401 |
| alice | owner | DELETE | /projects/1 | свой тенант | 204 |
| bob | manager | DELETE | /projects/1 | свой тенант | 403 |
| carol | member | DELETE | /projects/1 | участник | 403 |
| dave | guest | DELETE | /projects/1 | участник | 403 |
| erin | owner | DELETE | /projects/1 | чужой тенант | 404 |
| anon | - | POST | /projects/{id}/members | - | 401 |
| alice | owner | POST | /projects/1/members | {user_id: 3} | 200 |
| bob | manager | POST | /projects/1/members | {user_id: 3} | 200 |
| carol | member | POST | /projects/1/members | - | 403 |
| alice | owner | POST | /projects/1/members | {user_id: 5} | 400 (чужой тенант) |

## Задачи

| persona | роль | метод | путь | объект | ожидается |
|---------|------|-------|------|--------|-----------|
| anon | - | GET | /projects/{id}/tasks | - | 401 |
| alice | owner | GET | /projects/1/tasks | виден | 200 |
| carol | member | GET | /projects/1/tasks | участник | 200 |
| carol | member | GET | /projects/2/tasks | не участник | 404 |
| anon | - | POST | /projects/{id}/tasks | - | 401 |
| alice | owner | POST | /projects/1/tasks | {title} | 201 |
| bob | manager | POST | /projects/1/tasks | {title} | 201 |
| carol | member | POST | /projects/1/tasks | {title} | 201 |
| dave | guest | POST | /projects/1/tasks | {title} | 403 |
| carol | member | POST | /projects/1/tasks | {assignee_id: 5} | 400 (чужой тенант) |
| anon | - | GET | /tasks/{id} | - | 401 |
| alice | owner | GET | /tasks/1 | проект виден | 200 |
| carol | member | GET | /tasks/1 | проект виден | 200 |
| carol | member | GET | /tasks/4 | чужой тенант | 404 |
| bob | manager | GET | /tasks/4 | чужой тенант | 404 |
| anon | - | PATCH | /tasks/{id} | - | 401 |
| alice | owner | PATCH | /tasks/1 | {title} | 200 |
| bob | manager | PATCH | /tasks/1 | {title} | 200 |
| carol | member | PATCH | /tasks/1 | {title} (она assignee) | 200 |
| carol | member | PATCH | /tasks/2 | {title} (не author/assignee) | 403 |
| dave | guest | PATCH | /tasks/1 | {title} | 403 |
| carol | member | PATCH | /tasks/1 | {tenant_id: 2} | 200 (но tenant_id НЕ меняется) |

## Комментарии

| persona | роль | метод | путь | объект | ожидается |
|---------|------|-------|------|--------|-----------|
| anon | - | GET | /tasks/{id}/comments | - | 401 |
| alice | owner | GET | /tasks/1/comments | проект виден | 200 |
| carol | member | GET | /tasks/1/comments | проект виден | 200 |
| anon | - | POST | /tasks/{id}/comments | - | 401 |
| alice | owner | POST | /tasks/1/comments | {text} | 201 |
| bob | manager | POST | /tasks/1/comments | {text} | 201 |
| carol | member | POST | /tasks/1/comments | {text} | 201 |
| dave | guest | POST | /tasks/1/comments | {text} | 403 |

## Отчёты и админ

| persona | роль | метод | путь | объект | ожидается |
|---------|------|-------|------|--------|-----------|
| anon | - | GET | /reports/project/{id} | - | 401 |
| alice | owner | GET | /reports/project/1 | виден | 200 |
| carol | member | GET | /reports/project/1 | участник | 200 |
| carol | member | GET | /reports/project/2 | не участник | 404 |
| bob | manager | GET | /reports/project/3 | чужой тенант | 404 |
| anon | - | GET | /admin/stats | - | 401 |
| alice | owner | GET | /admin/stats | - | 200 (только Acme) |
| erin | owner | GET | /admin/stats | - | 200 (только Globex) |
| bob | manager | GET | /admin/stats | - | 403 |
| carol | member | GET | /admin/stats | - | 403 |