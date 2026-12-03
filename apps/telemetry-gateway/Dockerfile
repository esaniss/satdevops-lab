# Multi-stage build -> static binary on distroless, non-root.
FROM golang:1.23 AS build
WORKDIR /src
# 1) deps first: this layer is cached until go.mod/go.sum change
COPY go.mod go.sum ./
RUN go mod download && go mod verify
# 2) then the source: editing main.go doesn't re-download anything
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/telemetry-gateway .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/telemetry-gateway /telemetry-gateway
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/telemetry-gateway"]
