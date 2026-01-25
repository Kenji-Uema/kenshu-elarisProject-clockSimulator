FROM golang:1.24.1 AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64  \
    go build -trimpath -ldflags="-s -w" -o /out/clock-emulator ./internal

FROM alpine:3.20

RUN apk add --no-cache ca-certificates

ENV GRPC_ADDRESS=0.0.0.0

WORKDIR /app
COPY --from=build /out/clock-emulator /app/clock-emulator

EXPOSE 50051 8080

USER 65532:65532

ENTRYPOINT ["/app/clock-emulator"]
