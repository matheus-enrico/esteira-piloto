from fastapi.testclient import TestClient

from app.main import app

cliente = TestClient(app)


def test_responde_que_esta_no_ar() -> None:
    resposta = cliente.get("/saude")

    assert resposta.status_code == 200
    assert resposta.json() == {"situacao": "ok"}
