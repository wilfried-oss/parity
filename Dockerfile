FROM golang:1.26.4-alpine3.24 AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN GOOS=linux GOARCH=amd64 go build -o /app/parity ./cmd/api/main.go

FROM scratch
WORKDIR /app
COPY --from=builder /app/parity /app/parity

ENTRYPOINT ["/app/parity"]
