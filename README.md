# Taller — Arquitectura Event-Driven Multilenguaje con RabbitMQ y Docker

Sistema de mensajería asíncrona con **4 productores** y **4 consumidores** usando RabbitMQ como broker. Cada servicio corre en su propio contenedor Docker. Se usan 3 lenguajes distintos: **Python**, **Node.js** y **Go**.

---

## Tabla de contenidos

- [Tecnologías y servicios](#tecnologías-y-servicios)
- [Pares productor → cola → consumidor](#pares-productor--cola--consumidor)
- [Estructura del repositorio](#estructura-del-repositorio)
- [Requisitos](#requisitos)
- [Escenario 1 — Nodo único](#escenario-1--nodo-único)
- [Escenario 2 — Dos nodos](#escenario-2--dos-nodos)
- [Escenario 3 — Tres nodos](#escenario-3--tres-nodos)
- [Cambiar entre escenarios](#cambiar-entre-escenarios)
- [Formato de mensajes](#formato-de-mensajes)
- [Solución de problemas](#solución-de-problemas)

---

## Tecnologías y servicios

| Servicio          | Lenguaje | Rol        |
|-------------------|----------|------------|
| producer-python-1 | Python   | Productor  |
| producer-python-2 | Python   | Productor  |
| producer-node     | Node.js  | Productor  |
| producer-go       | Go       | Productor  |
| consumer-python-1 | Python   | Consumidor |
| consumer-python-2 | Python   | Consumidor |
| consumer-node     | Node.js  | Consumidor |
| consumer-go       | Go       | Consumidor |

---

## Pares productor → cola → consumidor

Ningún par productor-consumidor comparte lenguaje, lo que demuestra que RabbitMQ permite la correcta comunicación entre servicios sin importar el lenguaje de programación.

| Productor              | Cola    | Consumidor              |
|------------------------|---------|-------------------------|
| producer-python-1 (Python)  | queue.A | consumer-node (Node.js) |
| producer-python-2 (Python)  | queue.B | consumer-go (Go)        |
| producer-node (Node.js)     | queue.C | consumer-python-1 (Python) |
| producer-go (Go)            | queue.D | consumer-python-2 (Python) |

---

## Estructura del repositorio

```
rabbitmq-demo/
│
├── escenario-1-nodo-unico/
│   ├── docker-compose.yml
│   ├── producer-python-1/
│   ├── producer-python-2/
│   ├── producer-node/
│   ├── producer-go/
│   ├── consumer-python-1/
│   ├── consumer-python-2/
│   ├── consumer-node/
│   └── consumer-go/
│
├── escenario-2-dos-nodos/
│   ├── nodo-broker/
│   │   └── docker-compose.yml          ← solo RabbitMQ (Máquina A)
│   └── nodo-servicios/
│       ├── docker-compose.yml          ← 8 servicios apuntando al broker externo
│       ├── producer-python-1/
│       ├── producer-python-2/
│       ├── producer-node/
│       ├── producer-go/
│       ├── consumer-python-1/
│       ├── consumer-python-2/
│       ├── consumer-node/
│       └── consumer-go/
│
└── escenario-3-tres-nodos/
    ├── nodo-broker/
    │   └── docker-compose.yml          ← solo RabbitMQ (Máquina A)
    ├── nodo-python/
    │   ├── docker-compose.yml          ← producer-python-1/2 + consumer-python-1/2
    │   ├── producer-python-1/
    │   ├── producer-python-2/
    │   ├── consumer-python-1/
    │   └── consumer-python-2/
    └── nodo-js-go/
        ├── docker-compose.yml          ← producer-node/go + consumer-node/go
        ├── producer-node/
        ├── producer-go/
        ├── consumer-node/
        └── consumer-go/
```

---

## Requisitos

- Docker Desktop instalado y corriendo en cada máquina participante
- Puertos **5672** (AMQP) y **15672** (Management UI) disponibles en la máquina broker
- En los escenarios 2 y 3: todas las máquinas deben estar conectadas a la **misma red Wi-Fi** y pertenecer al **mismo rango de IPs** (por ejemplo `192.168.10.X`)

> ⚠️ **Importante sobre la red:** Si una máquina está conectada por cable y otra por Wi-Fi, pueden terminar en subredes distintas (por ejemplo `192.168.0.X` vs `192.168.10.X`) y no podrán comunicarse. Verifica siempre con `ipconfig` que todas las máquinas tienen IPs en el mismo rango antes de levantar los servicios.

---

## Escenario 1 — Nodo único

Todos los servicios corren en la misma máquina. No se requiere configuración de red externa.

### Levantar el sistema

```powershell
cd escenario-1-nodo-unico
docker compose build
docker compose up -d
docker compose ps    # deben verse 9 contenedores Up
```

### Ver consumidores

```powershell
# Solo mensajes nuevos (recomendado para demostraciones)
docker compose logs -f --tail=0 consumer-python-1 consumer-python-2 consumer-node consumer-go

# Con historial reciente
docker compose logs -f --tail=10 consumer-python-1 consumer-python-2 consumer-node consumer-go
```

### Enviar mensajes

```powershell
# Python 1 → Node.js
docker exec producer-python-1 python producer.py "Hola desde Python - Producer 1" 1

# Python 2 → Go
docker exec producer-python-2 python producer.py "Hola desde Python - Producer 2" 1

# Node.js → Python 1
docker exec producer-node node producer.js "Hola desde Node - Producer Node" 1

# Go → Python 2
docker exec producer-go ./producer "Hola desde Go - Producer Go" 1
```

### Ráfaga de mensajes

```powershell
docker exec producer-python-1 python producer.py "Test de carga" 10
```

### Mensajes simultáneos (abrir dos terminales al mismo tiempo)

```powershell
# Terminal 2
docker exec producer-python-1 python producer.py "Mensaje simultáneo Python" 1

# Terminal 3
docker exec producer-go ./producer "Mensaje simultáneo Go" 1
```

### Interfaz de administración

```
http://localhost:15672
Usuario:    admin
Contraseña: admin123
```

### Detener

```powershell
docker compose down
```

---

## Escenario 2 — Dos nodos

El broker corre en una máquina dedicada y los 8 servicios en otra.

### IPs del escenario

| Máquina   | Rol                               | IP            |
|-----------|-----------------------------------|---------------|
| Máquina A | Broker (RabbitMQ)                 | 192.168.10.22 |
| Máquina B | Servicios (productores + consumidores) | 192.168.10.21 |

> ⚠️ **Si tus IPs son diferentes**, edita `RABBITMQ_HOST` en `escenario-2-dos-nodos/nodo-servicios/docker-compose.yml`. Busca todas las líneas `RABBITMQ_HOST: 192.168.10.22` y reemplázalas con la IP real de tu Máquina A. Para obtener la IP ejecuta `ipconfig` y busca la **Dirección IPv4** del adaptador Wi-Fi.

### Paso 1 — Máquina A: abrir puertos del firewall (una sola vez, como Administrador)

```powershell
New-NetFirewallRule -DisplayName "RabbitMQ AMQP" -Direction Inbound -Protocol TCP -LocalPort 5672 -Action Allow
New-NetFirewallRule -DisplayName "RabbitMQ UI"  -Direction Inbound -Protocol TCP -LocalPort 15672 -Action Allow
```

### Paso 2 — Máquina A: levantar el broker

```powershell
cd escenario-2-dos-nodos\nodo-broker
docker compose up -d
docker compose ps    # debe verse rabbitmq Up
```

### Paso 3 — Máquina B: verificar conectividad

```powershell
Test-NetConnection -ComputerName 192.168.10.22 -Port 5672
# TcpTestSucceeded : True  ← conexión correcta
```

Si el resultado es `False`, revisa que ambas máquinas estén en la misma red Wi-Fi y que los puertos estén abiertos en la Máquina A.

### Paso 4 — Máquina B: levantar los servicios

```powershell
cd escenario-2-dos-nodos\nodo-servicios
docker compose build
docker compose up -d
docker compose ps    # deben verse 8 contenedores Up
```

### Ver consumidores (Máquina B)

```powershell
docker compose logs -f --tail=0 consumer-python-1 consumer-python-2 consumer-node consumer-go
```

### Enviar mensajes (Máquina B)

```powershell
docker exec producer-python-1 python producer.py "Hola desde Python - Producer 1" 1
docker exec producer-python-2 python producer.py "Hola desde Python - Producer 2" 1
docker exec producer-node node producer.js "Hola desde Node - Producer Node" 1
docker exec producer-go ./producer "Hola desde Go - Producer Go" 1
```

### Interfaz de administración

Accesible desde cualquier máquina en la red:
```
http://192.168.10.22:15672
Usuario:    admin
Contraseña: admin123
```

### Detener

```powershell
# Máquina B — servicios
cd escenario-2-dos-nodos\nodo-servicios
docker compose down

# Máquina A — broker
cd escenario-2-dos-nodos\nodo-broker
docker compose down
```

---

## Escenario 3 — Tres nodos

El broker corre en una máquina dedicada. Los servicios Python corren en una segunda máquina y los servicios Node.js/Go en una tercera. La comunicación es completamente cruzada entre nodos.

### IPs del escenario

| Máquina   | Rol                          | IP            |
|-----------|------------------------------|---------------|
| Máquina A | Broker (RabbitMQ)            | 192.168.10.22 |
| Máquina B | Nodo Python                  | 192.168.10.21 |
| Máquina C | Nodo JS/Go                   | 192.168.10.20 |

> ⚠️ **Si tus IPs son diferentes**, edita `RABBITMQ_HOST` en ambos archivos:
> - `escenario-3-tres-nodos/nodo-python/docker-compose.yml`
> - `escenario-3-tres-nodos/nodo-js-go/docker-compose.yml`
>
> Reemplaza `192.168.10.22` con la IP real de tu Máquina A en todos los servicios de ambos archivos.

### Flujo de comunicación entre nodos

```
Máquina B (Python)                    Máquina A (Broker)          Máquina C (JS/Go)
producer-python-1 → queue.A ─────────►  RabbitMQ  ◄────────────── consumer-node
producer-python-2 → queue.B ─────────►            ◄────────────── consumer-go
consumer-python-1 ← queue.C ◄─────────            ──────────────► producer-node
consumer-python-2 ← queue.D ◄─────────            ──────────────► producer-go
```

### Paso 1 — Máquina A: abrir puertos (si no se hizo en el escenario 2)

```powershell
New-NetFirewallRule -DisplayName "RabbitMQ AMQP" -Direction Inbound -Protocol TCP -LocalPort 5672 -Action Allow
New-NetFirewallRule -DisplayName "RabbitMQ UI"  -Direction Inbound -Protocol TCP -LocalPort 15672 -Action Allow
```

### Paso 2 — Máquina A: levantar el broker

```powershell
cd escenario-3-tres-nodos\nodo-broker
docker compose up -d
```

### Paso 3 — Máquina B: levantar nodo Python

```powershell
cd escenario-3-tres-nodos\nodo-python
docker compose build
docker compose up -d
docker compose ps    # deben verse 4 contenedores Up
```

### Paso 4 — Máquina C: levantar nodo JS/Go

```powershell
cd escenario-3-tres-nodos\nodo-js-go
docker compose build
docker compose up -d
docker compose ps    # deben verse 4 contenedores Up
```

### Ver consumidores

```powershell
# Máquina B — consumidores Python (reciben mensajes de Node/Go desde Máquina C)
docker compose logs -f --tail=0 consumer-python-1 consumer-python-2

# Máquina C — consumidores JS/Go (reciben mensajes de Python desde Máquina B)
docker compose logs -f --tail=0 consumer-node consumer-go
```

### Enviar mensajes

```powershell
# Desde Máquina B — Python publica, Node/Go consumen en Máquina C
docker exec producer-python-1 python producer.py "Hola desde Python 1 hacia Node.js" 1
docker exec producer-python-2 python producer.py "Hola desde Python 2 hacia Go" 1

# Desde Máquina C — Node/Go publican, Python consume en Máquina B
docker exec producer-node node producer.js "Hola desde Node hacia Python 1" 1
docker exec producer-go ./producer "Hola desde Go hacia Python 2" 1
```

### Ráfaga y mensajes simultáneos

```powershell
# Ráfaga desde Máquina B
docker exec producer-python-1 python producer.py "Test de carga" 10

# Simultáneo: Terminal en Máquina B + Terminal en Máquina C al mismo tiempo
# Máquina B:
docker exec producer-python-1 python producer.py "Mensaje Python" 1
# Máquina C (al mismo tiempo):
docker exec producer-go ./producer "Mensaje Go" 1
```

### Interfaz de administración

```
http://192.168.10.22:15672
Usuario:    admin
Contraseña: admin123
```

### Detener

```powershell
# Máquina B
cd escenario-3-tres-nodos\nodo-python
docker compose down

# Máquina C
cd escenario-3-tres-nodos\nodo-js-go
docker compose down

# Máquina A
cd escenario-3-tres-nodos\nodo-broker
docker compose down
```

---

## Cambiar entre escenarios

> ⚠️ **Siempre bajar el escenario activo antes de levantar otro.** Los contenedores tienen los mismos nombres entre escenarios y Docker no puede tener dos contenedores con el mismo nombre corriendo al mismo tiempo.

```powershell
# Bajar escenario 1
cd escenario-1-nodo-unico
docker compose down

# Bajar escenario 2 (Máquina B)
cd escenario-2-dos-nodos\nodo-servicios
docker compose down

# Bajar escenario 3 (Máquina B)
cd escenario-3-tres-nodos\nodo-python
docker compose down
```

---

## Formato de mensajes

### JSON publicado en la cola

```json
{
  "from":      "producer-python-1",
  "queue":     "queue.A",
  "message":   "Hola desde Python - Producer 1",
  "timestamp": "2026-04-20T05:14:29Z"
}
```

### Salida en el consumidor

```
┌─────────────────────────────────────────
│  CONSUMIDOR : consumer-node
│  COLA       : queue.A
│  DE         : producer-python-1
│  MENSAJE    : Hola desde Python - Producer 1
│  TIMESTAMP  : 2026-04-20T05:14:29Z
└─────────────────────────────────────────
```


