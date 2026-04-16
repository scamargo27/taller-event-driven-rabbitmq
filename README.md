# RabbitMQ — Sistema Multi-Productor / Multi-Consumidor
## Escenario 1: Nodo único (todos en la misma máquina)

---

## Arquitectura

```
┌─────────────────────────────────────────────────────────────────┐
│                        NODO ÚNICO (Docker)                      │
│                                                                 │
│  PRODUCTORES                BROKER              CONSUMIDORES    │
│  ┌───────────────┐                           ┌───────────────┐  │
│  │producer-py-1  │──► queue.python1 ────────►│consumer-py-1  │  │
│  │  (Python)     │                           │  (Python)     │  │
│  └───────────────┘                           └───────────────┘  │
│  ┌───────────────┐      ┌──────────┐         ┌───────────────┐  │
│  │producer-py-2  │──► queue.python2────────► │consumer-py-2  │  │
│  │  (Python)     │      │RabbitMQ  │         │  (Python)     │  │
│  └───────────────┘      │:5672     │         └───────────────┘  │
│  ┌───────────────┐      │:15672 UI │         ┌───────────────┐  │
│  │producer-node  │──► queue.node ──────────► │consumer-node  │  │
│  │  (Node.js)    │      └──────────┘         │  (Node.js)    │  │
│  └───────────────┘                           └───────────────┘  │
│  ┌───────────────┐                           ┌───────────────┐  │
│  │producer-go    │──► queue.go  ─────────────►│consumer-go   │  │
│  │  (Go)         │                           │  (Go)         │  │
│  └───────────────┘                           └───────────────┘  │
└─────────────────────────────────────────────────────────────────┘
```

### Lenguajes usados
| Servicio          | Lenguaje | Cola destino   |
|-------------------|----------|----------------|
| producer-python-1 | Python   | queue.python1  |
| producer-python-2 | Python   | queue.python2  |
| producer-node     | Node.js  | queue.node     |
| producer-go       | Go       | queue.go       |
| consumer-python-1 | Python   | queue.python1  |
| consumer-python-2 | Python   | queue.python2  |
| consumer-node     | Node.js  | queue.node     |
| consumer-go       | Go       | queue.go       |

---

## Requisitos

- Docker Desktop (o Docker Engine + Docker Compose v2)
- Los puertos **5672** y **15672** deben estar libres

---

## Inicio rápido

### 1. Construir imágenes y levantar el sistema

```bash
# Construir todas las imágenes
docker compose build

# Levantar RabbitMQ + los 4 consumidores
docker compose up -d
```

Los consumidores arrancan solos y quedan escuchando sus colas.  
Los productores **no arrancan** hasta que tú los invoques manualmente.

### 2. Verificar que todo está corriendo

```bash
docker compose ps
```

Deberías ver `rabbitmq`, `consumer-python-1`, `consumer-python-2`,
`consumer-node` y `consumer-go` en estado **Up**.

### 3. Abrir la interfaz de administración de RabbitMQ

Navega a: **http://localhost:15672**  
- Usuario: `admin`  
- Contraseña: `admin123`

Desde ahí puedes ver las colas, mensajes pendientes, tasa de publicación, etc.

---

## Enviar mensajes manualmente

### Opción A — Script interactivo (recomendado)

```bash
chmod +x send.sh
./send.sh
```

Aparece un menú para elegir el productor. Una vez seleccionado, escribe
mensajes y presiona **ENTER**. Cada mensaje va directo a la cola del
consumidor correspondiente. Sal con **Ctrl+C**.

También puedes lanzar un productor directamente:

```bash
./send.sh producer-python-1
./send.sh producer-python-2
./send.sh producer-node
./send.sh producer-go
```

### Opción B — Docker Compose directamente

```bash
docker compose run --rm -it producer-python-1
docker compose run --rm -it producer-python-2
docker compose run --rm -it producer-node
docker compose run --rm -it producer-go
```

---

## Ver respuestas de los consumidores

### Opción A — Script interactivo

```bash
chmod +x logs.sh
./logs.sh          # menú para elegir consumidor
./logs.sh all      # todos a la vez (útil para comparar)
```

### Opción B — Docker Compose directamente

```bash
# Un consumidor específico
docker compose logs -f consumer-python-1
docker compose logs -f consumer-python-2
docker compose logs -f consumer-node
docker compose logs -f consumer-go

# Todos juntos
docker compose logs -f consumer-python-1 consumer-python-2 consumer-node consumer-go
```

---

## Flujo de demostración paso a paso

1. **Terminal 1** — Ver respuestas del consumidor Go:
   ```bash
   ./logs.sh consumer-go
   ```

2. **Terminal 2** — Enviar mensajes desde el productor Go:
   ```bash
   ./send.sh producer-go
   # [producer-go] Mensaje> Hola desde Go!
   # [producer-go] Mensaje> Segundo mensaje
   ```

3. Observa en la **Terminal 1** cómo aparece cada mensaje con su origen,
   cola y timestamp.

4. Repite con cualquier par productor/consumidor para ver la comunicación
   entre distintos lenguajes.

---

## Detener el sistema

```bash
# Detener todo (preserva imágenes y volúmenes)
docker compose down

# Detener y eliminar volúmenes (limpieza completa)
docker compose down -v
```

---

## Estructura del proyecto

```
rabbitmq-demo/
├── docker-compose.yml
├── send.sh                    # lanzador interactivo de productores
├── logs.sh                    # visor interactivo de consumidores
│
├── producer-python-1/
│   ├── Dockerfile
│   └── producer.py
├── producer-python-2/
│   ├── Dockerfile
│   └── producer.py
├── producer-node/
│   ├── Dockerfile
│   ├── package.json
│   └── producer.js
├── producer-go/
│   ├── Dockerfile
│   ├── go.mod
│   └── main.go
│
├── consumer-python-1/
│   ├── Dockerfile
│   └── consumer.py
├── consumer-python-2/
│   ├── Dockerfile
│   └── consumer.py
├── consumer-node/
│   ├── Dockerfile
│   ├── package.json
│   └── consumer.js
└── consumer-go/
    ├── Dockerfile
    ├── go.mod
    └── main.go
```

---

## Formato del mensaje en cola (JSON)

```json
{
  "from":      "producer-go",
  "queue":     "queue.go",
  "message":   "Hola desde Go!",
  "timestamp": "2026-04-15T18:30:00Z"
}
```

---

## Solución de problemas

| Síntoma | Causa probable | Solución |
|---------|---------------|----------|
| Consumidor reinicia constantemente | RabbitMQ aún no está listo | Espera ~15 s; el `healthcheck` lo maneja |
| `Error conectando` en productor Go | RabbitMQ no alcanzó `healthy` | `docker compose ps` → espera estado healthy |
| Puerto 15672 ocupado | Otro proceso en ese puerto | Cambia el mapeo en `docker-compose.yml` |
| `go mod download` falla en build | Sin internet | Verifica conectividad o usa proxy |
