FROM python:3.12-slim
WORKDIR /app
RUN pip install --no-cache-dir pika
COPY consumer.py .
CMD ["python", "-u", "consumer.py"]
