FROM golang:1.24-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 go build -o /app/gifty-server ./cmd/server/main.go

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/gifty-server .
COPY config.yaml .

RUN mkdir -p uploads

EXPOSE 8080
CMD ["./gifty-server"]
