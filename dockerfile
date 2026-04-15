ARG CACHEBUST=1
FROM golang:1.25-alpine AS builder

WORKDIR /app
ENV GOPROXY=https://goproxy.cn,direct
ENV GO111MODULE=on
COPY go.mod go.sum ./
RUN go mod download

# Cache bust: rebuild when source files change
ARG CACHEBUST
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./app

FROM alpine:latest
RUN apk --no-cache add ca-certificates curl
WORKDIR /app
COPY --from=builder /app/server .
COPY config.yaml .
EXPOSE 8080
CMD ["./server"]
