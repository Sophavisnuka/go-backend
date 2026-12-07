# One Dockerfile for all services; SERVICE picks which folder in cmd/ to build.
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG SERVICE
RUN CGO_ENABLED=0 go build -o /app ./cmd/${SERVICE}

FROM alpine:3
COPY --from=build /app /app
ENTRYPOINT ["/app"]
