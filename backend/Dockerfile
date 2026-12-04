FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy dependency files dulu supaya Docker cache efektif
COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o /worker ./cmd/worker


FROM alpine:3.22

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata wget

COPY --from=builder /api /app/api
COPY --from=builder /worker /app/worker

EXPOSE 8080

CMD ["/app/api"]