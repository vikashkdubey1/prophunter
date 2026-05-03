FROM golang:1.25-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags='-s -w' -o /out/mmr-svc ./cmd/mmr-svc

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
COPY --from=build /out/mmr-svc /mmr-svc
EXPOSE 8083
ENTRYPOINT ["/mmr-svc"]
