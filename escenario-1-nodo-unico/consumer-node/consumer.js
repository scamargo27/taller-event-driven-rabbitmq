const amqp = require("amqplib");

const CONSUMER_ID = process.env.CONSUMER_ID  || "consumer-node";
const QUEUE_NAME  = process.env.QUEUE_NAME   || "queue.A";
const HOST        = process.env.RABBITMQ_HOST || "rabbitmq";
const USER        = process.env.RABBITMQ_USER || "admin";
const PASS        = process.env.RABBITMQ_PASS || "admin123";

const URL = `amqp://${USER}:${PASS}@${HOST}`;

async function connect() {
  while (true) {
    try {
      const conn = await amqp.connect(URL);
      return conn;
    } catch {
      console.log(`[${CONSUMER_ID}] RabbitMQ no disponible, reintentando en 3s...`);
      await new Promise(r => setTimeout(r, 3000));
    }
  }
}

async function main() {
  const conn = await connect();
  const ch   = await conn.createChannel();
  await ch.assertQueue(QUEUE_NAME, { durable: true });
  ch.prefetch(1);

  console.log(`[${CONSUMER_ID}] Escuchando cola: ${QUEUE_NAME}  — esperando mensajes...\n`);

  ch.consume(QUEUE_NAME, (msg) => {
    if (!msg) return;
    try {
      const data = JSON.parse(msg.content.toString());
      console.log("┌─────────────────────────────────────────");
      console.log(`│  CONSUMIDOR : ${CONSUMER_ID}`);
      console.log(`│  COLA       : ${QUEUE_NAME}`);
      console.log(`│  DE         : ${data.from || "?"}`);
      console.log(`│  MENSAJE    : ${data.message || "?"}`);
      console.log(`│  TIMESTAMP  : ${data.timestamp || "?"}`);
      console.log("└─────────────────────────────────────────\n");
    } catch (e) {
      console.error(`[ERROR] No se pudo parsear el mensaje: ${e.message}`);
    }
    ch.ack(msg);
  });

  process.on("SIGINT", async () => {
    console.log("Consumidor detenido.");
    await conn.close();
    process.exit(0);
  });
}

main().catch(console.error);