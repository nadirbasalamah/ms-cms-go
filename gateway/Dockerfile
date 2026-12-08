FROM golang:1.27-bookworm AS build-stage

WORKDIR /app

COPY . .

WORKDIR /app/gateway

RUN go mod download
RUN GOOS=linux go build -o /gatewayapp

FROM gcr.io/distroless/base-debian12 AS build-release-stage

WORKDIR /

COPY --from=build-stage /gatewayapp /gatewayapp

EXPOSE 8080

USER nonroot:nonroot

ENTRYPOINT [ "./gatewayapp" ]