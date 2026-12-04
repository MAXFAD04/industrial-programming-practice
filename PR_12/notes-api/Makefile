.PHONY: swagger check run test
swagger:
	go run -mod=mod github.com/swaggo/swag/cmd/swag init -g cmd/api/main.go -o docs --parseInternal --outputTypes go,json,yaml
	cp docs/swagger.yaml api/swagger.yaml
	go run ./cmd/checkspec docs/swagger.json
check:
	go run ./cmd/checkspec docs/swagger.json
run:
	go run ./cmd/api
test:
	go test ./... -v
