DB_DSN=postgres://postgres:mysecretpassword@localhost:5434/myapp?sslmode=disable

migrate-up:
	migrate -path migrations -database "$(DB_DSN)" up

migrate-up-one:
	migrate -path migrations -database "$(DB_DSN)" up 1

migrate-down-one:
	migrate -path migrations -database "$(DB_DSN)" down 1

migrate-version:
	migrate -path migrations -database "$(DB_DSN)" version