# Fly.io root build: lightweight visitor gateway, not a duplicate infrastructure stack.
FROM golang:1.26.11-alpine AS build
WORKDIR /src
COPY services/command-center/go.mod services/command-center/main.go services/command-center/visitor.go services/command-center/gateway.go services/command-center/dashboard.html ./
RUN CGO_ENABLED=0 go build -trimpath -o /command-center .
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /command-center /command-center
USER nonroot:nonroot
ENV AETHER_GATEWAY_MODE=fly
EXPOSE 8090
ENTRYPOINT ["/command-center"]
