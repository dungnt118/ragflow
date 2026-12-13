FROM ragflow-go-test:local AS builder
WORKDIR /src
COPY go.mod .
COPY main.go .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o /local-ai-hub .

FROM scratch
COPY --from=builder /local-ai-hub /local-ai-hub
EXPOSE 8000
HEALTHCHECK --interval=10s --timeout=3s --start-period=3s --retries=3 CMD ["/local-ai-hub", "-healthcheck"]
ENTRYPOINT ["/local-ai-hub"]
