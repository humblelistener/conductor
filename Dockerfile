FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download || true
COPY . .
RUN CGO_ENABLED=0 go build -o conductor .

FROM gcr.io/distroless/static-debian12
WORKDIR /app
COPY --from=builder /app/conductor /app/conductor
EXPOSE 3000
ENTRYPOINT ["/app/conductor"]
