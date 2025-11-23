build:
	go build -o avito ./cmd/reviewer-service

run:
	CONFIG_PATH=./config/local.yaml go run ./cmd/reviewer-service

docker-build:
	docker build -t avito-service .

docker-up:
	docker-compose up -d --build

docker-down:
	docker-compose down

migrate-up:
	docker-compose run --rm migrate

migrate-down:
	docker-compose run --rm migrate down 1
