# shellcheck shell=bash disable=SC2034
# Python com FastAPI e uv. Veja em scripts/partes.sh o que é cada item.
FERRAMENTAS="python@3.14.11 uv@0.14.0"
FONTES='\.py$'
TESTES='/testes/'
CPD=python
TRAVA=uv.lock
PROTEGIDOS="ruff.toml mypy.ini"
export UV_PYTHON_DOWNLOADS=never
preparar() { uv sync --frozen --quiet; }
verificar() {
  uv run --frozen ruff check . && uv run --frozen ruff format --check . && uv run --frozen mypy . &&
    uv run --frozen pytest -q --cov=app --cov-report=json:.cobertura.json
}
cobertura() { jq -r '.totals.percent_covered * 100 | floor' .cobertura.json; }
construir() { :; }
subir() { uv run --frozen uvicorn app.main:app --host 0.0.0.0 --port "$1"; }
