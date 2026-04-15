FROM --platform=$BUILDPLATFORM golang:1.26

ARG TARGETOS
ARG TARGETARCH

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH /usr/local/go/bin/go build -trimpath -ldflags="-s -w" -o /usr/local/bin/platform-api ./cmd/platform-api

EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/platform-api"]