FROM oven/bun:1-alpine AS frontend

WORKDIR /app

COPY package.json bun.lock ./
RUN bun install --frozen-lockfile

COPY . .
RUN bun run build:all

FROM golang:1.27 AS backend

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -v -o ./backend-go

FROM oven/bun:1-alpine

RUN apk add --no-cache tzdata

ENV TZ=Asia/Jakarta

WORKDIR /app

COPY --from=backend /app/backend-go ./backend-go
COPY --from=frontend /app/static ./static
COPY docker-entrypoint.sh ./docker-entrypoint.sh
RUN chmod +x ./docker-entrypoint.sh

EXPOSE 3000

ENTRYPOINT ["./docker-entrypoint.sh"]
CMD ["./backend-go", "serve"]
