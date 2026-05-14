#!/usr/bin/env bash

set -euo pipefail

base_url="http://127.0.0.1:8080"

echo "GET /"
curl -sS -i "${base_url}/"
echo

echo
echo "POST /startScenario"
curl -sS -i \
  -X POST \
  -H 'Accept: application/json' \
  -H 'Content-Type: application/json' \
  -d '{}' \
  "${base_url}/startScenario"
echo

echo
echo "POST /calculatePrice"
curl -sS -i \
  -X POST \
  -H 'Accept: application/json' \
  -H 'Content-Type: application/json' \
  -d '{
    "person_id": "Bald Eagle",
    "visit_id": "1",
    "date": "2023-07-23",
    "dropped_fractions": [
      {
        "amount_dropped": 15,
        "fraction_type": "Green waste"
      },
      {
        "amount_dropped": 39,
        "fraction_type": "Construction waste"
      }
    ]
  }' \
  "${base_url}/calculatePrice"
echo
