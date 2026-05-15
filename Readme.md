# User service

RBAC user microservice.

## Tools

### golangci-lint

Docs -> [golangci-lint.run/docs/](https://golangci-lint.run/docs/)

Config -> [.golangci.yaml](.golangci.yaml)

```bash
make lint
make fmt
```
or 
```bash
golangci-lint run
golangci-lint fmt
```

### swag

Generate swagger from comments

Docs -> [github.com/swaggo/swag](https://github.com/swaggo/swag)

Instal:
```bash
go get -u github.com/swaggo/swag/cmd/swag
go install github.com/swaggo/swag/cmd/swag@latest
```

Generate docs:
```bash
swag init --output docs/swagger --dir cmd
```

How to check docs?:
1) Run application
  ```bash
  make run
  ```
2) Go to [localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

How to write comments? -> [comments](https://github.com/swaggo/swag#declarative-comments-format)
