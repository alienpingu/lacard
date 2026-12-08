# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS build

WORKDIR /src

RUN apk add --no-cache ca-certificates git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
ARG COMMIT=unknown
ARG DATE=unknown

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w \
      -X github.com/alienpingu/lacard/internal/platform/buildinfo.Version=${VERSION} \
      -X github.com/alienpingu/lacard/internal/platform/buildinfo.Commit=${COMMIT} \
      -X github.com/alienpingu/lacard/internal/platform/buildinfo.Date=${DATE}" \
    -o /out/lacard ./cmd/lacard

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/lacard /usr/local/bin/lacard

USER nonroot:nonroot
EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/lacard"]
CMD ["serve"]
