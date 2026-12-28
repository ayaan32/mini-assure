# Stage 1: compile. This image has the Go compiler and is about 1 GB.
FROM golang:1.27 AS build
WORKDIR /src
# Download libraries first, so this layer is reused when only our code changes.
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
# CGO_ENABLED=0 makes one file that needs no system libraries to run.
RUN CGO_ENABLED=0 go build -o /api .

# Stage 2: run. This image has no shell, no package manager and no compiler.
FROM gcr.io/distroless/static-debian13
COPY --from=build /api /api
USER 10001
EXPOSE 8080
CMD ["/api"]
