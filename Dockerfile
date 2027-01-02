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
# Whole context (minus .dockerignore exclusions): a selective COPY list
# silently broke whenever the frontend gained a new config/input file.
# .dockerignore keeps node_modules, user data and dotfiles out, with
# .env/.npmrc explicitly exempted because the build reads them.
COPY . /build/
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
    && apk add --no-cache gcc musl-dev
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
    && apk add --no-cache ca-certificates
# No bash (CMD is exec-form) and no tzdata package: the binary embeds
# time/tzdata, so TZ still works.
COPY --from=web_image /build/dist /app/web
COPY --chmod=0755 --from=server_image /build/sun-panel /app/sun-panel
EXPOSE 3002
# No `RUN ./sun-panel -config`: startup auto-generates conf/conf.ini
# when it is missing (docker mode in initialize/config.Conf, otherwise
# ConfigInit), with the same content -config would bake in. With a
# ./conf volume the baked copy is shadowed by the host dir anyway.
CMD ["./sun-panel"]
