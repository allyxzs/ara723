package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// Interface-objeto: caderneta de fiado de mercearia, papel pautado,
// margem vermelha, furos de espiral e contas riscadas ao pagar.
const pagina = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<title>ARA 723 — Débito Técnico</title>
<style>
body{margin:0;background:#7a5c38;background-image:repeating-linear-gradient(90deg,#7a5c38 0 110px,#715434 110px 113px);font-family:Georgia,serif}
.caderneta{max-width:880px;margin:28px auto;background:#fdf6dd;background-image:repeating-linear-gradient(0deg,transparent 0 31px,#b9cfe8 31px 32px);border-radius:4px 14px 14px 4px;box-shadow:0 18px 40px #0009;padding:26px 44px 34px 96px;position:relative;color:#31456e}
.caderneta:before{content:"";position:absolute;left:72px;top:0;bottom:0;width:2px;background:#e08a8a}
.furos{position:absolute;left:22px;top:30px;bottom:30px;display:flex;flex-direction:column;justify-content:space-between}
.furos i{width:20px;height:20px;border-radius:50%;background:#5d452a;box-shadow:inset 0 2px 4px #000}
h1{font-family:"Segoe Print","Comic Sans MS",cursive;font-weight:normal;margin:0;font-size:36px;transform:rotate(-.5deg)}
.sub{font-family:"Segoe Print",cursive;color:#8a5a2e;margin-top:2px}
table{width:100%;border-collapse:collapse;font-size:15px}
td,th{padding:7px 6px;text-align:left;border-bottom:1px dashed #b9cfe8}
tr.pago td{text-decoration:line-through;color:#9aa3b5}
button.pagar{background:none;border:2px solid #31456e;border-radius:50%;width:30px;height:30px;color:#31456e;cursor:pointer;font-family:cursive}
.total{font-family:"Segoe Print",cursive;font-size:24px;color:#a33}
.carimbo{display:inline-block;border:3px double #a33;color:#a33;padding:2px 12px;border-radius:4px;transform:rotate(-4deg);font-family:monospace;letter-spacing:2px}
textarea{width:100%;height:120px;box-sizing:border-box;background:#fffdf2;border:1px dashed #b9cfe8;font-family:ui-monospace,monospace;padding:10px;color:#31456e}
button.lancar{background:#31456e;color:#fdf6dd;border:none;border-radius:4px;padding:10px 20px;font-family:Georgia,serif;font-size:16px;cursor:pointer}
</style></head><body>
<div class="caderneta">
<div class="furos"><i></i><i></i><i></i><i></i><i></i><i></i></div>
<h1>Caderneta de fiado do código</h1>
<p class="sub">ARA 723 · Débito Técnico — o que pagar primeiro, com juros e tudo</p>
<p><span class="carimbo">FIADO</span> <span class="total" id="total">somando…</span></p>
<table><thead><tr><th></th><th>dívida</th><th>onde</th><th>principal</th><th>juros</th><th>prioridade</th></tr></thead>
<tbody id="itens"></tbody></table>
<p style="font-family:cursive">Clique no ○ para riscar a conta paga e ver o saldo cair.</p>
<hr style="border:none;border-top:1px dashed #b9cfe8">
<p style="font-family:cursive">Lançar código novo na caderneta:</p>
<textarea id="codigo">// TODO: revisar o caixa
func Caixa() int { return 0 }</textarea>
<p><button class="lancar" onclick="lancar()">Lançar na caderneta</button></p>
</div>
<script>
let dados=null; const pagos=new Set();
function mostrar(r){
  dados=r; pagos.clear();
  document.getElementById('itens').innerHTML=r.itens.map((it,i)=>
    '<tr id="linha'+i+'"><td><button class="pagar" onclick="pagar('+i+')">○</button></td><td><b>'+it.tipo+'</b> — '+it.descricao+'</td><td>'+it.arquivo+':'+it.linha+'</td><td>'+it.principal_min+' min</td><td>'+'★'.repeat(it.juros)+'</td><td>'+it.prioridade+'</td></tr>').join('');
  saldo();
}
function saldo(){
  const resta=dados.itens.filter((_,i)=>!pagos.has(i)).reduce((s,it)=>s+it.principal_min,0);
  document.getElementById('total').textContent='saldo: '+resta+' min ('+(resta/60).toFixed(1)+' h) em '+(dados.total_itens-pagos.size)+' dívidas';
}
function pagar(i){
  pagos.has(i)?pagos.delete(i):pagos.add(i);
  document.getElementById('linha'+i).className=pagos.has(i)?'pago':'';
  saldo();
}
async function lancar(){
  const texto=document.getElementById('codigo').value;
  const r=await fetch('/api/analisar',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({nome:'colado.txt',texto})});
  mostrar(await r.json());
}
fetch('/api/demo').then(r=>r.json()).then(mostrar);
</script></body></html>
`

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			escreverJSON(w, 404, map[string]string{"erro": "rota não encontrada"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pagina)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, 200, map[string]any{"ok": true, "agente": "ara723", "versao": versao, "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, 200, Demo())
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			escreverJSON(w, 405, map[string]string{"erro": "use POST"})
			return
		}
		var pedido struct {
			Nome  string `json:"nome"`
			Texto string `json:"texto"`
		}
		if err := json.NewDecoder(r.Body).Decode(&pedido); err != nil {
			escreverJSON(w, 400, map[string]string{"erro": "JSON inválido"})
			return
		}
		if pedido.Nome == "" {
			pedido.Nome = "colado.txt"
		}
		escreverJSON(w, 200, FecharCaderneta(AnalisarTexto(pedido.Nome, pedido.Texto), 1))
	})
	return mux
}

func servir() error {
	fmt.Printf("ARA 723 na caderneta: http://127.0.0.1:%d/ (Ctrl+C para fechar)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), novoMux())
}
