#!/usr/bin/env bash
# The demo queries, shared by the local and cloud proof captures. Needs ROUTER_URL and REST_URL.
HEADLINE='{ search(q: "couch", limit: 3) { id name score stock price { amount currency } available } }'
PV="python $ROOT/scripts/proofview.py"
pretty() { $PV pretty; }
q_headline() {
  echo "# one federated query: catalogue (Elasticsearch) + inventory (PostgreSQL) + pricing (PostgreSQL, gRPC to inventory)"
  echo "$HEADLINE"; echo
  gql "$HEADLINE" '{}' | pretty
}
q_plan() {
  echo "# gateway query plan for { product(id: p0001) { name stock price available } } (header Apollo-Expose-Query-Plan: true)"
  curl -sS "$ROUTER_URL" -H 'content-type: application/json' -H 'Apollo-Expose-Query-Plan: true' \
    -d '{"query":"{ product(id: \"p0001\") { name stock price { amount currency } available } }"}' | $PV plan
}
q_es() {
  echo "# the one ranked Elasticsearch query (multi_match, name^3 and description, synonym_graph at search time)"
  echo '{"size":3,"query":{"multi_match":{"query":"couch","fields":["name^3","description"]}}}'
  echo; echo "# analyzer for the query text: 'couch' expands through config/synonyms.txt"
  curl -s "$ES_URL/products/_analyze" -H 'content-type: application/json' -d '{"analyzer":"product_search","text":"couch"}' | $PV tokens
  echo; echo "# top hits"
  curl -s "$ES_URL/products/_search" -H 'content-type: application/json' \
    -d '{"size":3,"_source":["name","category"],"query":{"multi_match":{"query":"couch","fields":["name^3","description"]}}}' | $PV hits
}
q_rest() {
  echo "# REST view GET /products/p0001 and the same product from the graph"
  rest="$(curl -s "$REST_URL/products/p0001")"; echo "REST : $rest"
  graph="$(gql '{ product(id: "p0001") { id name description category stock price { amount currency } available } }' '{}' | $PV product)"
  echo "GRAPH: $graph"
  python -c 'import json,sys; print("same data:", json.loads(sys.argv[1]) == json.loads(sys.argv[2]))' "$rest" "$graph"
}
