FROM golang:1.27-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /out/fyr ./cmd/fyr
RUN mkdir /out/data

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/fyr /fyr
COPY --from=build --chown=nonroot:nonroot /out/data /data

ENV FYR_ADDR=:8080 \
    FYR_DB_PATH=/data/fyr.db \
    FYR_CONFIG=/config/fyr-config.json

EXPOSE 8080
ENTRYPOINT ["/fyr"]