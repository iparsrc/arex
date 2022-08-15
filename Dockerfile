# syntax=docker/dockerfile:1

## Build
FROM golang:1.18-buster AS build

WORKDIR /app

COPY go.mod ./
COPY go.sum ./
RUN go mod download

COPY ./ ./
RUN go build -o /app/invoices /app/service/invoices/main.go
RUN go build -o /app/users    /app/service/users/main.go


## Deploy Invoices GRPC Server
FROM gcr.io/distroless/base-debian10 AS invoices-grpc-serve

WORKDIR /app

COPY --from=build /app/invoices /app/invoices
COPY --from=build /app/config/ /config/

EXPOSE 9081
CMD ["./invoices", "serve", "grpc"]


## Deploy Invoices Invoice-Lifecycle Worker
FROM gcr.io/distroless/base-debian10 AS invoices-invoice-lifecycle-worker

WORKDIR /app

COPY --from=build /app/invoices /app/invoices
COPY --from=build /app/config/ /config/

CMD ["./invoices", "workflow", "invoice-lifecycle", "worker"]

## Deploy Users GRPC Server
FROM gcr.io/distroless/base-debian10 AS users-grpc-serve

WORKDIR /app

COPY --from=build /app/users /app/users
COPY --from=build /app/config/ /config/

EXPOSE 9081
CMD ["./users", "serve", "grpc"]
