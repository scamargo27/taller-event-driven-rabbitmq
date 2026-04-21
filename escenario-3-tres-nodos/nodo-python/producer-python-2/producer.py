import pika
import os
import json
import datetime
import sys

PRODUCER_ID  = os.environ.get("PRODUCER_ID",  "producer-python-1")
TARGET_QUEUE = os.environ.get("TARGET_QUEUE", "queue.A")
HOST         = os.environ.get("RABBITMQ_HOST", "rabbitmq")
USER         = os.environ.get("RABBITMQ_USER", "admin")
PASS         = os.environ.get("RABBITMQ_PASS", "admin123")

if len(sys.argv) < 2:
    print(f"Uso: python producer.py <mensaje> [cantidad]")
    sys.exit(1)

text  = sys.argv[1]
count = int(sys.argv[2]) if len(sys.argv) > 2 else 1

creds = pika.PlainCredentials(USER, PASS)
conn  = pika.BlockingConnection(pika.ConnectionParameters(host=HOST, credentials=creds))
ch    = conn.channel()
ch.queue_declare(queue=TARGET_QUEUE, durable=True)

for i in range(count):
    msg = text if count == 1 else f"{text} [{i+1}/{count}]"
    payload = json.dumps({
        "from":      PRODUCER_ID,
        "queue":     TARGET_QUEUE,
        "message":   msg,
        "timestamp": datetime.datetime.now(datetime.UTC).isoformat()
    })
    ch.basic_publish(
        exchange='',
        routing_key=TARGET_QUEUE,
        body=payload,
        properties=pika.BasicProperties(delivery_mode=2)
    )
    print(f"  ✓ [{PRODUCER_ID}] → {TARGET_QUEUE}: {msg}")

conn.close()