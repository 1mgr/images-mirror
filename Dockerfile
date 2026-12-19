FROM golang:1.27.5-alpine3.24 AS build
WORKDIR /app
ENV GOTOOLCHAIN=local
COPY go.mod go.sum ./
RUN go mod download
COPY *.go ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/images-mirror .

FROM alpine:3.24.4
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /out/images-mirror /usr/local/bin/images-mirror
USER 65534:65534
EXPOSE 8080
CMD ["/usr/local/bin/images-mirror"]
