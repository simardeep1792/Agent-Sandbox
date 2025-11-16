FROM --platform=$BUILDPLATFORM golang:1.21 AS builder
ARG TARGETARCH
ARG TARGETOS
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o api-gateway cmd/api/main.go

FROM gcr.io/distroless/static:nonroot
COPY --from=builder /app/api-gateway /
USER nonroot:nonroot
ENTRYPOINT ["/api-gateway"]