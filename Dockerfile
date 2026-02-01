FROM golang:1.25 AS build
WORKDIR /
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o app ./cmd/server

FROM alpine:3.23
WORKDIR /
COPY --from=build /app .
ENTRYPOINT ["./app"]
