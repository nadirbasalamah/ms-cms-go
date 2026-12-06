FROM golang:1.27 AS build-stage

WORKDIR /app

COPY . .

WORKDIR /app/auth

RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o /authapp

FROM gcr.io/distroless/base-debian11 AS build-release-stage

WORKDIR /

COPY --from=build-stage /authapp /authapp

EXPOSE 4000

USER nonroot:nonroot

ENTRYPOINT [ "./authapp" ]