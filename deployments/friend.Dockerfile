FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd/friend ./cmd/friend
COPY internal/friend ./internal/friend
RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 go build -trimpath -o /minecraft-friend ./cmd/friend && \
    mkdir /scripts /memory && chown 1000:1000 /scripts /memory

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /minecraft-friend /minecraft-friend
COPY --from=build --chown=1000:1000 /scripts /scripts
COPY --from=build --chown=1000:1000 /memory /memory
USER 1000:1000
ENTRYPOINT ["/minecraft-friend"]
