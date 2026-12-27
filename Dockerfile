FROM golang:1.28-rc

WORKDIR /usr/src/control_plane

COPY backend/go.mod .

RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY backend/src ./src

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -o /usr/local/bin/control_plane ./src


EXPOSE 8319

CMD ["/usr/local/bin/control_plane"]