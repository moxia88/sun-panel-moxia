# Base images default to the DaoCloud mirror because the free Xuanyuan
# Docker Hub mirror can return 403 when busy. Override if needed, e.g.:
#   docker compose build --build-arg BASE_IMAGE_PREFIX=public.ecr.aws/docker/library/
#   docker compose build --build-arg BASE_IMAGE_PREFIX=
ARG BASE_IMAGE_PREFIX=m.daocloud.io/docker.io/library/

# Build frontend on the build machine's architecture: dist is arch-neutral,
# so multi-arch builds do not emulate Node.
# The v1.3.0 lockfile is pnpm lockfile v6, so use pnpm 8.
FROM --platform=$BUILDPLATFORM ${BASE_IMAGE_PREFIX}node:20 AS web_image
ARG NPM_REGISTRY=https://registry.npmmirror.com
ENV COREPACK_NPM_REGISTRY=${NPM_REGISTRY} \
    npm_config_registry=${NPM_REGISTRY}
RUN corepack enable && corepack prepare pnpm@8.15.9 --activate
WORKDIR /build
COPY ./package.json ./pnpm-lock.yaml ./.npmrc /build/
RUN --mount=type=cache,id=pnpm-store,target=/root/.local/share/pnpm/store \
    pnpm install --frozen-lockfile --registry=${NPM_REGISTRY}
# Only what the frontend build reads: backend/doc changes no longer
# invalidate this layer.
COPY ./index.html ./vite.config.ts ./tsconfig.json ./tailwind.config.js \
     ./postcss.config.js ./.env ./add-frontend-version.js /build/
COPY ./src /build/src
COPY ./public /build/public
RUN pnpm run build

# Build backend. Alpine 3.19+ breaks the old go-sqlite3 version used here.
FROM ${BASE_IMAGE_PREFIX}golang:1.21-alpine3.18 AS server_image
ARG ALPINE_MIRROR=mirrors.aliyun.com
# Go dependencies are vendored under service/vendor and assets/bindata.go is
# pre-generated, so this stage needs no Go module downloads at all.
ENV GOFLAGS=-mod=vendor \
    GOPROXY=off \
    CGO_ENABLED=1
WORKDIR /build
# Toolchain before source: code changes must not reinstall gcc.
RUN if [ -n "${ALPINE_MIRROR}" ]; then sed -i "s/dl-cdn.alpinelinux.org/${ALPINE_MIRROR}/g" /etc/apk/repositories; fi \
    && apk add --no-cache bash gcc musl-dev
COPY ./service .
RUN --mount=type=cache,id=go-build,target=/root/.cache/go-build \
    --mount=type=cache,id=go-mod,target=/go/pkg/mod \
    if [ -d vendor ]; then go build -mod=vendor -trimpath -o sun-panel --ldflags="-s -w -X sun-panel/global.RUNCODE=release -X sun-panel/global.ISDOCKER=docker" main.go; else GOFLAGS=-mod=mod GOPROXY=https://proxy.golang.org,direct go build -trimpath -o sun-panel --ldflags="-s -w -X sun-panel/global.RUNCODE=release -X sun-panel/global.ISDOCKER=docker" main.go; fi

# Runtime Alpine pinned to the build version: floating latest broke
# reproducibility and risks musl/sqlite incompatibility.
FROM ${BASE_IMAGE_PREFIX}alpine:3.18
ARG ALPINE_MIRROR=mirrors.aliyun.com
WORKDIR /app
# Runtime packages before the app layers so code changes do not reinstall.
RUN if [ -n "${ALPINE_MIRROR}" ]; then sed -i "s/dl-cdn.alpinelinux.org/${ALPINE_MIRROR}/g" /etc/apk/repositories; fi \
    && apk add --no-cache bash ca-certificates tzdata
COPY --from=web_image /build/dist /app/web
COPY --chmod=0755 --from=server_image /build/sun-panel /app/sun-panel
EXPOSE 3002
RUN ./sun-panel -config
CMD ["./sun-panel"]
