FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /out/model-registry ./cmd/server
FROM gcr.io/distroless/static-debian12
COPY --from=build /out/model-registry /model-registry
ENTRYPOINT ["/model-registry"]
