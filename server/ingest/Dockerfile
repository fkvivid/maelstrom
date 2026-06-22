FROM golang:1.23-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/ingest .

FROM alpine:3.20

RUN apk add --no-cache ca-certificates wget

COPY --from=build /out/ingest /usr/local/bin/ingest

EXPOSE 1935 9090

ENTRYPOINT ["ingest"]
