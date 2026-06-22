FROM golang:1.23-alpine AS build

WORKDIR /src
COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/transcode .

FROM alpine:3.20

RUN apk add --no-cache ca-certificates ffmpeg wget

COPY --from=build /out/transcode /usr/local/bin/transcode

EXPOSE 8081

ENTRYPOINT ["transcode"]
