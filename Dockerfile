FROM golang:1.27.4-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY contracts/schema.graphqls contracts/schema.graphqls
COPY internal internal
COPY cmd cmd
COPY fixtures fixtures
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/parcel ./cmd/parcel

FROM debian:bookworm-slim
COPY --from=build /out/parcel /usr/local/bin/parcel
USER 65532:65532
CMD ["/usr/local/bin/parcel", "serve"]
