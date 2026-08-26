FROM golang:1.22-bookworm AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /segmentd ./cmd/segmentd

FROM gcr.io/distroless/static-debian12
COPY --from=build /segmentd /segmentd
EXPOSE 8231
ENTRYPOINT ["/segmentd"]
