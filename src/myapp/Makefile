.PHONY: init-db setup-docker run-app setup down clean logs check-db restart help fresh-setup force-init-db setup-docker-full health-check docker-down

# Default target
help:
	@echo "Available targets:"
	@echo "  init-db          - Create database initialization scripts"
	@echo "  setup-docker     - Setup and start Docker containers"
	@echo "  setup-docker-full- Setup Docker with forced DB initialization"
	@echo "  force-init-db    - Force database tables creation"
	@echo "  run-app          - Run the Go application"
	@echo "  setup            - Full setup (Docker + app)"
	@echo "  docker-down      - Stop Docker containers"
	@echo "  clean            - Stop containers and remove data"
	@echo "  logs             - Show PostgreSQL logs"
	@echo "  check-db         - Check database tables"
	@echo "  restart          - Quick restart of containers"
	@echo "  fresh-setup      - Complete fresh setup with data cleanup"
	@echo "  health-check     - Check database health"

# Инициализация БД
init-db:
	@echo "Creating database initialization scripts..."
	@mkdir -p docker-entrypoint-initdb.d
	@go run scripts/create_init_sql.go
	@echo "Database initialization script created"

# Принудительная инициализация БД
force-init-db:
	@echo "Forcing database initialization..."
	@sudo docker-compose exec -T postgres psql -U tictactoe_user -d tictactoe_db -f /docker-entrypoint-initdb.d/01-init-tables.sql
	@echo "Database tables created"

# Настройка Docker и запуск (без очистки данных)
setup-docker: init-db
	@echo "Starting Docker containers..."
	@sudo docker-compose down
	@sudo docker-compose up -d postgres
	@echo "Waiting for database to initialize..."
	@sleep 15
	@echo "Docker containers are running and healthy"

# Настройка Docker с принудительной инициализацией БД
setup-docker-full: init-db
	@echo "Starting Docker containers with database initialization..."
	@sudo docker-compose down
	@sudo docker-compose up -d postgres
	@echo "Waiting for database to start..."
	@sleep 10
	@echo "Forcing database initialization..."
	@-sudo docker-compose exec -T postgres psql -U tictactoe_user -d tictactoe_db -f /docker-entrypoint-initdb.d/01-init-tables.sql
	@echo "Docker containers are running and database initialized"

# Запуск приложения
run-app:
	@echo "Starting application..."
	@go run cmd/myapp/main.go

# Полная установка (по шагам)
setup: setup-docker-full run-app

# Полная переустановка с очисткой данных
fresh-setup:
	@echo "Starting fresh setup..."
	@echo "Stopping Docker containers..."
	@-sudo docker-compose down 2>/dev/null || true
	@echo "Removing old database data..."
	@-sudo rm -rf postgres_data 2>/dev/null || true
	@mkdir -p postgres_data
	@echo "Creating database initialization scripts..."
	@mkdir -p docker-entrypoint-initdb.d
	@go run scripts/create_init_sql.go
	@echo "Starting Docker containers..."
	@sudo docker-compose up -d postgres
	@echo "Waiting for database to initialize (30 seconds)..."
	@sleep 30
	@echo "Forcing database initialization..."
	@-sudo docker-compose exec -T postgres psql -U tictactoe_user -d tictactoe_db -f /docker-entrypoint-initdb.d/01-init-tables.sql
	@echo "Checking database tables..."
	@-sudo docker-compose exec postgres psql -U tictactoe_user -d tictactoe_db -c "\dt"
	@echo "Fresh setup completed successfully!"

# Остановка контейнеров
docker-down:
	@echo "Stopping Docker containers..."
	@sudo docker-compose down
	@echo "Docker containers stopped"

# Очистка
clean:
	@echo "Cleaning up Docker containers and data..."
	@sudo docker-compose down -v
	@sudo rm -rf postgres_data docker-entrypoint-initdb.d
	@echo "Cleanup completed"

# Логи
logs:
	@echo "Showing PostgreSQL logs..."
	@sudo docker-compose logs -f postgres

# Проверка БД
check-db:
	@echo "Checking database tables..."
	@sudo docker-compose exec postgres psql -U tictactoe_user -d tictactoe_db -c "\dt"

# Быстрая перезагрузка
restart: docker-down setup-docker
	@echo "Restart completed"

# Проверка здоровья БД
health-check:
	@echo "Checking database health..."
	@sudo docker-compose exec postgres pg_isready -U tictactoe_user -d tictactoe_db