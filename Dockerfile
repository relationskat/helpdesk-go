FROM golang:1.24.5-alpine3.22@sha256:daae04ebad0c21149979cd8e9db38f565ecefd8547cf4a591240dc1972cf1399 AS source
WORKDIR /app
RUN apk add --no-cache build-base
ENV CGO_ENABLED=1
COPY go.mod go.sum ./
RUN go mod download
COPY src ./src

FROM source AS tests
COPY tests ./tests
COPY scripts ./scripts
CMD ["sh", "scripts/test.sh"]

FROM source AS build
RUN go build -trimpath -ldflags '-linkmode external -extldflags -static' -o /helpdesk ./src/cmd/helpdesk \
    && mkdir /state && touch /state/.keep

FROM scratch AS app
COPY --from=build /helpdesk /helpdesk
COPY --from=build --chown=65532:65532 /state/ /data/
ENV ADDR=:8080 DATABASE_PATH=/data/helpdesk.sqlite
EXPOSE 8080
USER 65532:65532
ENTRYPOINT ["/helpdesk"]
