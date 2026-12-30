FROM golang:1.28-rc

WORKDIR /usr/src/control_plane

COPY pkg/configuration ./pkg/configuration
COPY backend/go.mod ./backend/
COPY backend/go.sum ./backend/
COPY go.work .
COPY go.work.sum .
COPY go.mod .
COPY go.sum .


RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY backend/src ./backend/src

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -o /usr/local/bin/control_plane ./backend/src


EXPOSE 8319

CMD ["/usr/local/bin/control_plane"]