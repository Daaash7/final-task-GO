FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /out/todo ./main.go

FROM alpine:3.18

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /out/todo /app/todo

COPY web /app/web

EXPOSE 7540

ENV TODO_PORT=7540

ENTRYPOINT ["/app/todo"]