FROM golang:1.26.11-alpine AS build
WORKDIR /src
COPY go.mod main.go visitor.go gateway.go dashboard.html ./
RUN CGO_ENABLED=0 go build -trimpath -o /command-center .
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /command-center /command-center
USER nonroot:nonroot
EXPOSE 8090
ENTRYPOINT ["/command-center"]
