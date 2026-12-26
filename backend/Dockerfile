FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /football-api .

FROM alpine:3.21
RUN adduser -D -H -u 10001 app
COPY --from=build /football-api /football-api
USER app
EXPOSE 8080
ENTRYPOINT ["/football-api"]
