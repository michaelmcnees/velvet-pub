# syntax=docker/dockerfile:1

FROM node:22-bookworm-slim AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build

FROM golang:1.27-bookworm AS binary
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app .

FROM debian:bookworm-slim
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl ffmpeg libvips-tools tzdata \
        python3 python3-venv \
    && rm -rf /var/lib/apt/lists/* \
    && python3 -m venv /opt/classifier \
    && /opt/classifier/bin/pip install --no-cache-dir nudenet==3.4.2 \
    && useradd --uid 568 --user-group --create-home velvet
WORKDIR /app
COPY --from=binary /out/app ./app
COPY --from=assets /src/public ./public
COPY docker/entrypoint.sh /usr/local/bin/velvet-entrypoint
COPY docker/classify.py ./classify.py
RUN mkdir -p storage/app storage/framework storage/logs && chown -R velvet:velvet /app
USER velvet
ENV APP_ENV=production APP_DEBUG=false SERVER_HOST=0.0.0.0 SERVER_PORT=8000 LOG_CHANNEL=stderr \
    TMPDIR=/app/storage/tmp CLASSIFIER_COMMAND="/opt/classifier/bin/python /app/classify.py"
EXPOSE 8000
VOLUME ["/app/storage"]
HEALTHCHECK --interval=30s --timeout=5s --start-period=30s CMD curl -fsS http://127.0.0.1:8000/up || exit 1
ENTRYPOINT ["velvet-entrypoint"]
CMD ["serve"]
