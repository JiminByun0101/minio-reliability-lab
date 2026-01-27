# --- build stage ---
FROM golang:1.25 AS build

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
RUN go install github.com/minio/warp@latest

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o warp-exporter ./cmd/warp-exporter

# --- runtime stage ---
FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=build /app/warp-exporter /app/warp-exporter
COPY --from=build /go/bin/warp /usr/local/bin/warp

EXPOSE 8080
ENTRYPOINT ["/app/warp-exporter"]