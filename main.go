package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// CalculatorInput represents the user-provided inputs
type CalculatorInput struct {
	ValorProducto      float64 `json:"valor_producto"`
	FleteFullfillment  float64 `json:"flete_fullfillment"`
	FleteDevoluciones  float64 `json:"flete_devoluciones"`
	EfectividadLog     float64 `json:"efectividad_logistica"`
	CPAAds             float64 `json:"cpa_ads"`
	FactorCPA          float64 `json:"factor_cpa"`
	MargenUtilidad     float64 `json:"margen_utilidad"`
}

// CalculatorResult represents the computed outputs
type CalculatorResult struct {
	// Main calculations
	CPACosteado       float64 `json:"cpa_costeado"`
	CostosTotales     float64 `json:"costos_totales"`
	PrecioVenta       float64 `json:"precio_venta"`
	Utilidad          float64 `json:"utilidad"`
	PrecioComparacion float64 `json:"precio_comparacion"`

	// Landing page prices
	Precio1Unidad  float64 `json:"precio_1_unidad"`
	Precio2Unidad  float64 `json:"precio_2_unidades"`
	Precio3Unidad  float64 `json:"precio_3_unidades"`

	// Offer prices
	Oferta2Unidades float64 `json:"oferta_2_unidades"`
	Oferta3Unidades float64 `json:"oferta_3_unidades"`

	// Metrics
	MargenContribucion float64 `json:"margen_contribucion"`
	CPAMaximo          float64 `json:"cpa_maximo"`
	BreakevenROAS      float64 `json:"breakeven_roas"`
}

func calculate(input CalculatorInput) CalculatorResult {
	// CPA Costeado = CPA Ads / Factor CPA
	cpaCosteado := input.CPAAds / input.FactorCPA

	// Costos Totales = Valor Producto + Flete con Devoluciones + CPA Costeado
	costosTotales := input.ValorProducto + input.FleteDevoluciones + cpaCosteado

	// Precio de Venta = Costos Totales / (1 - Margen Utilidad)
	precioVenta := costosTotales / (1 - input.MargenUtilidad)

	// Utilidad = Precio Venta - Costos Totales
	utilidad := precioVenta - costosTotales

	// Precio Comparación = Precio Venta * 2
	precioComparacion := precioVenta * 2

	// Datos para Landing
	precio1 := precioVenta
	precio2 := precioVenta*2 - input.FleteDevoluciones - cpaCosteado
	precio3 := precioVenta*3 - input.FleteDevoluciones - cpaCosteado

	// Precios para crear oferta
	oferta2 := precioVenta * 2
	oferta3 := precioVenta * 3

	// Margen de contribución = Valor Producto + Flete con Devoluciones
	margenContribucion := input.ValorProducto + input.FleteDevoluciones

	// CPA Máximo = Margen Contribución * Factor CPA
	cpaMaximo := margenContribucion * input.FactorCPA

	// Breakeven ROAS = Precio Venta / CPA Costeado
	breakevenROAS := 0.0
	if cpaCosteado != 0 {
		breakevenROAS = precioVenta / cpaCosteado
	}

	return CalculatorResult{
		CPACosteado:        cpaCosteado,
		CostosTotales:      costosTotales,
		PrecioVenta:        precioVenta,
		Utilidad:           utilidad,
		PrecioComparacion:  precioComparacion,
		Precio1Unidad:      precio1,
		Precio2Unidad:      precio2,
		Precio3Unidad:      precio3,
		Oferta2Unidades:    oferta2,
		Oferta3Unidades:    oferta3,
		MargenContribucion: margenContribucion,
		CPAMaximo:          cpaMaximo,
		BreakevenROAS:      breakevenROAS,
	}
}

func handleCalculate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var input CalculatorInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid input: "+err.Error(), http.StatusBadRequest)
		return
	}

	result := calculate(input)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, indexHTML)
}

