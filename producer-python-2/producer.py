import pika
import os
import json
import time

CONSUMER_ID = os.environ.get("CONSUMER_ID",  "consumer-python-1")
QUEUE_NAME  = os.environ.get("QUEUE_NAME",   "queue.python1")
HOST        = os.environ.get("RABBITMQ_HOST", "rabbitmq")
USER        = os.environ.get("RABBITMQ_USER", "admin")
PASS        = os.environ.get("RABBITMQ_PASS", "admin123")

def connect():
    creds = pika.PlainCredentials(USER, PASS)
    while True:
        try:
            conn = pika.BlockingConnection(pika.ConnectionParameters(host=HOST, credentials=creds))
            return conn
        except Exception:
            print(f"[{CONSUMER_ID}] RabbitMQ no disponible, reintentando en 3s...")
            time.sleep(3)

conn = connect()
ch   = conn.channel()
ch.queue_declare(queue=QUEUE_NAME, durable=True)
ch.basic_qos(prefetch_count=1)

print(f"[{CONSUMER_ID}] Escuchando cola: {QUEUE_NAME}  — esperando mensajes...\n")

def callback(ch, method, properties, body):
    try:
        data = json.loads(body)
        print("┌─────────────────────────────────────────")
        print(f"│  CONSUMIDOR : {CONSUMER_ID}")
        print(f"│  COLA       : {QUEUE_NAME}")
        print(f"│  DE         : {data.get('from', '?')}")
        print(f"│  MENSAJE    : {data.get('message', '?')}")
        print(f"│  TIMESTAMP  : {data.get('timestamp', '?')}")
        print("└─────────────────────────────────────────\n")
    except Exception as e:
        print(f"[ERROR] No se pudo parsear el mensaje: {e}")
    ch.basic_ack(delivery_tag=method.delivery_tag)

ch.basic_consume(queue=QUEUE_NAME, on_message_callback=callback)

try:
    ch.start_consuming()
except KeyboardInterrupt:
    print("Consumidor detenido.")
    conn.close()