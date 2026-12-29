FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS source
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY cmd/server/ cmd/server/
COPY internal/accounts/ internal/accounts/
ENV CGO_ENABLED=0

FROM source AS test
RUN --mount=type=cache,target=/root/.cache/go-build go vet ./... && go test -count=1 ./...

FROM source AS build
ARG TARGETOS
ARG TARGETARCH
RUN --mount=type=cache,target=/root/.cache/go-build \
    GOOS=$TARGETOS GOARCH=$TARGETARCH go build -mod=readonly -trimpath -tags timetzdata -ldflags="-s -w" -o /out/todo ./cmd/server
RUN mkdir -p /volume/store && chmod 700 /volume/store

FROM scratch
COPY --from=build /out/todo /todo
COPY --from=build --chown=10001:10001 /volume/ /data/
USER 10001:10001
ENV APP_ADDR=0.0.0.0:8080 APP_DB_PATH=/data/store/app.sqlite
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 CMD ["/todo", "healthcheck"]
ENTRYPOINT ["/todo"]
