FROM golang:1.25.6-alpine AS builder

WORKDIR /build

RUN apk add --no-cache git ca-certificates

COPY go.* .
RUN go mod download




COPY . .

RUN go build -o  url_shortener ./internal/api/v1/main.go


FROM scratch

WORKDIR /app

COPY --from=builder ./build/url_shortener .


EXPOSE 8000

CMD ["./url_shortener"]
