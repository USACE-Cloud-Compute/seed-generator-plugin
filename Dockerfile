FROM golang:1.27.5 AS toolchain

FROM ubuntu:24.04 AS dev
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates git make \
    && rm -rf /var/lib/apt/lists/*
COPY --from=toolchain /usr/local/go /usr/local/go
ENV PATH="/usr/local/go/bin:${PATH}" \
    GOTOOLCHAIN=local \
    CGO_ENABLED=0

FROM dev AS builder
WORKDIR /src
COPY go.mod go.sum Makefile main*.go ./
COPY internal/ internal/
ARG VCS_REF
RUN --mount=type=bind,target=/context \
    GOFLAGS="-mod=readonly -trimpath" make build GIT="git -c safe.directory=/context -C /context" \
    && printf '%s\n' '{"stores":[],"inputs":[],"outputs":[],"actions":[]}' > /payload

# Start the actual binary without a shell, shared libraries or cloud credentials.
FROM scratch AS smoke
COPY --from=builder /src/seed-generator /app/seed-generator
COPY --from=builder /payload /check/payload
ENV CC_STORE_TYPE=FS CC_FSB_ROOT_PATH=/check
USER 65532:65532
RUN ["/app/seed-generator"]

FROM scratch AS prod
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=smoke /app/seed-generator /app/seed-generator
USER 65532:65532
CMD ["/app/seed-generator"]
