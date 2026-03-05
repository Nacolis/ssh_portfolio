FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -ldflags="-s -w" -o ssh-portfolio ./cmd/server

FROM scratch

COPY --from=builder /app/ssh-portfolio /ssh-portfolio

VOLUME ["/data"]

EXPOSE 2222

ENTRYPOINT ["/ssh-portfolio"]
