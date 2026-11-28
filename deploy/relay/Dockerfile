FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/agentdrop-relay ./cmd/agentdrop-relay

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=build /out/agentdrop-relay /usr/local/bin/agentdrop-relay
EXPOSE 8443
ENTRYPOINT ["/usr/local/bin/agentdrop-relay"]
