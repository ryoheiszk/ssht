import json
import sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

import h4h_db as db
import h4h_docs as docs
import h4h_flow as flow

HOST = "127.0.0.1"
PORT = 19346
PAGE = """<!doctype html>
<meta charset="utf-8">
<title>H4H SPEC</title>
<style>
body { margin: 0; background: #1e1e1e; color: #ddd; font: 13px system-ui, sans-serif; }
#legend { position: fixed; top: 8px; left: 8px; z-index: 1; background: #1e1e1ecc; padding: 6px 10px; border-radius: 6px; }
#legend span { margin-right: 10px; }
</style>
<div id="legend"></div>
<div id="graph"></div>
<script src="https://cdn.jsdelivr.net/npm/force-graph@1.43.5/dist/force-graph.min.js"></script>
<script>
const STATUS = { drafted: "#9e9e9e", agreed: "#4fc3f7", applied: "#81c784", changed: "#ffb74d" };
const KIND = { parent: "#ffffff55", depends: "#ba68c8" };
const esc = s => s.replace(/[&<>]/g, c => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;" })[c]);
const legend = document.getElementById("legend");
legend.innerHTML =
  Object.entries(STATUS).map(([k, c]) => `<span style="color:${c}">● ${k}</span>`).join("") +
  Object.entries(KIND).map(([k, c]) => `<span style="color:${c}">─ ${k}</span>`).join("");
fetch("/api/graph").then(r => r.json()).then(data => {
  const degree = {};
  data.links.forEach(l => { degree[l.source] = (degree[l.source] || 0) + 1; degree[l.target] = (degree[l.target] || 0) + 1; });
  ForceGraph()(document.getElementById("graph"))
    .graphData(data)
    .backgroundColor("#1e1e1e")
    .nodeVal(n => 1 + (degree[n.id] || 0))
    .nodeColor(n => STATUS[n.status] || "#9e9e9e")
    .nodeLabel(n => `SPEC-${n.id} [${n.status}]<br>${esc(n.title)}`)
    .linkColor(l => KIND[l.kind])
    .linkLineDash(l => l.kind === "depends" ? [4, 2] : null)
    .linkDirectionalArrowLength(4)
    .linkDirectionalArrowRelPos(1)
    .nodeCanvasObjectMode(() => "after")
    .nodeCanvasObject((n, ctx, scale) => {
      if (scale < 1.5) return;
      ctx.font = `${10 / scale}px sans-serif`;
      ctx.fillStyle = "#ddd";
      ctx.textAlign = "center";
      ctx.fillText(`SPEC-${n.id}`, n.x, n.y + 10 / scale + Math.sqrt(1 + (degree[n.id] || 0)) * 4);
    });
}).catch(e => { legend.textContent = `読み込めません: ${e}`; });
</script>
"""


def title(found, id):
    text = docs.content(found, id) or ""
    return next((t.lstrip("-# ").strip() for t in text.splitlines() if t.strip()), "")


def graph():
    con = db.connect(readonly=True)
    if con is None:
        return {"nodes": [], "links": []}
    try:
        found, _ = docs.blocks()
        nodes = [{"id": id, "status": flow.state(con, found, id), "title": title(found, id)} for id in db.ledger(con)]
        links = [{"source": s, "target": d, "kind": k} for s, d, k in con.execute("SELECT src, dst, kind FROM relations ORDER BY src, dst")]
        return {"nodes": nodes, "links": links}
    finally:
        con.close()


class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        path = self.path.split("?")[0]
        if path == "/":
            self.reply(200, "text/html; charset=utf-8", PAGE)
        elif path == "/api/graph":
            self.reply(200, "application/json; charset=utf-8", json.dumps(graph(), ensure_ascii=False))
        else:
            self.reply(404, "text/plain; charset=utf-8", "not found")

    def reply(self, code, type, body):
        data = body.encode("utf-8")
        self.send_response(code)
        self.send_header("Content-Type", type)
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def log_message(self, *args):
        pass


def server(port=PORT):
    return ThreadingHTTPServer((HOST, port), Handler)


def guide(port):
    return f"http://{HOST}:{port}/ で表示中。Ctrl+C で止める\n遠隔で見るときは手元で: ssh -N -L {port}:localhost:{port} <ホスト>"


def main():
    sys.stdout.reconfigure(encoding="utf-8")
    srv = server()
    print(guide(PORT), flush=True)
    try:
        srv.serve_forever()
    except KeyboardInterrupt:
        pass
    finally:
        srv.server_close()


if __name__ == "__main__":
    main()
