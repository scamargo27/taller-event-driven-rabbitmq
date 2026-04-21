# Taller — Arquitectura Event-Driven Multilenguaje con RabbitMQ y Docker

Sistema de mensajería con 4 productores y 4 consumidores usando RabbitMQ como broker. Cada servicio corre en su propio contenedor Docker. Se usan 3 lenguajes distintos: **Python**, **Node.js** y **Go**.

---

## Lenguajes y servicios

| Servicio          | Lenguaje |
|-------------------|----------|
| producer-python-1 | Python   |
| producer-python-2 | Python   |
| producer-node     | Node.js  |
| producer-go       | Go       |
| consumer-python-1 | Python   |
| consumer-python-2 | Python   |
| consumer-node     | Node.js  |
| consumer-go       | Go       |

## Pares productor → cola → consumidor

Ningún par comparte lenguaje, demostrando que RabbitMQ desacopla completamente la tecnología de cada extremo.

| Productor         | Lenguaje | Cola    | Consumidor        | Lenguaje |
|-------------------|----------|---------|-------------------|----------|
| producer-python-1 | Python   | queue.A | consumer-node     | Node.js  |
| producer-python-2 | Python   | queue.B | consumer-go       | Go       |
| producer-node     | Node.js  | queue.C | consumer-python-1 | Python   |
| producer-go       | Go       | queue.D | consumer-python-2 | Python   |

---

## Escenarios

### Escenario 1 — Nodo único
Todos los servicios (broker + productores + consumidores) corren en la misma máquina.

```
escenario-1-nodo-unico/
├── docker-compose.yml
├── producer-python-1/
├── producer-python-2/
├── producer-node/
├── producer-go/
├── consumer-python-1/
├── consumer-python-2/
├── consumer-node/
└── consumer-go/
```

### Escenario 2 — Dos nodos
El broker corre en una máquina dedicada y los servicios en otra.

```
escenario-2-dos-nodos/
├── nodo-broker/
│   └── docker-compose.yml        ← Máquina A (192.168.10.22)
└── nodo-servicios/
    ├── docker-compose.yml        ← Máquina B (192.168.10.21)
    ├── producer-python-1/
    ├── producer-python-2/
    ├── producer-node/
    ├── producer-go/
    ├── consumer-python-1/
    ├── consumer-python-2/
    ├── consumer-node/
    └── consumer-go/
```

---

## Requisitos

- Docker Desktop instalado y corriendo
- Puertos **5672** y **15672** libres (Escenario 1) o abiertos en firewall (Escenario 2)

---

## Escenario 1 — Instrucciones

### Levantar el sistema

```powershell
cd escenario-1-nodo-unico
docker compose build
docker compose up -d
docker compose ps    # deben verse 9 contenedores Up
```

### Ver consumidores

```powershell
# Todos a la vez (recomendado)
docker compose logs -f --tail=10 consumer-python-1 consumer-python-2 consumer-node consumer-go

# Solo mensajes nuevos
docker compose logs -f --tail=0 consumer-python-1 consumer-python-2 consumer-node consumer-go
```

### Enviar mensajes

```powershell
docker exec producer-python-1 python producer.py "Hola desde Python - Producer 1" 1
docker exec producer-python-2 python producer.py "Hola desde Python - Producer 2" 1
docker exec producer-node node producer.js "Hola desde Node - Producer Node" 1
docker exec producer-go ./producer "Hola desde Go - Producer Go" 1
```

### Ráfaga de mensajes

```powershell
docker exec producer-python-1 python producer.py "Test de carga" 10
```

### Mensajes simultáneos (dos terminales al mismo tiempo)

```powershell
# Terminal 2
docker exec producer-python-1 python producer.py "Mensaje Python" 1

# Terminal 3
docker exec producer-go ./producer "Mensaje Go" 1
```

### Detener

```powershell
docker compose down
```

---

