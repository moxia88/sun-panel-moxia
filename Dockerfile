# Base images default to the DaoCloud mirror because the free Xuanyuan
# Docker Hub mirror can return 403 when busy. Override if needed, e.g.:
#   docker compose build --build-arg BASE_IMAGE_PREFIX=public.ecr.aws/docker/library/
#   docker compose build --build-arg BASE_IMAGE_PREFIX=
ARG BASE_IMAGE_PREFIX=m.daocloud.io/docker.io/library/

# Build frontend. The v1.3.0 lockfile is pnpm lockfile v6, so use pnpm 8.
FROM ${BASE_IMAGE_PREFIX}node:20 AS web_image
ARG NPM_REGISTRY=https://registry.npmmirror.com
ENV COREPACK_NPM_REGISTRY=${NPM_REGISTRY} \
    npm_config_registry=${NPM_REGISTRY}
RUN corepack enable && corepack prepare pnpm@8.15.9 --activate
WORKDIR /build
COPY ./package.json ./pnpm-lock.yaml /build/
RUN pnpm install --frozen-lockfile --registry=${NPM_REGISTRY}
COPY . /build
RUN pnpm run build

# Build backend. Alpine 3.19+ breaks the old go-sqlite3 version used here.
FROM ${BASE_IMAGE_PREFIX}golang:1.21-alpine3.18 AS server_image
ARG ALPINE_MIRROR=mirrors.aliyun.com
# Go dependencies are vendored under service/vendor and assets/bindata.go is
# pre-generated, so this stage needs no Go module downloads at all.
ENV GOFLAGS=-mod=vendor \
    GOPROXY=off
WORKDIR /build
COPY ./service .
RUN if [ -n "${ALPINE_MIRROR}" ]; then sed -i "s/dl-cdn.alpinelinux.org/${ALPINE_MIRROR}/g" /etc/apk/repositories; fi \
    && apk add --no-cache bash gcc musl-dev
RUN if [ -d vendor ]; then go build -mod=vendor -o sun-panel --ldflags="-X sun-panel/global.RUNCODE=release -X sun-panel/global.ISDOCKER=docker" main.go; else GOFLAGS=-mod=mod GOPROXY=https://proxy.golang.org,direct go build -o sun-panel --ldflags="-X sun-panel/global.RUNCODE=release -X sun-panel/global.ISDOCKER=docker" main.go; fi

FROM ${BASE_IMAGE_PREFIX}alpine:latest
ARG ALPINE_MIRROR=mirrors.aliyun.com
WORKDIR /app
COPY --from=web_image /build/dist /app/web
COPY --from=server_image /build/sun-panel /app/sun-panel
EXPOSE 3002
RUN if [ -n "${ALPINE_MIRROR}" ]; then sed -i "s/dl-cdn.alpinelinux.org/${ALPINE_MIRROR}/g" /etc/apk/repositories; fi \
    && apk add --no-cache bash ca-certificates su-exec tzdata \
    && chmod +x ./sun-panel \
    && ./sun-panel -config
CMD ["./sun-panel"]
