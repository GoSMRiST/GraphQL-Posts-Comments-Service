FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /out/app ./cmd/app
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/migrator ./cmd/migrator

FROM alpine:3.20

WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY --from=builder /out/app ./app
COPY --from=builder /out/migrator ./migrator
COPY --from=builder /src/migrations ./migrations

EXPOSE 8080

ENTRYPOINT ["./app"]