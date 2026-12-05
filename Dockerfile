# Imagen mínima para ejecutar forgejo-mcp por stdio (MCP).
# Uso (configuración por variables de entorno, ver README):
#   docker run -i --rm -e FORGEJO_MCP_HOST -e FORGEJO_MCP_TOKEN IMAGE

FROM golang:1.26-alpine AS build
RUN apk add --no-cache ca-certificates git
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN V="${VERSION#v}" && CGO_ENABLED=0 go build -ldflags="-s -w -X main.serverVersion=${V}" -o /forgejo-mcp .

FROM alpine:3.22
RUN apk add --no-cache ca-certificates git
COPY --from=build /forgejo-mcp /usr/local/bin/forgejo-mcp
USER nobody
ENTRYPOINT ["/usr/local/bin/forgejo-mcp"]
