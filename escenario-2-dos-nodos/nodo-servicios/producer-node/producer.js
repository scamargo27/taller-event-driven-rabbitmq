const amqp = require("amqplib");

const PRODUCER_ID  = process.env.PRODUCER_ID  || "producer-node";
const TARGET_QUEUE = process.env.TARGET_QUEUE  || "queue.C";
const HOST         = process.env.RABBITMQ_HOST || "rabbitmq";
const USER         = process.env.RABBITMQ_USER || "admin";
const PASS         = process.env.RABBITMQ_PASS || "admin123";

const args = process.argv.slice(2);
if (args.length < 1) {
  console.error("Uso: node producer.js <mensaje> [cantidad]");
  process.exit(1);
}

const text  = args[0];
const count = parseInt(args[1]) || 1;
const URL   = `amqp://${USER}:${PASS}@${HOST}`;

async function main() {
  const conn = await amqp.connect(URL);
  const ch   = await conn.createChannel();
  await ch.assertQueue(TARGET_QUEUE, { durable: true });

  for (let i = 0; i < count; i++) {
    const msg = count === 1 ? text : `${text} [${i+1}/${count}]`;
    const payload = JSON.stringify({
      from:      PRODUCER_ID,
      queue:     TARGET_QUEUE,
      message:   msg,
      timestamp: new Date().toISOString(),
    });
    ch.sendToQueue(TARGET_QUEUE, Buffer.from(payload), { persistent: true });
    console.log(`  ✓ [${PRODUCER_ID}] → ${TARGET_QUEUE}: ${msg}`);
  }

  await ch.close();
  await conn.close();
}

main().catch(console.error);