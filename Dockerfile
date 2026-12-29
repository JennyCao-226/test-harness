FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -trimpath -o /meal .

FROM scratch
COPY --from=builder /meal /meal
COPY index.html /index.html
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/meal"]
