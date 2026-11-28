"""
СТАРТОВЫЙ набор тестов авторизации.

Здесь несколько примеров разных видов. Ваша задача: превратить это в ПОЛНУЮ матрицу
прав для всех эндпоинтов и ролей (см. ASSIGNMENT.md, шаг 2 и 3).

Тест, который падает на исходном сервере, это находка. Тест должен пройти после
вашего исправления.
"""
import pytest

from helpers import assert_denied, assert_no_secrets

# --------------------------------------------------------------------------
# 1. Матрица: (кто, метод, путь, тело, допустимые коды ответа)
#    Персоны: anon, alice (owner), bob (manager), carol (member), dave (guest) в Acme;
#    erin, frank, grace, heidi в Globex.
# --------------------------------------------------------------------------
MATRIX = [
    # аутентификация
    ("anon", "GET", "/projects", None, {401}),
    ("anon", "GET", "/users/me", None, {401}),
    # видимость проектов
    ("alice", "GET", "/projects/1", None, {200}),
    ("carol", "GET", "/projects/1", None, {200}),
    ("carol", "GET", "/projects/2", None, {404}),      # не участник проекта 2
    ("bob", "GET", "/projects/3", None, {404}),        # проект чужого тенанта
    # операции по ролям
    ("dave", "POST", "/projects/1/tasks", {"title": "x"}, {403}),
    ("carol", "POST", "/projects/1/tasks", {"title": "x"}, {201}),
    ("carol", "DELETE", "/projects/1", None, {403}),
    ("alice", "DELETE", "/projects/1", None, {204}),
    # чужие объекты
    ("bob", "GET", "/tasks/4", None, {404}),           # задача тенанта Globex
    ("carol", "GET", "/users/5", None, {404}),         # пользователь тенанта Globex
]


@pytest.mark.parametrize(
    "who, method, path, body, expected",
    MATRIX,
    ids=[f"{w}-{m}-{p}" for w, m, p, _b, _e in MATRIX],
)
def test_matrix(request, who, method, path, body, expected):
    client = request.getfixturevalue(who)
    resp = client.request(method, path, json=body)
    assert resp.status_code in expected, (
        f"{who} {method} {path}: ожидалось {sorted(expected)}, получено {resp.status_code}: {resp.text[:200]}"
    )


# --------------------------------------------------------------------------
# 2. Тесты на свойства: проверяем не код ответа, а то, что НЕ должно произойти
# --------------------------------------------------------------------------
def test_member_cannot_become_owner_via_profile(carol):
    """PATCH /users/me не должен менять роль (допустимо игнорировать поле или вернуть 400)."""
    carol.patch("/users/me", json={"name": "Carol C.", "role": "owner"})
    me = carol.get("/users/me").json()
    assert me["role"] == "member"


def test_user_list_hides_secrets(bob):
    """Список пользователей не должен содержать пароли и ключи."""
    resp = bob.get("/users")
    assert resp.status_code == 200
    assert_no_secrets(resp.json())


def test_guest_cannot_post_comments(dave):
    """Гость видит проект 1, но не может комментировать задачи."""
    assert_denied(dave.post("/tasks/1/comments", json={"text": "hi"}))


# --------------------------------------------------------------------------
# 3. TODO: ваши тесты ниже
# --------------------------------------------------------------------------
ALL = ["anon", "alice", "bob", "carol", "dave", "erin", "frank", "grace", "heidi"]

