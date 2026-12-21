# Build stage
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/badr .

# Runtime stage
FROM alpine:3.22
RUN adduser -D -u 10001 badr
USER badr
COPY --from=build /out/badr /usr/local/bin/badr
EXPOSE 8080
ENTRYPOINT ["badr"]
