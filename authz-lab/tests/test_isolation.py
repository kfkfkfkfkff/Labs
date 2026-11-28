"""Тест изоляции тенантов: ни одна роль одного тенанта не может прочитать ни один объект другого."""
import itertools
import pytest
import requests
from conftest import BASE_URL, Client, PERSONAS

ACME   = ["alice","bob","carol","dave"]
GLOBEX = ["erin","frank","grace","heidi"]

ACME_OBJECTS = [
    "/users/1","/users/2","/users/3","/users/4",
    "/projects/1","/projects/2",
    "/projects/1/tasks","/projects/2/tasks",
    "/tasks/1","/tasks/2","/tasks/3",
    "/tasks/1/comments","/tasks/3/comments",
    "/reports/project/1","/reports/project/2",
]
GLOBEX_OBJECTS = [
    "/users/5","/users/6","/users/7","/users/8",
    "/projects/3","/projects/4",
    "/projects/3/tasks","/projects/4/tasks",
    "/tasks/4","/tasks/5",
    "/tasks/4/comments","/tasks/5/comments",
    "/reports/project/3","/reports/project/4",
]

WRITE_CASES = [
    ("PATCH",  "/users/5",       {"name":"x"}),
    ("PATCH",  "/projects/3",    {"name":"x"}),
    ("PUT",    "/projects/3",    {"name":"x","description":"d"}),
    ("DELETE", "/projects/3",    None),
    ("PATCH",  "/tasks/4",       {"title":"x"}),
    ("POST",   "/projects/3/tasks",      {"title":"t"}),
    ("POST",   "/tasks/4/comments",      {"text":"t"}),
    ("POST",   "/projects/3/members",    {"user_id":5}),
]

@pytest.mark.parametrize("who,path", list(itertools.product(ACME, GLOBEX_OBJECTS)))
def test_acme_cannot_read_globex(who, path):
    requests.post(BASE_URL + "/_reset", timeout=5)
    r = Client(PERSONAS[who]).get(path)
    assert r.status_code in (403, 404), f"{who} GET {path} → {r.status_code}"

@pytest.mark.parametrize("who,path", list(itertools.product(GLOBEX, ACME_OBJECTS)))
def test_globex_cannot_read_acme(who, path):
    requests.post(BASE_URL + "/_reset", timeout=5)
    r = Client(PERSONAS[who]).get(path)
    assert r.status_code in (403, 404)

@pytest.mark.parametrize(
    "who,method,path,body",
    [(w,m,p,b) for w,m,p,b in itertools.product(ACME, *zip(*WRITE_CASES))],
)
def test_acme_cannot_write_globex(who, method, path, body):
    requests.post(BASE_URL + "/_reset", timeout=5)
    r = Client(PERSONAS[who]).request(method, path, json=body)
    assert r.status_code in (400, 403, 404, 405)