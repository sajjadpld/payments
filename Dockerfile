FROM golang:1.22-bullseye AS builder

WORKDIR /app

COPY . .
# Ensure go.mod and go.sum are available
COPY ./go.* ./

# Ensure Go bin is in PATH
ENV PATH=$PATH:/go/bin

# Enable CGO (TigerBeetle requires this)
ENV CGO_ENABLED=1

#RUN apk add --no-cache git

RUN go install github.com/swaggo/swag/cmd/swag@latest

RUN go mod download

RUN swag init -g main.go -o assets/docs

RUN go build -o ./bin/main ./main.go

FROM debian:bullseye-slim AS production

RUN set -x && apt-get update && DEBIAN_FRONTEND=noninteractive \
    apt-get install -y ffmpeg awscli && \
    rm -rf /var/lib/apt/lists/*


# RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY ./.env.example /app
RUN mv /app/.env.example /app/.env

RUN mkdir -p "/app/locale"
COPY ./internal/adapter/locale/translation /app/locale

# RUN mkdir -p "/app/locale"
# COPY ./database/psql /app/database

COPY --from=builder /app/bin/main /app
EXPOSE 8080

ADD .github/entrypoint.sh /root/
RUN chmod +x /root/entrypoint.sh
ENTRYPOINT ["/root/entrypoint.sh"]
