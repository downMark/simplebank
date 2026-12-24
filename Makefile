postgres:
	docker run --name postgres18 -p 5432:5432 -e POSTGRES_USER=root  -e POSTGRES_PASSWORD=123456 -d postgres:18

postgres-start:
	docker start postgres18

createdb:
	docker exec -it postgres18 createdb --username=root --owner=root simple_bank

dropdb:
	docker exec -it postgres18 dropdb simple_bank

migrateup:
	migrate -path db/migration -database "postgresql://root:123456@localhost:5432/simple_bank?sslmode=disable" -verbose up

migrateup1:
	migrate -path db/migration -database "postgresql://root:123456@localhost:5432/simple_bank?sslmode=disable" -verbose up 1

migratedown:
	migrate -path db/migration -database "postgresql://root:123456@localhost:5432/simple_bank?sslmode=disable" -verbose down

migratedown1:
	migrate -path db/migration -database "postgresql://root:123456@localhost:5432/simple_bank?sslmode=disable" -verbose down 1

sqlc:
	sqlc generate

test: 
	go test -v -cover ./...

server:
	go run main.go

mock: 
	mockgen -destination=db/mock/store.go -package=mockdb simplebank/db/sqlc Store
	

.PHONY: postgres postgres-start createdb dropdb migrateup migrateup1 migratedown migratedown1 test server mock