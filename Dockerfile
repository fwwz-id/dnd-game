FROM node:22-alpine AS web
WORKDIR /src/web
COPY web/package*.json ./
RUN npm ci --ignore-scripts
COPY web ./
COPY game/*.json game/maps.txt game/pack.go ../game/
RUN npm run build && npm test

FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/dungeon-night . && mkdir /out/data

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /out/dungeon-night /
COPY --from=build --chown=65532:65532 /out/data /data
USER 65532:65532
ENV ADDR=:3000 DB_FILE=/data/game.db
ENTRYPOINT ["/dungeon-night"]
