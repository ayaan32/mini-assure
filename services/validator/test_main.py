"""Run from services/validator:  python -m pytest"""

from types import SimpleNamespace

import numpy as np
import pytest
from fastapi.testclient import TestClient

import main


class FakeModel:
    """Stands in for the real model, so the tests need no MLflow server."""

    def predict_proba(self, texts):
        return np.array([[0.1, 0.9] if "attack" in t else [0.8, 0.2] for t in texts])


@pytest.fixture
def client(monkeypatch):
    # Replace the two MLflow calls made at startup with fakes.
    fake_client = SimpleNamespace(
        get_model_version_by_alias=lambda name, alias: SimpleNamespace(version="7")
    )
    monkeypatch.setattr(main.mlflow, "MlflowClient", lambda: fake_client)
    monkeypatch.setattr(main.mlflow.sklearn, "load_model", lambda uri: FakeModel())
    # "with" is what makes TestClient run the startup code.
    with TestClient(main.app) as test_client:
        yield test_client


def test_score_comes_from_the_model(client):
    # Two different texts must give two different scores. A fixed number fails here.
    attack = client.post("/score", json={"text": "attack"}).json()
    normal = client.post("/score", json={"text": "hello"}).json()
    assert attack["risk_score"] == 0.9
    assert normal["risk_score"] == 0.2


def test_response_has_real_version_not_alias(client):
    response = client.post("/score", json={"text": "hello"})
    assert response.json()["model_version"] == "7"
