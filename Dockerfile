FROM --platform=$BUILDPLATFORM golang:1.22-bookworm AS build
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH GOTOOLCHAIN=local go build -trimpath -o /out/corridorops ./cmd/server
RUN mkdir -p /runtime-data && chown 65532:65532 /runtime-data

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/corridorops /app/corridorops
COPY --from=build --chown=65532:65532 /runtime-data /data
EXPOSE 8080
ENV CORRIDOROPS_ADDR=:8080 CORRIDOROPS_DB=/data/corridorops.db
VOLUME ["/data"]
USER 65532:65532
ENTRYPOINT ["/app/corridorops"]
