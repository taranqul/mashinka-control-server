FROM golang:1.26.3-alpine AS builder
WORKDIR /app

COPY src/go.mod src/go.sum ./
RUN go mod download

COPY src/ .
RUN CGO_ENABLED=0 GOOS=linux go build -o robot-control ./cmd
FROM gcr.io/distroless/static

COPY --from=builder /app/robot-control /robot-control 
ENTRYPOINT ["/robot-control"]