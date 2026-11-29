# One container serves the website and the API from the same address, so the browser never needs a separate API URL.
FROM node:22-alpine AS web
WORKDIR /web
COPY web/package*.json ./
RUN npm install --no-audit --no-fund
COPY web ./
RUN npm run build

FROM golang:1.22-alpine AS api
WORKDIR /src
COPY server ./server
# Postgres support is compiled in; it is used only when DATABASE_URL is set.
RUN cd server && go get github.com/lib/pq@v1.10.9 && go build -tags postgres -o /fursa .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app/server
COPY --from=api /fursa ./fursa
COPY --from=web /web/dist /app/web/dist
# Mount a persistent disk at /data so accounts and CVs survive redeploys (or set DATABASE_URL for accounts).
ENV DATA_DIR=/data PORT=8080
EXPOSE 8080
CMD ["./fursa"]
