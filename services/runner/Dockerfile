FROM python:3.14-slim AS build
WORKDIR /app
RUN python -m venv /venv
COPY requirements.txt .
RUN /venv/bin/pip install --no-cache-dir -r requirements.txt

FROM python:3.14-slim
RUN useradd --uid 10001 --no-create-home app
COPY --from=build /venv /venv
WORKDIR /app
COPY main.py prompts.json ./
USER 10001
# No port: the runner sends requests, runs once and exits.
CMD ["/venv/bin/python", "main.py"]
