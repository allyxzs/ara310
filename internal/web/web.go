// Package web implementa a interface web local do ARA 310
// (net/http, biblioteca padrão). GET / serve a página;
// POST /api/solve resolve o pedido em JSON.
package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/allyxzs/ara310/internal/agent"
)

const page = `<!doctype html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 310 · Geometria Computacional</title><style>
:root{--bg:#04141a;--card:#0a2530;--line:#0e7490;--text:#f0fdff;--muted:#a5d8e8;--teal:#00ADD8;--amber:#FF7A00}
*{box-sizing:border-box}body{margin:0;font-family:Inter,system-ui,sans-serif;color:var(--text);
background:radial-gradient(900px 500px at 15% -10%,#00add855,transparent),radial-gradient(800px 500px at 90% 0,#ff7a0033,transparent),var(--bg)}
main{max-width:920px;margin:0 auto;padding:48px 20px 72px}
.logo{width:76px;height:76px;border-radius:22px;display:grid;place-items:center;font-size:44px;
background:linear-gradient(135deg,var(--teal),#0891b2);box-shadow:0 18px 50px #00add855}
h1{font-size:clamp(42px,7vw,72px);margin:18px 0 4px;letter-spacing:-.04em}
h1 span{background:linear-gradient(90deg,var(--teal),var(--amber));-webkit-background-clip:text;color:transparent}
.sub{color:var(--muted);font-size:19px;margin:0 0 30px}
.card{background:#071e26cc;border:1px solid var(--line);border-radius:24px;padding:22px;box-shadow:0 24px 70px #0008}
form{display:flex;gap:12px}input{flex:1;background:#04141a;color:var(--text);border:1px solid var(--line);
border-radius:16px;padding:17px 18px;font-size:18px;outline:none;min-width:0}input:focus{border-color:var(--teal)}
button{border:0;border-radius:16px;padding:0 26px;font-size:17px;font-weight:700;cursor:pointer;color:#fff;
background:linear-gradient(90deg,var(--teal),#0891b2)}
.chips{display:flex;flex-wrap:wrap;gap:9px;margin:18px 0 0}
.chip{background:#ffffff10;border:1px solid var(--line);color:var(--muted);border-radius:999px;
padding:8px 13px;font-size:14px;cursor:pointer}.chip:hover{color:var(--text);border-color:var(--teal)}
#result{margin-top:20px;display:none}.op{color:var(--teal);font-weight:800;text-transform:uppercase;
letter-spacing:.12em;font-size:13px}.answer{font-size:clamp(24px,4vw,38px);font-weight:800;margin:8px 0;word-break:break-word}
ol{color:var(--muted);line-height:1.75}code{background:#04141a;border:1px solid var(--line);
border-radius:10px;padding:4px 8px;color:#fdba74}.drawing{margin-top:18px}footer{color:#67b8cc;margin-top:28px;text-align:center}
</style></head><body><main><div class="logo">⬡</div><h1>ARA <span>310</span></h1>
<p class="sub">Um agente com uma função específica: geometria computacional 2D em Go, passo a passo.</p>
<section class="card"><form id="form"><input id="prompt" autocomplete="off"
placeholder="Ex.: distancia de (0,0) a (3,4)" value="distancia de (0,0) a (3,4)">
<button>Resolver</button></form><div class="chips" id="chips"></div>
<div id="result"><div class="op" id="op"></div><div class="answer" id="answer"></div>
<ol id="steps"></ol><p>LaTeX: <code id="latex"></code></p><div class="drawing" id="drawing"></div></div></section>
<footer>ARA 310 · projeto de allyxzs</footer></main><script>
const examples=["distancia de (0,0) a (3,4)","area do triangulo (0,0) (4,0) (0,3)",
"hull de (0,0) (1,1) (2,0) (1,2)","area do circulo raio 5",
"intersecao dos circulos (0,0) r 5 e (6,0) r 5","ponto (1,1) dentro do poligono (0,0) (4,0) (4,4) (0,4)"];
const chips=document.querySelector("#chips"),input=document.querySelector("#prompt");
examples.forEach(text=>{const b=document.createElement("button");b.className="chip";b.textContent=text;
b.onclick=()=>{input.value=text;document.querySelector("#form").requestSubmit()};chips.append(b)});
document.querySelector("#form").addEventListener("submit",async event=>{event.preventDefault();
const response=await fetch("/api/solve",{method:"POST",headers:{"Content-Type":"application/json"},
body:JSON.stringify({prompt:input.value})});const data=await response.json();
document.querySelector("#result").style.display="block";
document.querySelector("#op").textContent=data.operation||"Erro";
document.querySelector("#answer").textContent=data.result||data.error;
document.querySelector("#steps").innerHTML=(data.steps||[]).map(s=>"<li>"+s+"</li>").join("");
document.querySelector("#latex").textContent=data.latex||"";
document.querySelector("#drawing").innerHTML=data.svg||"";});
document.querySelector("#form").requestSubmit();</script></body></html>`

type solveRequest struct {
	Prompt string `json:"prompt"`
}

type solveResponse struct {
	Operation string   `json:"operation,omitempty"`
	Result    string   `json:"result,omitempty"`
	Latex     string   `json:"latex,omitempty"`
	Steps     []string `json:"steps,omitempty"`
	SVG       string   `json:"svg,omitempty"`
	Error     string   `json:"error,omitempty"`
}

func handleSolve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "use POST", http.StatusMethodNotAllowed)
		return
	}
	var req solveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, http.StatusBadRequest, solveResponse{Error: "corpo JSON inválido"})
		return
	}
	res, err := agent.Solve(req.Prompt)
	if err != nil {
		respondJSON(w, http.StatusBadRequest, solveResponse{Error: err.Error()})
		return
	}
	respondJSON(w, http.StatusOK, solveResponse{
		Operation: res.Operation,
		Result:    res.Answer,
		Latex:     res.Latex,
		Steps:     res.Steps,
		SVG:       res.SVG,
	})
}

func respondJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Serve sobe o servidor HTTP local na porta indicada.
func Serve(port int) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, page)
	})
	mux.HandleFunc("/api/solve", handleSolve)
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	fmt.Printf("ARA 310 no ar: http://%s  (Ctrl+C para parar)\n", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		fmt.Fprintln(os.Stderr, "erro no servidor:", err)
	}
}
