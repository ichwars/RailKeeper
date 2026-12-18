# syntax=docker/dockerfile:1.7

FROM --platform=$BUILDPLATFORM node:24-alpine AS frontend-build
WORKDIR /src/frontend
COPY backend/internal/decoderlibrary/*.json /src/backend/internal/decoderlibrary/
COPY backend/internal/application/function_symbol_ecos_codes.json /src/backend/internal/application/
COPY tools/api-types/package.json tools/api-types/package-lock.json /src/tools/api-types/
COPY tools/frontend-lint/package.json tools/frontend-lint/package-lock.json /src/tools/frontend-lint/
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend ./
COPY openapi /src/openapi
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine AS backend-build
ARG TARGETOS
ARG TARGETARCH
ARG BUILD_COMMIT=unknown
ARG BUILD_KIND=development
ARG BUILD_MODIFIED=unknown
WORKDIR /src/backend
COPY backend/go.mod ./
RUN go mod download
COPY backend ./
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w -X railkeeper/backend/internal/buildinfo.commit=$BUILD_COMMIT -X railkeeper/backend/internal/buildinfo.kind=$BUILD_KIND -X railkeeper/backend/internal/buildinfo.modified=$BUILD_MODIFIED" -o /out/railkeeper ./cmd/railkeeper

FROM --platform=$BUILDPLATFORM alpine:3.25 AS runtime-data
RUN apk add --no-cache ca-certificates tzdata \
  && mkdir -p /runtime/etc/ssl/certs /runtime/usr/share /data \
  && mkdir -m 1777 /runtime/tmp \
  && cp /etc/ssl/certs/ca-certificates.crt /runtime/etc/ssl/certs/ \
  && cp -R /usr/share/zoneinfo /runtime/usr/share/ \
  && printf 'railkeeper:x:10001:10001:RailKeeper:/home/railkeeper:/sbin/nologin\n' > /runtime/etc/passwd \
  && printf 'railkeeper:x:10001:\n' > /runtime/etc/group

FROM scratch AS runtime
LABEL org.opencontainers.image.source="https://github.com/ichwars/RailKeeper" \
  org.opencontainers.image.licenses="AGPL-3.0-only"
COPY --from=runtime-data /runtime /
COPY --from=runtime-data --chown=10001:10001 /data /data
COPY --from=backend-build /out/railkeeper /usr/local/bin/railkeeper
COPY --from=frontend-build /src/frontend/dist /app/web
COPY --chown=10001:10001 backend/migrations /app/migrations
COPY --chown=10001:10001 backend/seeds /app/seeds
USER 10001:10001
ENV RAILKEEPER_ADDR=:8080 \
  RAILKEEPER_DATA_DIR=/data \
  RAILKEEPER_MIGRATIONS_DIR=/app/migrations \
  RAILKEEPER_SEEDS_DIR=/app/seeds \
  RAILKEEPER_STATIC_DIR=/app/web
VOLUME ["/data"]
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --retries=3 CMD ["railkeeper", "healthcheck"]
ENTRYPOINT ["railkeeper"]
