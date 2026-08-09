.PHONY: run test vet fmt tidy compose-up compose-down smoke

run:
	go run ./cmd/server

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w ./cmd ./internal

tidy:
	go mod tidy

compose-up:
	docker compose up --build -d

compose-down:
	docker compose down -v

smoke:
	curl -sS http://localhost:8080/health
	curl -sS http://localhost:8080/api/v1/vehicles/WVWZZZ1JZXW000001/documents | python3 -m json.tool
