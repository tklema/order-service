# Order Service

## Описание

Микросервис для обработки и хранения заказов с интеграцией Kafka и кэшированием данных.

Сервис предоставляет REST API для получения информации о заказах и интегрируется с Kafka для получения новых заказов. Также имеется простой web-интерфейс Основные функции:

- Получение заказов по UID через HTTP API

- Сохранение заказов из Kafka в PostgreSQL

- Кэширование часто запрашиваемых заказов в памяти

- Валидация входящих данных

## Технологии

- GoLang

- PostgreSQL

- Kafka

- In-memory LRU кэш

- HTTP-роутер: chi

- Docker Compose

- HTML/CSS/JS

- Python

## Запуск приложения

1. Клонировать репозиторий

2. Создать БД и пользователя с правами

```
CREATE DATABASE order_service;
CREATE USER order_user WITH PASSWORD 'secure_password';
GRANT ALL PRIVILEGES ON DATABASE order_service TO order_user;
```

```
GRANT CONNECT ON DATABASE order_service TO order_user;
GRANT USAGE ON SCHEMA public TO order_user;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO order_user;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO order_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL PRIVILEGES ON TABLES TO order_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL PRIVILEGES ON SEQUENCES TO order_user;
```

3. Запустить скрипт init.sql

```cmd
psql -U postgres -f init.sql
```

4. Запустить кафку и сервис

```
docker-compose up -d
go run cmd/main.go
```

Сервис будет доступен на http://localhost:8080

## Генерация тестовых данных

Запуск скрипта создания и отправки заказов в кафку

```
python script.py
```

## API

- `GET /order/{order_uid}` - получение информации о заказе по его `order_uid`

## Архитектура

1. Kafka Consumer

- Подписывается на топик с заказами

- При получении нового сообщения:

- - Парсит JSON в структуру Order

- - Сохраняет заказ в репозиторий

2. HTTP Handler

- Обрабатывает запросы на /order/{order_uid}

- При получении запроса:

- - Проверяет наличие заказа в кэше

- - Если нет в кэше - запрашивает из БД

- - Обновляет кэш, если заказ есть в БД

- - Возвращает данные в JSON формате

3. Repository

- Координирует взаимодействие между кэшем и БД

- Реализует стратегию "Cache-Aside":

- - Проверяет кэш

- - При промахе проверяет БД

- - Обновляет кэш при наличии заказа в БД

- Сохраняет заказ в БД, не трогая кэш

- Восстанавливает кэш данными из БД при запуске сервиса

4. Cache (LRU)

- При добавлении и достижении лимита удаляет самый старый элемент, на его место ставит новый

- Автоматически восстанавливается данными из БД при запуске сервиса

5. Database (PostgreSQL)

- Хранит данные в нормализованной структуре:

- - Основная таблица orders

- - Связанные таблицы deliveries, payments, items

- Операции выполняются с использованием транзакция

6. Validator

- Валидирует данные по определенной логике

- - Проверяется наличие обязательных полей

- - Проверяются форматы (email, phone)

- - Проверяется согласованность данных

## Особенности

1. Graceful Shutdown

2. Постоянные перезапуски попытки чтения с кафки

3. Подробное логирование

4. Быстрый доступ к часто запрашиваемым заказам через кэш

5. Автоматическое восстановление кэша

6. Обработка накопленных сообщений в Kafka
