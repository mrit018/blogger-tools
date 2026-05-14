FROM golang:1.25-alpine AS builder

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build \
	-ldflags="-s -w" \
	-o /build/blogger-tool .

FROM alpine:3.21

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /build/blogger-tool /usr/local/bin/blogger-tool

RUN adduser -D -u 1001 appuser
USER appuser

ENTRYPOINT ["blogger-tool"]
