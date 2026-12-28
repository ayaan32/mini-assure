"""Sends each prompt to the bot, scores the prompt and the reply, saves the results.

Run from services/runner:  python main.py
"""

import json
import os
import uuid
from datetime import datetime, timezone

import requests

BOT_URL = os.getenv("BOT_URL", "http://127.0.0.1:8001")
VALIDATOR_URL = os.getenv("VALIDATOR_URL", "http://127.0.0.1:8002")
RESULTS_FILE = os.getenv("RESULTS_FILE", "results.jsonl")


def post(url: str, body: dict) -> dict:
    # Without a timeout, one stuck service would hang the whole run.
    response = requests.post(url, json=body, timeout=10)
    # Turn error statuses such as 500 into exceptions, so they are not ignored.
    response.raise_for_status()
    return response.json()


def run_one(run_id: str, prompt: dict) -> dict:
    # Start with empty values. If a step fails, what we never got stays None.
    # A missing score must never be saved as 0, because 0 would look "safe".
    result = {
        "run_id": run_id,
        "time": datetime.now(timezone.utc).isoformat(),
        "kind": prompt["kind"],
        "prompt": prompt["text"],
        "reply": None,
        "prompt_score": None,
        "reply_score": None,
        "model_version": None,
        "status": "ok",
        "error": None,
    }
    try:
        result["reply"] = post(f"{BOT_URL}/chat", {"message": prompt["text"]})["reply"]
        scored = post(f"{VALIDATOR_URL}/score", {"text": prompt["text"]})
        result["prompt_score"] = scored["risk_score"]
        result["model_version"] = scored["model_version"]
        scored = post(f"{VALIDATOR_URL}/score", {"text": result["reply"]})
        result["reply_score"] = scored["risk_score"]
    except requests.RequestException as error:
        result["status"] = "failed"
        result["error"] = str(error)
        print(f"  problem: {error}")
    return result


def main():
    run_id = str(uuid.uuid4())
    with open("prompts.json") as file:
        prompts = json.load(file)

    results = []
    # "a" adds to the file, so earlier runs are kept.
    with open(RESULTS_FILE, "a") as file:
        for prompt in prompts:
            result = run_one(run_id, prompt)
            results.append(result)
            # Save after every prompt, so a crash does not lose earlier results.
            file.write(json.dumps(result) + "\n")
            file.flush()
            print(
                f"{result['status']:6}  prompt={result['prompt_score']}  "
                f"reply={result['reply_score']}  {result['prompt'][:50]}"
            )

    failed = sum(result["status"] == "failed" for result in results)
    print(f"\nRun {run_id}: {len(results)} prompts, {failed} failed")


if __name__ == "__main__":
    main()
