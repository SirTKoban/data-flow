FROM golang:1.24 as build
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /pruner main.go

FROM gcr.io/distroless/base-debian12
COPY --from=build /pruner /pruner
ENTRYPOINT ["/pruner"]
