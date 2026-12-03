# Multi-stage build -> static binary on distroless, non-root.
FROM golang:1.23 AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download || true
COPY . .
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/telemetry-gateway .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/telemetry-gateway /telemetry-gateway
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/telemetry-gateway"]
