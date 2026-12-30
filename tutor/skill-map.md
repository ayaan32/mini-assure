# Tutor skill map

Saved progress from socratic-tutor sessions. Claude Code updates this at the end of each session; one block per topic.

## Phase 1: ML validator
Date: 2026-12-26 | Target: 4/5 | Status: passed (hint needed on the integrative question)

- Imbalanced metrics: 4/5
- Thresholds and error costs: 4/5
- Distribution shift: 4/5
- MLflow tracking, registry and aliases: 4/5

Misconceptions and gaps:
- Said a low threshold suits a bank that blocks automatically (fixed)
- Did not explain why 99% accuracy can mean 0% recall (fixed)
- Needed a hint to compare both versions on the same messages (retest)
- Tends to leave out the cost of the second kind of mistake (retest)

Covered: precision, recall, accuracy trap, PR-AUC baseline, review bands,
unseen words, storing model version per score, rollback and restart

## Phase 2: Services
Date: 2026-12-30 | Target: 4/5 | Status: passed (follow-ups needed in the final assessment)

- Dockerfiles (multi-stage, non-root): 4/5
- Service-to-service calls and config: 4/5
- Testing a small API: 4/5

Misconceptions and gaps:
- Did not know that a fake hides mistakes in the thing it replaces (fixed)
- Could not say why non-root matters if the container has nothing valuable (fixed)
- Missed the absent COPY --from=build until shown the error (retest)
- Said Postgres was down when the runner had just saved to it (retest)
- Names the principle but leaves out what it prevents (retest)

Covered: layer caching, image scanning, environment variables, 127.0.0.1 in a
container, health checks, 404 vs 503, least-privilege users, fakes vs
integration tests, debugging without a shell
