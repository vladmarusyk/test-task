.PHONY: up down test logs products-logs notifications-logs

up:
	docker compose up --build -d

down:
	docker compose down -v

test:
	cd products-service && go test -v -race ./...

logs:
	docker compose logs -f

products-logs:
	docker compose logs -f products-service

notifications-logs:
	docker compose logs -f notifications-service
