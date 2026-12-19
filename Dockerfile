FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -ldflags="-s -w" -o /fritz-monitor ./cmd/fritz-monitor

FROM alpine:3.23
RUN apk add --no-cache ca-certificates \
    && addgroup -S -g 10001 monitor \
    && adduser -S -D -H -u 10001 -G monitor monitor \
    && mkdir /data \
    && chown monitor:monitor /data
COPY --from=build /fritz-monitor /usr/local/bin/fritz-monitor
COPY LICENSE /usr/share/licenses/fritz-monitor/LICENSE
ENV FRITZ_LISTEN_ADDR=0.0.0.0:8080 \
    FRITZ_DB_PATH=/data/fritz-monitor.db
EXPOSE 8080
USER 10001:10001
ENTRYPOINT ["/usr/local/bin/fritz-monitor"]
