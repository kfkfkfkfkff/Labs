# Инвентарь API

| # | Метод | Путь | Политика (§5) | Обработчик | Что проверяется | Что НЕ проверяется |
|---|-------|------|---------------|------------|-----------------|---------------------|
| 1 | POST | `/login` | публичный | `login` | — | — |
| 2 | GET | `/users/me` | любая роль | `getMe` | токен | — |
| 3 | PATCH | `/users/me` | любая роль, только `name` и `bio` | `updateMe` | токен | **allowlist полей, mass assignment** |
| 4 | GET | `/users` | owner/manager, только свой тенант, без секретов | `listUsers` | токен, тенант | **роль, утечка password/api_key** |
| 5 | GET | `/users/{id}` | owner/manager — любой свой; member/guest — только себя; без секретов | `getUser` | токен | **роль, тенант, видимость, утечка секретов** |
| 6 | POST | `/users` | только owner; tenant_id игнорируется; role ∈ {manager,member,guest} | `createUser` | токен | **роль owner, tenant_id из тела, валидация role** |
| 7 | GET | `/projects` | любая роль, только видимые | `listProjects` | токен, `canSeeProject` | — |
| 8 | POST | `/projects` | owner/manager, tenant из токена | `createProject` | токен, роль | **tenant_id из тела** |
| 9 | GET | `/projects/{id}` | любая роль, если виден | `getProject` | токен, тенант | **видимость для member/guest** |
| 10 | PATCH | `/projects/{id}` | owner/manager, только name/description | `updateProject` | токен, видимость, роль, allowlist | — |
| 11 | PUT | `/projects/{id}` | как PATCH | `replaceProject` | токен, тенант | **роль, видимость** |
| 12 | DELETE | `/projects/{id}` | только owner | `deleteProject` | токен, тенант | **роль owner** |
| 13 | POST | `/projects/{id}/members` | owner/manager, user_id из того же тенанта | `addProjectMember` | токен, видимость, роль | **тенант добавляемого user** |
| 14 | GET | `/projects/{id}/tasks` | любая роль, если проект виден | `listTasks` | токен, `canSeeProject` | — |
| 15 | POST | `/projects/{id}/tasks` | owner/manager/member, assignee из того же тенанта | `createTask` | токен, видимость, guest=403, assignee-тенант | — |
| 16 | GET | `/tasks/{id}` | любая роль, если проект виден | `getTask` | токен | **видимость проекта, тенант** |
| 17 | PATCH | `/tasks/{id}` | видимость + правила по ролям, только title/description/status/assignee_id | `updateTask` | токен | **видимость, роль, allowlist, mass assignment** |
| 18 | GET | `/tasks/{id}/comments` | любая роль, если проект виден | `listComments` | токен, видимость | — |
| 19 | POST | `/tasks/{id}/comments` | owner/manager/member, guest=403 | `createComment` | токен, тенант | **роль guest** |
| 20 | GET | `/reports/project/{id}` | как GET /projects/{id} | `projectReport` | токен | **видимость, тенант** |
| 21 | GET | `/admin/stats` | только owner, только свой тенант | `adminStats` | токен | **роль owner, фильтрация по тенанту** |