## Escenario 2 — Instrucciones

### Paso 1 — Máquina A: abrir puertos (una sola vez, como Administrador)

```powershell
New-NetFirewallRule -DisplayName "RabbitMQ AMQP" -Direction Inbound -Protocol TCP -LocalPort 5672 -Action Allow
New-NetFirewallRule -DisplayName "RabbitMQ UI" -Direction Inbound -Protocol TCP -LocalPort 15672 -Action Allow
```

### Paso 2 — Máquina A: levantar el broker

```powershell
cd escenario-2-dos-nodos\nodo-broker
docker compose up -d
docker compose ps    # debe verse rabbitmq Up
```

### Paso 3 — Máquina B: levantar los servicios

```powershell
cd escenario-2-dos-nodos\nodo-servicios
docker compose build
docker compose up -d
docker compose ps    # deben verse 8 contenedores Up
```

### Paso 4 — Verificar conectividad desde Máquina B

```powershell
Test-NetConnection -ComputerName 192.168.10.22 -Port 5672
# TcpTestSucceeded : True  ← conexión correcta
```

### Ver consumidores (Máquina B)

```powershell
docker compose logs -f --tail=10 consumer-python-1 consumer-python-2 consumer-node consumer-go
```

### Enviar mensajes (Máquina B)

```powershell
docker exec producer-python-1 python producer.py "Hola desde Python - Producer 1" 1
docker exec producer-python-2 python producer.py "Hola desde Python - Producer 2" 1
docker exec producer-node node producer.js "Hola desde Node - Producer Node" 1
docker exec producer-go ./producer "Hola desde Go - Producer Go" 1
```

### Interfaz de administración RabbitMQ

Accesible desde cualquier máquina en la red:
```
http://192.168.10.22:15672
```
- Usuario: `admin`
- Contraseña: `admin123`

### Detener

```powershell
# Máquina B
cd escenario-2-dos-nodos\nodo-servicios
docker compose down

# Máquina A
cd escenario-2-dos-nodos\nodo-broker
docker compose down
```

---

## Cambiar entre escenarios

Siempre bajar el escenario activo antes de levantar otro, ya que los contenedores tienen los mismos nombres.

```powershell
# Bajar escenario 1
cd escenario-1-nodo-unico
docker compose down

# Bajar escenario 2 (Máquina B)
cd escenario-2-dos-nodos\nodo-servicios
docker compose down
```

---

## Formato del mensaje en cola (JSON)

```json
{
  "from":      "producer-python-1",
  "queue":     "queue.A",
  "message":   "Hola desde Python - Producer 1",
  "timestamp": "2026-04-20T05:14:29Z"
}
```

## Formato de salida en el consumidor

```
┌─────────────────────────────────────────
│  CONSUMIDOR : consumer-node
│  COLA       : queue.A
│  DE         : producer-python-1
│  MENSAJE    : Hola desde Python - Producer 1
│  TIMESTAMP  : 2026-04-20T05:14:29Z
└─────────────────────────────────────────
```

---

## Solución de problemas

| Síntoma | Causa | Solución |
|---------|-------|----------|
| Menos de 9 contenedores en escenario 1 | Algún productor tiene `profiles` en el compose | Verificar que todos los productores tengan `stdin_open: true`, `tty: true` y `command: ["tail", "-f", "/dev/null"]` |
| Productor no responde al `docker exec` | Imagen construida con código viejo | `docker compose build <servicio>` y `docker compose up -d` |
| Consumidores reintentando en escenario 2 | Puerto 5672 bloqueado en Máquina A | Ejecutar comandos de firewall como Administrador |
| `TcpTestSucceeded : False` | Firewall bloqueando o RabbitMQ caído | Verificar firewall y `docker compose ps` en Máquina A |
| Contenedor con nombre duplicado al cambiar escenario | No se bajó el escenario anterior | `docker compose down` en el escenario activo antes de cambiar |
