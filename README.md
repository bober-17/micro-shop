# 🛒 micro-shop

Микросервисное приложение интернет-магазина на Go для изучения распределённых систем и паттернов микросервисной архитектуры.

## 📋 Описание

Учебный проект, демонстрирующий практическую реализацию микросервисной архитектуры: два независимых сервиса (заказы и склад) взаимодействуют синхронно через gRPC и асинхронно через RabbitMQ, каждый с изолированной PostgreSQL базой данных.

## 🏗️ Архитектура

**Компоненты:**
- **Order Service** — управление заказами (Gin REST API, порт 8080)
- **Inventory Service** — управление складом (gRPC сервер, порт 50051)
- **NGINX** — API Gateway (порт 8000)
- **RabbitMQ** — Message Broker (порт 5672, UI 15672)
- **PostgreSQL** — 2 отдельные БД (Database per Service)

## 🎯 Реализованные паттерны

- **Database per Service** — изоляция данных между сервисами
- **API Gateway** — единая точка входа через NGINX
- **Event-Driven Architecture** — асинхронная коммуникация через RabbitMQ
- **Repository Pattern** — абстракция слоя данных
- **Layered Architecture** — разделение на Transport, Service, Repository

## 🛠️ Технологии

- Go, Gin, gRPC, GORM
- PostgreSQL, RabbitMQ, NGINX
- Protocol Buffers, Docker, Docker Compose


### Установка

```bash
# Клонирование
git clone https://github.com/yourusername/micro-shop.git
cd micro-shop

# Генерация proto файлов
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.28.1
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.2.0

cd proto
protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    inventory.proto
cd ..

# Копирование proto в сервисы
cp -r proto order-service/
cp -r proto inventory-service/

# Инициализация модулей
cd order-service && go mod tidy && cd ..
cd inventory-service && go mod tidy && cd ..
```

### Запуск

```bash
# Запуск всех сервисов
docker-compose up --build

# Или в фоновом режиме
docker-compose up -d --build
```

Приложение готово когда увидите:
```
inventory-service_1 | gRPC server starting on port 50051
order-service_1     | Order Service starting on port 8080
```

## 📡 API

### Создание заказа
```bash
curl -X POST http://localhost:8000/orders \
  -H "Content-Type: application/json" \
  -d '{"product_id": 1, "quantity": 2}'
```

### Получение заказов
```bash
# Все заказы
curl http://localhost:8000/orders

# Конкретный заказ
curl http://localhost:8000/orders/1
```

### Health Check
```bash
curl http://localhost:8000/health
```

## 🧪 Тестирование

```bash
# Автоматический тест
bash test.sh

# Проверка резервирования товара
docker-compose exec inventory-db psql -U inventoryuser -d inventorydb -c \
  "SELECT id, name, quantity FROM products;"

# RabbitMQ Management UI
open http://localhost:15672
# Логин: guest, Пароль: guest
```

## 📊 Поток создания заказа

1. Client → POST /orders (NGINX)
2. Order Service → gRPC вызов Inventory Service (проверка наличия)
3. Order Service → Сохранение заказа в БД
4. Order Service → Публикация события в RabbitMQ
5. Inventory Service → Получение события из очереди
6. Inventory Service → Резервирование товара в БД

## 🗂️ Структура проекта

```
micro-shop/
├── proto/                    # Protocol Buffers определения
├── order-service/            # Сервис заказов
│   ├── cmd/main.go
│   └── internal/
│       ├── transport/        # HTTP + RabbitMQ
│       ├── service/          # Бизнес-логика
│       ├── repository/       # Работа с БД
│       └── models/
├── inventory-service/        # Сервис склада
│   ├── cmd/main.go
│   └── internal/
│       ├── transport/        # gRPC + RabbitMQ
│       ├── service/
│       ├── repository/
│       └── models/
├── nginx/                    # Конфигурация NGINX
├── docker-compose.yaml
└── README.md
```

## 🔍 Что изучено

- Микросервисная архитектура и её паттерны
- Синхронная (gRPC) и асинхронная (RabbitMQ) коммуникация
- Database per Service и изоляция данных
- Event-Driven Architecture
- Контейнеризация и оркестрация
- Обработка распределённых транзакций
- Health checks и graceful shutdown

## 📝 Примечания

- Это **учебный проект**, не предназначенный для production
- Отсутствуют: аутентификация, circuit breaker, distributed tracing
- Eventual consistency — заказ создаётся сразу, резервирование асинхронно