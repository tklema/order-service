from confluent_kafka import Producer
from faker import Faker
import json
import time
import uuid
import random

# Настройки Kafka (из docker-compose)
KAFKA_BOOTSTRAP_SERVERS = "localhost:9092"
KAFKA_TOPIC = "orders"

# Инициализация Faker для генерации тестовых данных
fake = Faker()

def generate_order(i):
    order_uid = "test" + str(i)
    track_number = f"WBILMT{random.randint(10000, 99999)}"

    return {
        "order_uid": order_uid,
        "track_number": track_number,
        "entry": "WBIL",
        "delivery": {
            "name": fake.name(),
            "phone": "+9720000000",
            "zip": fake.zipcode(),
            "city": fake.city(),
            "address": fake.street_address(),
            "region": fake.state(),
            "email": fake.email()
        },
        "payment": {
            "transaction": order_uid,
            "request_id": "",
            "currency": random.choice(["USD", "EUR", "RUB"]),
            "provider": random.choice(["wbpay", "paypal", "stripe"]),
            "amount": random.randint(100, 10000),
            "payment_dt": int(time.time()),
            "bank": random.choice(["alpha", "sber", "tinkoff"]),
            "delivery_cost": random.randint(100, 1000),
            "goods_total": random.randint(50, 500),
            "custom_fee": 0
        },
        "items": [
            {
                "chrt_id": random.randint(1000000, 9999999),
                "track_number": track_number,
                "price": random.randint(100, 1000),
                "rid": str(uuid.uuid4()),
                "name": fake.word().capitalize(),
                "sale": random.randint(0, 70),
                "size": str(random.randint(0, 5)),
                "total_price": random.randint(50, 500),
                "nm_id": random.randint(1000000, 9999999),
                "brand": fake.company(),
                "status": 202
            }
            for _ in range(random.randint(1, 3))
        ],
        "locale": random.choice(["en", "ru", "es"]),
        "internal_signature": "",
        "customer_id": str(uuid.uuid4()),
        "delivery_service": random.choice(["meest", "fedex", "dhl"]),
        "shardkey": str(random.randint(1, 10)),
        "sm_id": random.randint(1, 100),
        "date_created": fake.iso8601(),
        "oof_shard": str(random.randint(1, 3))
    }


def delivery_report(err, msg):
    if err is not None:
        print(f"Message delivery failed: {err}")
    else:
        print(f"Message delivered to {msg.topic()} [{msg.partition()}]")


def produce_messages():
    conf = {
        'bootstrap.servers': KAFKA_BOOTSTRAP_SERVERS,
    }

    producer = Producer(conf)

    i = 1

    try:
        while True:
            order = generate_order(i)
            i += 1
            message = json.dumps(order)

            producer.produce(
                KAFKA_TOPIC,
                value=message,
                callback=delivery_report
            )

            print(f"Sent order: {order['order_uid']}")
            producer.flush()
            time.sleep(random.uniform(0.5, 2.0))

    except KeyboardInterrupt:
        print("Producer stopped")


if __name__ == "__main__":
    produce_messages()