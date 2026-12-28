# syntax=docker/dockerfile:1

# --- 1. frontend ---
FROM --platform=$BUILDPLATFORM node:24-alpine AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# --- 2. backend (bez CGO, z osadzonym frontendem) ---
# buduje natywnie na maszynie CI i kompiluje krzyżowo na docelową architekturę
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS backend
ARG TARGETOS TARGETARCH
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
COPY --from=frontend /src/frontend/dist ./web/dist
RUN go test ./... \
 && CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/fakturownik . \
 && mkdir -p /out/data

# --- 3. obraz końcowy: bez powłoki, bez roota ---
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=backend /out/fakturownik /app/fakturownik
# katalog na bazę należy do użytkownika nonroot (65532); nowy wolumen przejmie te uprawnienia
COPY --from=backend --chown=65532:65532 /out/data /data
ENV DB_PATH=/data/app.db \
    PORT=8473
USER 65532:65532
EXPOSE 8473
VOLUME ["/data"]
ENTRYPOINT ["/app/fakturownik"]
