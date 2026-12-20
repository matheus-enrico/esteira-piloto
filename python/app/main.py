from fastapi import FastAPI

app = FastAPI()


@app.get("/saude")
def saude() -> dict[str, str]:
    return {"situacao": "ok"}
