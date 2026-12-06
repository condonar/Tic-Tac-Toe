FROM golang:1.26.11-bookworm AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /app/cmd/game/tictactoe /app/cmd/game

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/cmd/game/tictactoe /app
COPY --from=builder /app/config/config.yaml /app/config/config.yaml

CMD ["/app/tictactoe"]