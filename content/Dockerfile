FROM golang:1.27-bookworm AS build-stage

WORKDIR /app

COPY . .

WORKDIR /app/content

RUN go mod download
RUN GOOS=linux go build -o /contentapp

FROM gcr.io/distroless/base-debian12 AS build-release-stage

WORKDIR /

COPY --from=build-stage /contentapp /contentapp

EXPOSE 3000

USER nonroot:nonroot

ENTRYPOINT [ "./contentapp" ]