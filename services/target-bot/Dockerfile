# Stage 1: install the dependencies. This stage is thrown away after the build.
FROM python:3.14-slim AS build
WORKDIR /app
RUN python -m venv /venv
# Copy only this file first, so Docker reuses the install when just main.py changes.
COPY requirements.txt .
RUN /venv/bin/pip install --no-cache-dir -r requirements.txt

# Stage 2: the image we actually ship.
FROM python:3.14-slim
RUN useradd --uid 10001 --no-create-home app
COPY --from=build /venv /venv
WORKDIR /app
COPY main.py .

USER 10001

EXPOSE 8001
CMD ["/venv/bin/uvicorn", "main:app", "--host", "0.0.0.0", "--port", "8001"]
