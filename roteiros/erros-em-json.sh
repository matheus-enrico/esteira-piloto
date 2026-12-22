#!/usr/bin/env bash
# Devolve todo erro em JSON em português (404, 405 com Allow, 413 acima de 4 KB, 422 e texto inválido) e deixa /saude sem X-Pessoa.
set -euo pipefail

python3 - "$URL_API" <<'PY'
import http.client, json, sys, urllib.parse

url = urllib.parse.urlsplit(sys.argv[1])
host = url.hostname or "localhost"
port = url.port or (443 if url.scheme == "https" else 80)

def pedir(metodo, caminho, cabecalhos=None, corpo=b""):
    conn = http.client.HTTPConnection(host, port, timeout=10)
    try:
        conn.request(metodo, caminho, body=corpo, headers=cabecalhos or {})
        resp = conn.getresponse()
        dados = resp.read().decode("utf-8", errors="replace")
        return resp.status, resp.getheader("Content-Type"), resp.getheader("Allow"), dados
    finally:
        conn.close()

def conferir_erro(metodo, caminho, status_esperado, erro_esperado=None, cabecalhos=None, corpo=b""):
    st, ctype, allow, texto = pedir(metodo, caminho, cabecalhos, corpo)
    assert st == status_esperado, f"{metodo} {caminho}: esperava {status_esperado}, veio {st} {texto!r}"
    assert ctype == "application/json", f"{metodo} {caminho}: Content-Type {ctype!r}"
    obj = json.loads(texto)
    assert isinstance(obj.get("erro"), str) and obj["erro"], f"{metodo} {caminho}: sem erro em JSON: {obj!r}"
    if erro_esperado is not None:
        assert obj["erro"] == erro_esperado, f"{metodo} {caminho}: erro {obj['erro']!r}, esperava {erro_esperado!r}"
    return allow

# /saude não exige X-Pessoa.
st, ctype, _, texto = pedir("GET", "/saude")
assert st == 200 and ctype == "application/json" and json.loads(texto) == {"situacao": "ok"}, (st, ctype, texto)

# Rota inexistente: 404 em JSON.
conferir_erro("GET", "/nada", 404, "rota não encontrada")

# Método não permitido: 405 em JSON com Allow.
allow = conferir_erro("PUT", "/reservas", 405, cabecalhos={"X-Pessoa": "ana"})
assert allow == "GET, HEAD, POST", allow

# Corpo acima de 4 KB: 413 em JSON, inclusive JSON válido seguido de espaços e em GET.
valido = b'{"sala":"azul","inicio":"2027-03-10T09:00","fim":"2027-03-10T10:00"}'
grande = valido + b" " * 5000
conferir_erro("POST", "/reservas", 413, "corpo maior que 4 KB",
              {"X-Pessoa": "ana", "Content-Type": "application/json"}, grande)
conferir_erro("GET", "/reservas", 413, "corpo maior que 4 KB",
              {"X-Pessoa": "ana"}, b" " * 5000)

# Corpo não JSON ou com campo de tipo errado: 422 em JSON.
conferir_erro("POST", "/reservas", 422, cabecalhos={"X-Pessoa": "ana", "Content-Type": "application/json"}, corpo=b"nao-json")
conferir_erro("POST", "/reservas", 422, cabecalhos={"X-Pessoa": "ana", "Content-Type": "application/json"},
              corpo=b'{"sala":123,"inicio":"2027-03-10T09:00","fim":"2027-03-10T10:00"}')

# Texto inválido em sala, dia e id nunca dá 500 e sai em JSON.
conferir_erro("GET", "/salas/%ff/livres?dia=2027-03-10", 404, cabecalhos={"X-Pessoa": "ana"})
conferir_erro("GET", "/salas/azul/livres?dia=%ff", 422, cabecalhos={"X-Pessoa": "ana"})
conferir_erro("DELETE", "/reservas/%ff", 404, cabecalhos={"X-Pessoa": "ana"})
PY
