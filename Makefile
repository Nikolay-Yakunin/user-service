
SRC_FILES=

run:
	go run cmd/main.go

golangci-lint:
	golangci-lint run 
# 	golangci-lint fmt .

lint: golangci-lint

fmt:
	golangci-lint fmt 

swaggo-check:
	swag fmt

swaggo-gen:
	swag init --dir cmd
