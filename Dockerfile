FROM golang:1.24-alpine AS build
WORKDIR /src
COPY . .
RUN go test ./... && CGO_ENABLED=0 go build -o /app .
FROM alpine:3.22
RUN apk add --no-cache ca-certificates
COPY --from=build /app /app
USER 65534
EXPOSE 8080
CMD ["/app"]
