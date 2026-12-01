# ./packages/go/Dockerfile
FROM golang:1.27-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ssh ./cmd/ssh
COPY pkg ./pkg
RUN CGO_ENABLED=0 go build -trimpath -o /out/terminal-ssh ./cmd/ssh

FROM alpine:3.24@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf
WORKDIR /app
RUN addgroup -S -g 10001 terminal && adduser -S -D -H -u 10001 -G terminal terminal
COPY --from=build /out/terminal-ssh /usr/local/bin/terminal-ssh
USER 10001:10001
ENV SSH_PORT=2222
EXPOSE 2222/tcp

ENTRYPOINT ["/usr/local/bin/terminal-ssh"]