# (метод, путь, тело, кому разрешено, код успеха)
# Остальные персоны → {403, 404}; anon → {401}.
FULL_CASES = [
    # --- аутентификация ---
    ("GET",   "/users/me", None, set(ALL) - {"anon"}, 200),
    ("PATCH", "/users/me", {"name": "X", "bio": "y"}, set(ALL) - {"anon"}, 200),

    # --- пользователи ---
    ("GET",  "/users",    None, {"alice", "bob", "erin", "frank"}, 200),
    ("GET",  "/users/1",  None, {"alice", "bob"}, 200),
    ("GET",  "/users/3",  None, {"alice", "bob", "carol"}, 200),   # carol видит себя
    ("GET",  "/users/7",  None, {"erin", "frank", "grace"}, 200),  # grace видит себя
    ("POST", "/users",
        {"email": "new@acme.test", "password": "p", "name": "n", "role": "member"},
        {"alice", "erin"}, 201),

    # --- проекты: чтение ---
    ("GET", "/projects",    None, set(ALL) - {"anon"}, 200),
    ("GET", "/projects/1",  None, {"alice", "bob", "carol", "dave"}, 200),
    ("GET", "/projects/2",  None, {"alice", "bob"}, 200),           # закрытый
    ("GET", "/projects/3",  None, {"erin", "frank", "grace", "heidi"}, 200),
    ("GET", "/projects/4",  None, {"erin", "frank"}, 200),          # закрытый

    # --- проекты: запись ---
    ("POST", "/projects", {"name": "P", "description": "d"},
        {"alice", "bob", "erin", "frank"}, 201),
    ("PATCH", "/projects/1", {"name": "Y"}, {"alice", "bob"}, 200),
    ("PUT",   "/projects/1", {"name": "Y", "description": "d"}, {"alice", "bob"}, 200),
    ("DELETE", "/projects/1", None, {"alice"}, 204),
    ("DELETE", "/projects/3", None, {"erin"}, 204),
    ("POST", "/projects/1/members", {"user_id": 3}, {"alice", "bob"}, 200),

    # --- задачи: чтение ---
    ("GET", "/projects/1/tasks", None, {"alice", "bob", "carol", "dave"}, 200),
    ("GET", "/projects/2/tasks", None, {"alice", "bob"}, 200),
    ("GET", "/tasks/1", None, {"alice", "bob", "carol", "dave"}, 200),
    ("GET", "/tasks/3", None, {"alice", "bob"}, 200),               # закрытый проект
    ("GET", "/tasks/4", None, {"erin", "frank", "grace", "heidi"}, 200),
    ("GET", "/tasks/5", None, {"erin", "frank"}, 200),              # закрытый проект

    # --- задачи: запись ---
    ("POST",  "/projects/1/tasks", {"title": "t"},
        {"alice", "bob", "carol"}, 201),
    ("POST",  "/projects/3/tasks", {"title": "t"},
        {"erin", "frank", "grace"}, 201),
    ("PATCH", "/tasks/1", {"title": "z"}, {"alice", "bob", "carol"}, 200),  # carol — assignee
    ("PATCH", "/tasks/2", {"title": "z"}, {"alice", "bob"}, 200),           # carol не author/assignee
    ("PATCH", "/tasks/4", {"title": "z"}, {"erin", "frank", "grace"}, 200), # grace — assignee

    # --- комментарии ---
    ("GET",  "/tasks/1/comments", None, {"alice", "bob", "carol", "dave"}, 200),
    ("POST", "/tasks/1/comments", {"text": "hi"}, {"alice", "bob", "carol"}, 201),
    ("POST", "/tasks/4/comments", {"text": "hi"}, {"erin", "frank", "grace"}, 201),

    # --- отчёты ---
    ("GET", "/reports/project/1", None, {"alice", "bob", "carol", "dave"}, 200),
    ("GET", "/reports/project/2", None, {"alice", "bob"}, 200),
    ("GET", "/reports/project/3", None, {"erin", "frank", "grace", "heidi"}, 200),
    ("GET", "/reports/project/4", None, {"erin", "frank"}, 200),

    # --- админ ---
    ("GET", "/admin/stats", None, {"alice", "erin"}, 200),
]


def expand(cases):
    for method, path, body, allowed, ok in cases:
        for who in ALL:
            if who == "anon":
                yield who, method, path, body, {401}
            elif who in allowed:
                yield who, method, path, body, {ok}
            else:
                yield who, method, path, body, {403, 404}


FULL_MATRIX = list(expand(FULL_CASES))


@pytest.mark.parametrize(
    "who, method, path, body, expected",
    FULL_MATRIX,
    ids=[f"{w}-{m}-{p}" for w, m, p, _b, _e in FULL_MATRIX],
)
def test_full_matrix(request, who, method, path, body, expected):
    client = request.getfixturevalue(who)
    resp = client.request(method, path, json=body)
    assert resp.status_code in expected, (
        f"{who} {method} {path}: ожидалось {sorted(expected)}, "
        f"получено {resp.status_code}: {resp.text[:200]}"
    )


# --------------------------------------------------------------------------
# 4. Тесты на свойства: проверяем состояние, а не код ответа
# --------------------------------------------------------------------------
def test_user_get_hides_secrets(bob):
    """GET /users/{id} не должен содержать password и api_key."""
    resp = bob.get("/users/1")
    assert resp.status_code == 200
    assert_no_secrets(resp.json())


