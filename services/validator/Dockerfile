# Same two-stage pattern as the target bot.
FROM python:3.14-slim AS build
WORKDIR /app
RUN python -m venv /venv
COPY requirements.txt .
RUN /venv/bin/pip install --no-cache-dir -r requirements.txt

FROM python:3.14-slim
RUN useradd --uid 10001 --no-create-home app
COPY --from=build /venv /venv
WORKDIR /app
COPY main.py .
USER 10001
EXPOSE 8002
CMD ["/venv/bin/uvicorn", "main:app", "--host", "0.0.0.0", "--port", "8002"]
