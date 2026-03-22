FROM golang:1.22 AS builder
WORKDIR /src

COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/pqc-server ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/pqc-simulate ./cmd/simulate
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/pqc-seed ./cmd/seed
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/pqc-migrate ./cmd/migrate

FROM gcr.io/distroless/static-debian12
WORKDIR /app

COPY --from=builder /out/pqc-server /app/pqc-server
COPY --from=builder /out/pqc-simulate /app/pqc-simulate
COPY --from=builder /out/pqc-seed /app/pqc-seed
COPY --from=builder /out/pqc-migrate /app/pqc-migrate
COPY migrations /app/migrations

EXPOSE 8080
ENTRYPOINT ["/app/pqc-server"]
