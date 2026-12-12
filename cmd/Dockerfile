
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . /app/

RUN go build -o out/server cmd/main.go

FROM alpine:latest AS runner
WORKDIR /app
COPY --from=builder /app/out/server .
EXPOSE 8080
ENTRYPOINT [ "./server" ]
