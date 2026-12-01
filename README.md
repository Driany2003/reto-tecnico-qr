# Reto técnico: QR y estadísticas

Dos APIs que trabajan juntas: **Go (Fiber + Gonum)** factoriza una matriz en Q y R, y **Node.js (Express)** calcula las estadísticas de ambas matrices.

```text
Postman → Go: factorización QR → Node: estadísticas → Go → Postman
```

## Despliegue

| Servicio | URL base | Endpoint |
| --- | --- | --- |
| Go | https://reto-qr-go-driany.onrender.com | `POST /api/qr` |
| Node | https://reto-qr-node-driany.onrender.com | `POST /api/statistics` |

Las APIs no requieren credenciales. Antes de probar, abrir [`/health` de Node](https://reto-qr-node-driany.onrender.com/health) y luego [`/health` de Go](https://reto-qr-go-driany.onrender.com/health), esperando `{"status":"ok"}`. El plan gratuito puede suspender los servicios inactivos y demorar su arranque.

## Probar en Postman

Seleccionar **POST**, pegar la URL y elegir **Body → raw → JSON**. Usar `Content-Type: application/json` y **No Auth**.

### Flujo completo: Go y Node

URL: `https://reto-qr-go-driany.onrender.com/api/qr`

```json
{"matrix": [[3, 0], [0, 4]]}
```

Respuesta esperada: **200 OK**.

```json
{
  "q": [[1, 0], [0, 1]],
  "r": [[3, 0], [0, 4]],
  "statistics": {
    "max": 4,
    "min": 0,
    "average": 1.125,
    "sum": 9,
    "hasDiagonalMatrix": true,
    "diagonalMatrices": {"q": true, "r": true}
  }
}
```

Q y R cumplen `Q × R ≈ A`. En este ejemplo Q es la identidad y R conserva la entrada. Las estadísticas incluyen todos los elementos de **Q y R**, incluidos los ceros: suman 9 y el promedio es `9 / 8 = 1.125`.

También se puede probar `{"matrix": [[1, 1], [1, 0]]}`: aparecen valores como `0.7071` porque la longitud de la primera columna es `√2` y `1 / √2 ≈ 0.7071`. Los signos de Q y R pueden variar entre implementaciones sin cambiar su producto.

### Solo Node

URL: `https://reto-qr-node-driany.onrender.com/api/statistics`

```json
{"q": [[1, 0], [0, 1]], "r": [[2, 3], [0, 4]]}
```

Resultado: máximo **4**, mínimo **0**, suma **11**, promedio **1.375**. Q es diagonal y R no; `hasDiagonalMatrix` es `true` porque al menos una es diagonal. Node calcula estadísticas, no factoriza la entrada.

## Ejecutar localmente

Con Docker y Docker Compose, desde la raíz:

```sh
docker compose up --build --wait
# Para detener los servicios:
docker compose down
```

Go queda en `http://localhost:8080` y Node en `http://localhost:3000`. Para probar localmente, sustituir las URLs base en las peticiones anteriores.

Sin Docker, se requieren **Go 1.27+** y **Node.js 22+**. Ejecutar en terminales separadas:

```sh
# Terminal 1
cd node-api
npm ci
npm start
```

```sh
# Terminal 2
cd go-api
go run .
```

| Variable | Servicio | Valor predeterminado |
| --- | --- | --- |
| `PORT` | Go / Node | `8080` / `3000` |
| `STATS_API_URL` | Go | `http://localhost:3000` |

Las variables se leen del entorno; no se cargan archivos `.env` automáticamente.

## Validaciones y decisiones

- Se implementa factorización QR, no rotación de la matriz a 90 grados. Para A de tamaño m×n, Q es m×m y R es m×n.
- Se usa Gonum para el cálculo numérico. En matrices anchas se obtiene Q de las primeras m columnas y luego `R = QᵀA`.
- Se aceptan matrices rectangulares de hasta 100×100, con valores finitos y magnitud máxima de entrada de `1e100` en Go. Node admite hasta `1e102` para los resultados.
- Una matriz diagonal debe ser cuadrada y tener valores fuera de la diagonal de magnitud ≤ `1e-10`.
- Límite de cuerpo: 1 MiB. Go espera como máximo 5 segundos a Node.
- Errores en JSON: `400` entrada inválida, `413` cuerpo demasiado grande, `415` formato no admitido, `502` fallo de Node y `504` timeout.

Ejemplo inválido: enviar `{"matrix": [[1, 2], [3]]}` a Go devuelve **400**, porque las filas tienen distinta longitud. Si aparece **504** en Render, comprobar que Node haya terminado de arrancar.

## Pruebas

Desde la raíz del proyecto:

```sh
(cd go-api && go test -race ./... && go vet ./...)
(cd node-api && npm ci && npm test)
# Con ambas APIs encendidas:
node scripts/integration.mjs
```

Las pruebas verifican reconstrucción `Q × R ≈ A`, ortogonalidad, matrices rectangulares y singulares, estadísticas y errores HTTP. La integración comprueba nueve matrices y entradas inválidas. GitHub Actions ejecuta las pruebas y la integración con Docker Compose.

## Estructura

```text
go-api/       API HTTP, cliente de Node y cálculo QR en paquetes separados
node-api/     Rutas HTTP y cálculo de estadísticas separados
scripts/      Prueba de integración entre ambas APIs
compose.yaml  Ejecución conjunta con Docker
```

Detalles de configuración y pruebas en nube: [guía de despliegue](docs/despliegue.md).
