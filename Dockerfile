FROM golang:1.27-trixie@sha256:0265811751813d84b20ece57dc7af6c2f9832595c5e8dc3d138f05aca9f9bf28 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# goolm = pure Go Olm/Megolm, no libolm needed. CGO stays on for SQLite.
ARG VERSION=dev
# add "noha" to build without high-availability code: --build-arg TAGS="goolm noha"
ARG TAGS=goolm
RUN CGO_ENABLED=1 go build -tags "${TAGS}" -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /stellwerk ./cmd/stellwerk

FROM gcr.io/distroless/base-debian13:nonroot@sha256:b829eafe301110cc1d4e506c54a34d3bec972934911e26c10cbd2900f85ab252
COPY --from=build /stellwerk /stellwerk
VOLUME /data
EXPOSE 8080 8081
USER nonroot
# Config: mount a file and set STELLWERK_CONFIG, mount Secrets/ConfigMaps and
# set STELLWERK_CONFIG_DIR, or pass STELLWERK_* variables. See README.
ENTRYPOINT ["/stellwerk"]
