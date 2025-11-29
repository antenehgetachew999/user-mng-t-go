        run:
	go run ./cmd/app

tidy:
	go mod tidy

build:
	go build -o app ./cmd/app

docker:
	docker build -t go-clean-app .