func main() {
	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/api/calculate", handleCalculate)

	port := "2005"
	fmt.Printf("Calculadora Dropshipping corriendo en http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

const indexHTML = `<!DOCTYPE html>
<html lang="es">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>Calculadora de Precios Dropshipping</title>
<link href="https://fonts.googleapis.com/css2?family=DM+Sans:ital,opsz,wght@0,9..40,300;0,9..40,500;0,9..40,700;1,9..40,400&family=Instrument+Serif:ital@0;1&display=swap" rel="stylesheet">
<style>
  :root {
    --bg: #0c0c0e;
    --surface: #161619;
    --surface2: #1e1e22;
    --border: #2a2a30;
    --accent: #c8ff00;
    --accent-dim: #8aad00;
    --text: #e8e8ec;
    --text-muted: #8a8a96;
    --red: #ff4d6a;
    --green: #00e676;
    --blue: #42a5f5;
  }

  * { margin: 0; padding: 0; box-sizing: border-box; }

  body {
    font-family: 'DM Sans', sans-serif;
    background: var(--bg);
    color: var(--text);
    min-height: 100vh;
    overflow-x: hidden;
  }

  .noise {
    position: fixed; inset: 0; z-index: 0; pointer-events: none; opacity: 0.03;
    background-image: url("data:image/svg+xml,%3Csvg viewBox='0 0 256 256' xmlns='http://www.w3.org/2000/svg'%3E%3Cfilter id='n'%3E%3CfeTurbulence type='fractalNoise' baseFrequency='0.9' numOctaves='4' stitchTiles='stitch'/%3E%3C/filter%3E%3Crect width='100%25' height='100%25' filter='url(%23n)'/%3E%3C/svg%3E");
    background-size: 128px;
  }

  .glow {
    position: fixed; top: -200px; left: 50%; transform: translateX(-50%);
    width: 600px; height: 400px; border-radius: 50%;
    background: radial-gradient(ellipse, rgba(200,255,0,0.06) 0%, transparent 70%);
    z-index: 0; pointer-events: none;
  }

  .container {
    position: relative; z-index: 1;
    max-width: 960px; margin: 0 auto; padding: 40px 20px 60px;
  }

  header {
    text-align: center; margin-bottom: 48px;
    animation: fadeDown 0.6s ease-out;
  }

  @keyframes fadeDown { from { opacity: 0; transform: translateY(-20px); } to { opacity: 1; transform: translateY(0); } }
  @keyframes fadeUp { from { opacity: 0; transform: translateY(16px); } to { opacity: 1; transform: translateY(0); } }

  .badge {
    display: inline-block; padding: 4px 14px; border-radius: 20px;
    background: rgba(200,255,0,0.08); border: 1px solid rgba(200,255,0,0.2);
    font-size: 11px; font-weight: 500; letter-spacing: 1.5px; text-transform: uppercase;
    color: var(--accent); margin-bottom: 16px;
  }

  h1 {
    font-family: 'Instrument Serif', serif;
    font-size: clamp(28px, 5vw, 44px); font-weight: 400; line-height: 1.1;
    color: var(--text);
  }

  h1 em { color: var(--accent); font-style: italic; }

  .subtitle { color: var(--text-muted); margin-top: 10px; font-size: 15px; }

  .grid {
    display: grid; grid-template-columns: 1fr 1fr; gap: 24px;
  }

  @media (max-width: 700px) { .grid { grid-template-columns: 1fr; } }

  .card {
    background: var(--surface); border: 1px solid var(--border); border-radius: 16px;
    padding: 28px; animation: fadeUp 0.5s ease-out both;
  }

  .card:nth-child(1) { animation-delay: 0.1s; }
  .card:nth-child(2) { animation-delay: 0.2s; }

  .card-title {
    font-size: 11px; font-weight: 700; letter-spacing: 1.5px; text-transform: uppercase;
    color: var(--text-muted); margin-bottom: 20px;
    display: flex; align-items: center; gap: 8px;
  }

  .card-title::before {
    content: ''; display: block; width: 8px; height: 8px; border-radius: 2px;
    background: var(--accent);
  }

  .field { margin-bottom: 16px; }
  .field:last-child { margin-bottom: 0; }

  label {
    display: flex; justify-content: space-between; align-items: center;
    font-size: 13px; color: var(--text-muted); margin-bottom: 6px;
  }

  label .hint {
    font-size: 11px; color: var(--accent-dim); font-weight: 500;
  }

  input[type="number"] {
    width: 100%; padding: 10px 14px; border-radius: 10px;
    background: var(--surface2); border: 1px solid var(--border);
    color: var(--text); font-family: 'DM Sans', sans-serif; font-size: 15px;
    transition: border-color 0.2s, box-shadow 0.2s;
    -moz-appearance: textfield;
  }

  input::-webkit-outer-spin-button,
  input::-webkit-inner-spin-button { -webkit-appearance: none; margin: 0; }

  input:focus {
    outline: none; border-color: var(--accent);
    box-shadow: 0 0 0 3px rgba(200,255,0,0.08);
  }

  .results-section {
    margin-top: 32px; animation: fadeUp 0.6s ease-out 0.3s both;
  }

  .results-section .section-title {
    font-family: 'Instrument Serif', serif; font-size: 26px; margin-bottom: 20px;
    text-align: center;
  }

  .results-grid {
    display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
    gap: 16px;
  }

  .result-card {
    background: var(--surface); border: 1px solid var(--border); border-radius: 14px;
    padding: 20px; text-align: center;
    transition: transform 0.2s, border-color 0.2s;
  }

  .result-card:hover {
    transform: translateY(-2px); border-color: var(--accent);
  }

  .result-card.highlight {
    background: linear-gradient(135deg, rgba(200,255,0,0.06), rgba(200,255,0,0.02));
    border-color: rgba(200,255,0,0.3);
  }

  .result-label {
    font-size: 11px; font-weight: 600; letter-spacing: 1px; text-transform: uppercase;
    color: var(--text-muted); margin-bottom: 8px;
  }

  .result-value {
    font-family: 'DM Sans', sans-serif; font-size: 24px; font-weight: 700;
  }

  .result-value.positive { color: var(--green); }
  .result-value.accent { color: var(--accent); }
  .result-value.blue { color: var(--blue); }
  .result-value.red { color: var(--red); }

  .sub-section {
    margin-top: 28px;
  }

  .sub-title {
    font-size: 11px; font-weight: 700; letter-spacing: 1.5px; text-transform: uppercase;
    color: var(--text-muted); margin-bottom: 14px; text-align: center;
    display: flex; align-items: center; gap: 12px; justify-content: center;
  }

  .sub-title::before, .sub-title::after {
    content: ''; flex: 1; max-width: 80px; height: 1px; background: var(--border);
  }

  .landing-table {
    width: 100%; border-collapse: collapse;
    background: var(--surface); border-radius: 14px; overflow: hidden;
    border: 1px solid var(--border);
  }

  .landing-table th {
    font-size: 11px; font-weight: 600; letter-spacing: 1px; text-transform: uppercase;
    color: var(--text-muted); padding: 14px 18px; text-align: left;
    background: var(--surface2); border-bottom: 1px solid var(--border);
  }

  .landing-table td {
    padding: 14px 18px; font-size: 15px; font-weight: 500;
    border-bottom: 1px solid var(--border);
  }

  .landing-table tr:last-child td { border-bottom: none; }

  .landing-table .amount { font-weight: 700; color: var(--accent); text-align: right; }
  .landing-table .offer { font-weight: 700; color: var(--blue); text-align: right; }

  .metrics-row {
    display: grid; grid-template-columns: repeat(3, 1fr); gap: 16px; margin-top: 16px;
  }

  @media (max-width: 600px) { .metrics-row { grid-template-columns: 1fr; } }

  .metric-pill {
    background: var(--surface); border: 1px solid var(--border); border-radius: 12px;
    padding: 16px; text-align: center;
  }

  .metric-pill .metric-label { font-size: 11px; color: var(--text-muted); text-transform: uppercase; letter-spacing: 1px; font-weight: 600; }
  .metric-pill .metric-val { font-size: 20px; font-weight: 700; margin-top: 6px; color: var(--text); }

  footer {
    text-align: center; margin-top: 48px; padding-top: 24px;
    border-top: 1px solid var(--border); color: var(--text-muted); font-size: 12px;
  }
</style>
</head>
<body>
<div class="noise"></div>
<div class="glow"></div>

<div class="container">
  <header>
    <div class="badge">Herramienta de cálculo</div>
    <h1>Calculadora de Precios<br><em>Dropshipping</em></h1>
    <p class="subtitle">Calcula costos, precios de venta, utilidad y métricas clave al instante.</p>
  </header>

  <div class="grid">
    <!-- Inputs: Costos -->
    <div class="card">
      <div class="card-title">Costos del Producto</div>
      <div class="field">
        <label>Valor del Producto</label>
        <input type="number" id="valor_producto" value="26000" oninput="calc()">
      </div>
      <div class="field">
        <label>Flete + Fulfillment (aprox)</label>
        <input type="number" id="flete_fullfillment" value="16500" oninput="calc()">
      </div>
      <div class="field">
        <label>Flete con Devoluciones</label>
        <input type="number" id="flete_devoluciones" value="22000" oninput="calc()">
      </div>
      <div class="field">
        <label>Efectividad Logística <span class="hint">0 – 1</span></label>
        <input type="number" id="efectividad_logistica" value="0.75" step="0.01" oninput="calc()">
      </div>
    </div>

    <!-- Inputs: Publicidad -->
    <div class="card">
      <div class="card-title">Publicidad y Márgenes</div>
      <div class="field">
        <label>CPA Ads</label>
        <input type="number" id="cpa_ads" value="15000" oninput="calc()">
      </div>
      <div class="field">
        <label>Factor CPA <span class="hint">ej. 0.65</span></label>
        <input type="number" id="factor_cpa" value="0.65" step="0.01" oninput="calc()">
      </div>
      <div class="field">
        <label>Margen de Utilidad <span class="hint">ej. 0.20 = 20%</span></label>
        <input type="number" id="margen_utilidad" value="0.20" step="0.01" oninput="calc()">
      </div>
    </div>
  </div>

  <!-- Results -->
  <div class="results-section">
    <div class="section-title">Resultados</div>

    <div class="results-grid">
      <div class="result-card">
        <div class="result-label">CPA Costeado</div>
        <div class="result-value" id="r_cpa_costeado">—</div>
      </div>
      <div class="result-card">
        <div class="result-label">Costos Totales</div>
        <div class="result-value red" id="r_costos_totales">—</div>
      </div>
      <div class="result-card highlight">
        <div class="result-label">Precio de Venta</div>
        <div class="result-value accent" id="r_precio_venta">—</div>
      </div>
      <div class="result-card">
        <div class="result-label">Utilidad</div>
        <div class="result-value positive" id="r_utilidad">—</div>
      </div>
      <div class="result-card">
        <div class="result-label">Precio Comparación</div>
        <div class="result-value blue" id="r_precio_comparacion">—</div>
      </div>
    </div>

    <!-- Landing & Offer Table -->
    <div class="sub-section">
      <div class="sub-title">Datos para Landing y Ofertas</div>
      <table class="landing-table">
        <thead>
          <tr>
            <th>Cantidad</th>
            <th style="text-align:right">Precio Landing</th>
            <th style="text-align:right">Precio Oferta</th>
          </tr>
        </thead>
        <tbody>
          <tr>
            <td>1 Unidad</td>
            <td class="amount" id="r_1u">—</td>
            <td class="offer">—</td>
          </tr>
          <tr>
            <td>2 Unidades</td>
            <td class="amount" id="r_2u">—</td>
            <td class="offer" id="r_o2">—</td>
          </tr>
          <tr>
            <td>3 Unidades</td>
            <td class="amount" id="r_3u">—</td>
            <td class="offer" id="r_o3">—</td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Metrics -->
    <div class="sub-section">
      <div class="sub-title">Métricas Clave</div>
      <div class="metrics-row">
        <div class="metric-pill">
          <div class="metric-label">Margen Contribución</div>
          <div class="metric-val" id="r_margen_c">—</div>
        </div>
        <div class="metric-pill">
          <div class="metric-label">CPA Máximo</div>
          <div class="metric-val" id="r_cpa_max">—</div>
        </div>
        <div class="metric-pill">
          <div class="metric-label">Breakeven ROAS</div>
          <div class="metric-val" id="r_roas">—</div>
        </div>
      </div>
    </div>
  </div>

  <footer>Calculadora Dropshipping &mdash; Aplicación Go</footer>
</div>

<script>
const $ = id => document.getElementById(id);
const fmt = n => '$' + Math.round(n).toLocaleString('es-CO');

function calc() {
  const body = {
    valor_producto:       +$('valor_producto').value || 0,
    flete_fullfillment:   +$('flete_fullfillment').value || 0,
    flete_devoluciones:   +$('flete_devoluciones').value || 0,
    efectividad_logistica:+$('efectividad_logistica').value || 0,
    cpa_ads:              +$('cpa_ads').value || 0,
    factor_cpa:           +$('factor_cpa').value || 0,
    margen_utilidad:      +$('margen_utilidad').value || 0,
  };

  fetch('/api/calculate', {
    method: 'POST',
    headers: {'Content-Type':'application/json'},
    body: JSON.stringify(body)
  })
  .then(r => r.json())
  .then(d => {
    $('r_cpa_costeado').textContent     = fmt(d.cpa_costeado);
    $('r_costos_totales').textContent   = fmt(d.costos_totales);
    $('r_precio_venta').textContent     = fmt(d.precio_venta);
    $('r_utilidad').textContent         = fmt(d.utilidad);
    $('r_precio_comparacion').textContent = fmt(d.precio_comparacion);
    $('r_1u').textContent  = fmt(d.precio_1_unidad);
    $('r_2u').textContent  = fmt(d.precio_2_unidades);
    $('r_3u').textContent  = fmt(d.precio_3_unidades);
    $('r_o2').textContent  = fmt(d.oferta_2_unidades);
    $('r_o3').textContent  = fmt(d.oferta_3_unidades);
    $('r_margen_c').textContent = fmt(d.margen_contribucion);
    $('r_cpa_max').textContent  = fmt(d.cpa_maximo);
    $('r_roas').textContent     = d.breakeven_roas.toFixed(2) + 'x';
  });
}

calc();
</script>
</body>
</html>`
