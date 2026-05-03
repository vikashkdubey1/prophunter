FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags='-s -w' -o /out/auth-svc ./cmd/auth-svc

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
COPY --from=build /out/auth-svc /auth-svc
EXPOSE 8081
ENTRYPOINT ["/auth-svc"]
