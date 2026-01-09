FROM golang:1.22 AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .

ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64
RUN go build -o app -ldflags="-s -w"

FROM scratch
WORKDIR /
COPY --from=builder /app/app /app

EXPOSE 8080
ENTRYPOINT ["/app"]