# migrate
install_migrate:
	go install -tags postgres github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# sqlc 
install_sqlc:
# 	go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
	go get github.com/sqlc-dev/sqlc/cmd/sqlc

# postgres 若本地安装了postgresql，创建镜像时需要调整映射端口！
launch_postgres:
	docker run --name postgres-urls \
		-e POSTGRES_USER=urltest \
		-e POSTGRES_PASSWORD=password \
		-e POSTGRES_DB=urldb \
		-p 5433:5432 \
		-d postgres

# redis
launch_redis:
	docker run --name redis-urls \
		-p 6379:6379 \
		-d redis

databaseURL := "postgres://urltest:password@localhost:5433/urldb?sslmode=disable"
# migrate
migrate_up:
	migrate -path="./database/migrate" -database=${databaseURL} up
# 	migrate -database $(databaseURL) -path ./database/migrate up
# 	migrate -database "postgres://urltest:password@localhost:5432/urldb?sslmode=disable" -path ./database/migrate up


migrate_drop:
	migrate -path="./database/migrate" -database=${databaseURL} drop -f
# 	migrate -database $(databaseURL) -path ./database/migrate drop -f
# 	migrate -database "postgres://urltest:password@localhost:5432/urldb?sslmode=disable" -path ./database/migrate drop -f

# 测试数据库连接
test_db:
	docker exec -it postgres-urls psql -U urltest -d urldb -c "SELECT version();"

# 测试Redis连接
test_redis:
	docker exec -it redis redis-cli ping