FROM golang:1.27 AS build-stage

WORKDIR /app

COPY . .

WORKDIR /app/content

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /contentapp

FROM gcr.io/distroless/base-debian11 AS build-release-stage

WORKDIR /

COPY --from=build-stage /contentapp /contentapp

EXPOSE 3000

USER nonroot:nonroot

ENTRYPOINT [ "./contentapp" ]