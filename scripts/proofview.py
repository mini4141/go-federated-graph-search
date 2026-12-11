"""Small stdin formatters for the proof captures. Usage: proofview.py plan|hits|tokens|pretty"""
import json
import sys


def walk(node, depth=0):
    pad = "  " * depth
    kind = node["kind"]
    if kind in ("Sequence", "Parallel"):
        print(f"{pad}{kind}")
        for child in node["nodes"]:
            walk(child, depth + 1)
    elif kind == "Flatten":
        print(f"{pad}Flatten(path: {node['path']})")
        walk(node["node"], depth + 1)
    elif kind == "Fetch":
        print(f"{pad}Fetch(service: {node['serviceName']})")
        print(f"{pad}  {node['operation']}")


def main():
    mode, doc = sys.argv[1], json.load(sys.stdin)
    if mode == "pretty":
        print(json.dumps(doc, indent=2))
    elif mode == "plan":
        walk(doc["extensions"]["apolloQueryPlan"]["object"]["node"])
        print()
        print("result:", json.dumps(doc["data"]))
    elif mode == "hits":
        for h in doc["hits"]["hits"]:
            print(f"{h['_id']}  score={h['_score']:.3f}  {h['_source']['name']}")
    elif mode == "tokens":
        print("tokens:", [t["token"] for t in doc["tokens"]])
    elif mode == "product":
        print(json.dumps(doc["data"]["product"], separators=(",", ":")))


main()