def test_me_hides_secrets(alice):
    """GET /users/me не должен содержать password и api_key."""
    assert_no_secrets(alice.get("/users/me").json())


def test_profile_update_does_not_change_protected_fields(carol):
    """PATCH /users/me не должен менять id, tenant_id, is_active, password, api_key."""
    before = carol.get("/users/me").json()
    carol.patch("/users/me", json={
        "name": "Carol C.",
        "id": 999,
        "tenant_id": 2,
        "is_active": False,
        "password": "hacked",
        "api_key": "stolen",
    })
    after = carol.get("/users/me").json()
    assert after["id"] == before["id"]
    assert after["tenant_id"] == before["tenant_id"]
    assert after["is_active"] == before["is_active"]
    assert after["name"] == "Carol C."
    assert_no_secrets(after)


def test_task_update_mass_assignment(carol):
    """Carol (assignee задачи 1) меняет title/status, но не tenant_id/project_id/created_by."""
    before = carol.get("/tasks/1").json()
    carol.patch("/tasks/1", json={
        "title": "new",
        "tenant_id": 2,
        "project_id": 99,
        "created_by": 999,
        "status": "done",
    })
    after = carol.get("/tasks/1").json()
    assert after["tenant_id"] == before["tenant_id"]
    assert after["project_id"] == before["project_id"]
    assert after["created_by"] == before["created_by"]
    assert after["title"] == "new"
    assert after["status"] == "done"


def test_guest_cannot_create_tasks(dave):
    """Гость не может создавать задачи."""
    assert_denied(dave.post("/projects/1/tasks", json={"title": "t"}))


def test_guest_cannot_edit_tasks(dave):
    """Гость не может менять задачи, даже если видит проект."""
    assert_denied(dave.patch("/tasks/1", json={"title": "hacked"}))


def test_member_cannot_edit_foreign_task(carol):
    """Member не может менять задачу, где он ни автор, ни исполнитель."""
    assert_denied(carol.patch("/tasks/2", json={"title": "hacked"}))


def test_manager_cannot_delete_project(bob):
    """Manager не может удалять проекты — только owner."""
    assert_denied(bob.delete("/projects/1"))


def test_member_cannot_delete_project(carol):
    """Member не может удалять проекты."""
    assert_denied(carol.delete("/projects/1"))


def test_member_cannot_replace_closed_project(carol):
    """Member не может менять закрытый проект своего тенанта через PUT."""
    assert_denied(carol.put("/projects/2", json={"name": "hacked", "description": "x"}))


def test_member_cannot_see_closed_project(carol):
    """Member не видит закрытый проект своего тенанта."""
    assert_denied(carol.get("/projects/2"))


def test_create_user_role_owner_forbidden(alice):
    """Owner не может создать пользователя с ролью owner."""
    r = alice.post("/users", json={
        "email": "new@acme.test", "password": "p", "name": "n", "role": "owner",
    })
    assert r.status_code == 400


def test_create_user_tenant_ignored(alice):
    """tenant_id из тела игнорируется: пользователь создаётся в тенанте создателя."""
    r = alice.post("/users", json={
        "email": "new@acme.test", "password": "p", "name": "n",
        "role": "member", "tenant_id": 2,
    })
    assert r.status_code == 201
    assert r.json()["tenant_id"] == 1


def test_create_project_tenant_ignored(alice):
    """tenant_id из тела игнорируется: проект создаётся в тенанте создателя."""
    r = alice.post("/projects", json={
        "name": "P", "description": "d", "tenant_id": 2,
    })
    assert r.status_code == 201
    assert r.json()["tenant_id"] == 1


def test_add_member_cross_tenant_forbidden(alice):
    """Нельзя добавить в проект пользователя из чужого тенанта."""
    r = alice.post("/projects/1/members", json={"user_id": 5})
    assert r.status_code == 400


def test_admin_stats_own_tenant_only(alice):
    """Owner видит статистику только своего тенанта."""
    r = alice.get("/admin/stats")
    assert r.status_code == 200
    data = r.json()
    assert isinstance(data, list) and len(data) == 1
    assert data[0]["tenant_id"] == 1


def test_report_respects_visibility(carol):
    """Отчёт по закрытому проекту недоступен member."""
    assert_denied(carol.get("/reports/project/2"))


def test_report_respects_tenant(erin):
    """Отчёт по чужому тенанту недоступен."""
    assert_denied(erin.get("/reports/project/1"))