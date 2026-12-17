
# Stage 1: Build the Go application
FROM golang:alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY main.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# Stage 2: Minimal runtime image
FROM scratch

COPY --from=builder /app/server /server

EXPOSE 8080

USER 65532:65532

ENTRYPOINT ["/server"]
