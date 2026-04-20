#!/usr/bin/env bash
# ─────────────────────────────────────────────────────────────────────────────
#  logs.sh  —  Muestra los logs en tiempo real de un consumidor específico
#
#  Uso:
#    ./logs.sh                    # menú interactivo
#    ./logs.sh consumer-go        # sigue logs de ese consumidor
#    ./logs.sh all                # muestra logs de todos los consumidores
# ─────────────────────────────────────────────────────────────────────────────

CONSUMERS=(
  "consumer-python-1  ←  queue.python1   (Python)"
  "consumer-python-2  ←  queue.python2   (Python)"
  "consumer-node      ←  queue.node      (Node.js)"
  "consumer-go        ←  queue.go        (Go)"
  "ALL                —  todos a la vez"
)

CONSUMER_NAMES=(
  "consumer-python-1"
  "consumer-python-2"
  "consumer-node"
  "consumer-go"
  "all"
)

if [[ "$1" == "all" ]]; then
  docker compose logs -f consumer-python-1 consumer-python-2 consumer-node consumer-go
  exit 0
fi

if [[ -n "$1" ]]; then
  docker compose logs -f "$1"
  exit 0
fi

echo ""
echo "  ╔══════════════════════════════════════════╗"
echo "  ║       RabbitMQ — Logs de Consumidor      ║"
echo "  ╚══════════════════════════════════════════╝"
echo ""
for i in "${!CONSUMERS[@]}"; do
  echo "  [$((i+1))] ${CONSUMERS[$i]}"
done
echo ""
read -rp "  Elige un consumidor [1-5]: " CHOICE

INDEX=$((CHOICE - 1))
if [[ $INDEX -lt 0 || $INDEX -ge ${#CONSUMER_NAMES[@]} ]]; then
  echo "  ✗ Opción inválida."
  exit 1
fi

SERVICE="${CONSUMER_NAMES[$INDEX]}"

if [[ "$SERVICE" == "all" ]]; then
  docker compose logs -f consumer-python-1 consumer-python-2 consumer-node consumer-go
else
  docker compose logs -f "$SERVICE"
fi
