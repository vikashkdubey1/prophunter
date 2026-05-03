FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags='-s -w' -o /out/profile-svc ./cmd/profile-svc

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
COPY --from=build /out/profile-svc /profile-svc
EXPOSE 8082
ENTRYPOINT ["/profile-svc"]
