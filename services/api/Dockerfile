FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY . .
RUN go test ./...
RUN go build -o /out/pv-design-api ./cmd/api

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /out/pv-design-api /app/pv-design-api
EXPOSE 8080
CMD ["/app/pv-design-api"]
