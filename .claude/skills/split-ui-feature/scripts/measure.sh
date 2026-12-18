#!/usr/bin/env bash
# Prints ui's degree and sampled betweenness from a fresh `graphify update .`, then restores graphify-out/.
# Usage: measure.sh        (run once on main for the "before", once on the branch for the "after")
# GRAPHIFY=/path/to/graphify overrides the binary found on PATH.
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
bin="${GRAPHIFY:-$(command -v graphify || true)}"
[ -x "$bin" ] || { echo "graphify not found (pip install graphifyy into a virtualenv, then set GRAPHIFY)"; exit 1; }
git diff --quiet HEAD -- graphify-out || { echo "graphify-out/ has local changes; restore it first: git checkout -- graphify-out"; exit 1; }
trap 'git checkout -q -- graphify-out' EXIT
read -r -a py < <(head -1 "$bin" | sed -n 's/^#!//p')
case "${py[0]:-}" in *python*|*/env) ;; *) py=(python3) ;; esac
"${py[@]}" -c 'import networkx' 2>/dev/null || { echo "networkx is not importable with: ${py[*]}"; exit 1; }
"$bin" update . >/dev/null 2>&1 || { echo "graphify update failed; run it by hand to see why"; exit 1; }
"${py[@]}" - <<'PY'
import json, networkx as nx
g = json.load(open("graphify-out/graph.json"))
edges = g.get("links") or g.get("edges")
G = nx.Graph()
G.add_nodes_from(n["id"] for n in g["nodes"])
G.add_edges_from((e["source"], e["target"]) for e in edges)
bc = nx.betweenness_centrality(G, k=300, seed=1, normalized=True)
print("ui degree", G.degree("opendocs_ui"), "betweenness", round(bc["opendocs_ui"], 3))
PY
