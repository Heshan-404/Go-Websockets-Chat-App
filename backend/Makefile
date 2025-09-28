migrateup:
	migrate -path db/migrations -database "postgresql://postgres:postgres@localhost:5432/go-chat-app?sslmode=disable" -verbose up

migratedown:
	migrate -path db/migrations -database "postgresql://postgres:postgres@localhost:5432/go-chat-app?sslmode=disable" -verbose disown

.PHONY: migratedown migrateup