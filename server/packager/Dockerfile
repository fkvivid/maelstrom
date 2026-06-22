FROM golang:1.23-alpine AS build

WORKDIR /src
COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/packager .

FROM alpine:3.20

RUN apk add --no-cache ca-certificates wget

COPY --from=build /out/packager /usr/local/bin/packager

EXPOSE 8080

ENTRYPOINT ["packager"]
