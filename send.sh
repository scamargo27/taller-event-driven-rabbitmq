#!/usr/bin/env bash
# Uso:
#   ./send.sh <productor> "<mensaje>" [cantidad]
#
# Productores disponibles: python1, python2, node, go
#
# Ejemplos:
#   ./send.sh python1 "Hola desde Python - Producer 1"
#   ./send.sh go "Test de carga" 20
#   ./send.sh python1 "msg A" & ./send.sh go "msg B"

set -e

declare -A SERVICE_MAP=(
  [python1]="producer-python-1"
  [python2]="producer-python-2"
  [node]="producer-node"
  [go]="producer-go"
)

declare -A CMD_MAP=(
  [python1]="python producer.py"
  [python2]="python producer.py"
  [node]="node producer.js"
  [go]="./producer"
)

if [[ $# -lt 2 ]]; then
  echo ""
  echo "  Uso: ./send.sh <productor> \"<mensaje>\" [cantidad]"
  echo ""
  echo "  Productores: python1 | python2 | node | go"
  echo ""
  echo "  Ejemplos:"
  echo "    ./send.sh python1 \"Hola desde Python - Producer 1\""
  echo "    ./send.sh go \"Test de carga\" 20"
  echo "    ./send.sh python1 \"msg A\" & ./send.sh go \"msg B\""
  echo ""
  exit 1
fi

KEY="$1"
MESSAGE="$2"
COUNT="${3:-1}"

SERVICE="${SERVICE_MAP[$KEY]}"
CMD="${CMD_MAP[$KEY]}"

if [[ -z "$SERVICE" ]]; then
  echo "  ✗ Productor '$KEY' no reconocido. Usa: python1 | python2 | node | go"
  exit 1
fi

echo ""
echo "  ▶ [$SERVICE] enviando $COUNT mensaje(s): \"$MESSAGE\""
docker exec "$SERVICE" $CMD "$MESSAGE" "$COUNT"
echo ""