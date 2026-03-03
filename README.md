# Calculadora de Precios Dropshipping

Aplicación web escrita en **Go** que replica la funcionalidad de la hoja de cálculo "Costo, Flete, CPA e Utilidad".

## Requisitos

- Go 1.21 o superior

## Ejecución

```bash
go run main.go
```

Luego abre tu navegador en: **http://localhost:2005**

## Compilar ejecutable

```bash
go build -o calculadora main.go
./calculadora
```

## Funcionalidad

### Entradas
| Campo | Descripción | Valor por defecto |
|---|---|---|
| Valor del Producto | Costo unitario del producto | $26,000 |
| Flete + Fulfillment | Costo aproximado de envío y fulfillment | $16,500 |
| Flete con Devoluciones | Costo de flete ajustado por devoluciones | $22,000 |
| Efectividad Logística | Porcentaje de efectividad (0 a 1) | 0.75 |
| CPA Ads | Costo por adquisición en publicidad | $15,000 |
| Factor CPA | Factor de conversión del CPA | 0.65 |
| Margen de Utilidad | Margen de ganancia deseado (0 a 1) | 0.20 |

### Cálculos
- **CPA Costeado** = CPA Ads ÷ Factor CPA
- **Costos Totales** = Valor Producto + Flete Devoluciones + CPA Costeado
- **Precio de Venta** = Costos Totales ÷ (1 - Margen Utilidad)
- **Utilidad** = Precio Venta - Costos Totales
- **Precio Comparación** = Precio Venta × 2
- **Margen de Contribución** = Valor Producto + Flete Devoluciones
- **CPA Máximo** = Margen Contribución × Factor CPA
- **Breakeven ROAS** = Precio Venta ÷ CPA Costeado

### Precios para Landing
- **1 Unidad** = Precio de Venta
- **2 Unidades** = Precio Venta × 2 - Flete Devoluciones - CPA Costeado
- **3 Unidades** = Precio Venta × 3 - Flete Devoluciones - CPA Costeado

### API

**POST /api/calculate**

```json
{
  "valor_producto": 26000,
  "flete_fullfillment": 16500,
  "flete_devoluciones": 22000,
  "efectividad_logistica": 0.75,
  "cpa_ads": 15000,
  "factor_cpa": 0.65,
  "margen_utilidad": 0.20
}
```
