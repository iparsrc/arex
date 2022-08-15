This repository holds the code for the technical test from AREX Markets related to invoice financing.

## How to run?
Run the command below to start all services:
```sh
docker-compose up --build
```

This will start the following:
- Elasticsearch on port `9200`
- Postgresql on port `5432`
- Temporal Server on port `7233`
- Temporal Web UI v1 on port `8088`
- Temporal Web UI v2 on port `8080`
- Invoices GRPC Server on port `9081`
- Invoices Invoice Lifecycle Worker
- Users GRPC Server on port `9082`

## How to test?
There is a Postman collection provided [here](https://go.postman.co/workspace/Arex-Workspace~159e3fc5-5cd3-4d37-8c22-d1bd548befc8/collection/62fa12c392f6f80a19be3449) which includes a series of requests that demonstrates a relatively complex invoice financing flow. Or you can import the gRPC service definitions inside the `arex/proto` folder to the favored gRPC GUI client and use the following flow to demonstrate a relatively simple invoice financing flow.

**Bob** has an invoice to be financed:
1. Call `CreateUser` to create a user(Bob)
2. Call `CreateIssuer` to create an issuer using the user(Bob)
3. Call `CreateInvoice` to create an invoice using the issuer(Bob)

**Alice** wants to finance invoices:
1. Call `CreateUser` to create a user(Alice)
2. Call `CreateInvestor` to create an investor using the user(Alice)
3. Call `UpdateInvestor` to increase the balance using the investor(Alice)
4. Call `CreateBid` to create a bid using the investor(Alice)

**Bob** wants to confirm and complete the invoice financing:
1. Call `UpdateInvoice` to update status to 3(CONFIRMED).

## How it works?
The backend is in microservices architecture and the repository is designed to be the mono-repository for the backend code.
Currently, there are two microservices:
- invoices
- users

The `invoices` microservice handles the invoices and bids providing a gRPC API to interact with the service and has a worker to process bids and invoices under the workflow engine Temporal which is highly scalable and fault tolerant.
The `users` microservice handles users and accounts(investors & issuers) providing a gRPC API to interact with the service. The investor and issuer accounts include balance which are updated using optimistic database locks by versioning the rows and increasing the version number using database triggers.

![arex-backend-architecture](https://user-images.githubusercontent.com/31795824/184726150-323ed084-cb71-44e9-a3f3-1063d690c485.png)

## Technologies
- Commands: [spf13/cobra](https://github.com/spf13/cobra)
- Configuration: [uber-go/config](https://github.com/uber-go/config)
- Currency: [Rhymond/go-money](https://github.com/Rhymond/go-money)
- Database ORM: [uptrace/bun](https://github.com/uptrace/bun)
- Dependency Injection: [uber-go/fx](https://github.com/uber-go/fx)
- Logging: [uber-go/zap](https://github.com/uber-go/zap)
- Workflow Engine: [temporal](https://temporal.io)

## Conventions
Here is a list of conventions used:
- [Conventional commits](https://www.conventionalcommits.org/en/v1.0.0)
- [Google's API design guide](https://cloud.google.com/apis/design)
- [Uber's Go code style](https://github.com/uber-go/guide/blob/master/style.md)

## Contributing
Pull requests are welcome. For major changes, please open an issue first to discuss what you would like to change.
Please make sure to update tests as appropriate.
