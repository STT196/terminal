# ./packages/go/Dockerfile
FROM golang:1.27-alpine AS build
WORKDIR /app
# install build deps if needed: apk add --no-cache build-base
COPY go.mod go.sum ./ 
RUN go mod download
COPY . .
RUN go build -o /out/terminal-ssh ./cmd/ssh

FROM alpine:3.24
WORKDIR /app
RUN adduser -S -D terminal
COPY --from=build /out/terminal-ssh /usr/local/bin/terminal-ssh
USER terminal
ENV SSH_PORT=22

ENTRYPOINT ["/usr/local/bin/terminal-ssh"]
