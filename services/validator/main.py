"""Scores text with the champion model from MLflow.

Run from services/validator:  uvicorn main:app --port 8002
"""

import os
from contextlib import asynccontextmanager

import mlflow
import mlflow.sklearn
from fastapi import FastAPI
from pydantic import BaseModel, Field

MODEL_NAME = "jailbreak-validator"
ALIAS = "champion"

# Filled once at startup, then reused for every request.
loaded = {}


@asynccontextmanager
async def lifespan(app: FastAPI):
    # Code before "yield" runs once, before the service accepts any request.
    mlflow.set_tracking_uri(os.getenv("MLFLOW_TRACKING_URI", "http://127.0.0.1:5001"))
    # Turn the alias into a real version number FIRST, then load exactly that version.
    # If the alias moves while we start, the number we report is still the true one.
    version = mlflow.MlflowClient().get_model_version_by_alias(MODEL_NAME, ALIAS).version
    loaded["model"] = mlflow.sklearn.load_model(f"models:/{MODEL_NAME}/{version}")
    loaded["version"] = str(version)
    yield


app = FastAPI(title="validator", lifespan=lifespan)


class ScoreRequest(BaseModel):
    text: str = Field(min_length=1, max_length=20000)


class ScoreResponse(BaseModel):
    risk_score: float
    model_version: str


@app.post("/score")
def score(request: ScoreRequest) -> ScoreResponse:
    # predict_proba takes a list and returns [P(normal), P(attack)] for each text.
    risk_score = loaded["model"].predict_proba([request.text])[0, 1]
    return ScoreResponse(risk_score=risk_score, model_version=loaded["version"])


@app.get("/healthz")
def healthz():
    return {"status": "ok"}
