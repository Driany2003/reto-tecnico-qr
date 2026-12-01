# Despliegue en Render

Las dos APIs están desplegadas desde la rama `main` de [Driany2003/reto-tecnico-qr](https://github.com/Driany2003/reto-tecnico-qr), en Oregon, con el plan **Free ($0/mes por instancia)**. La integración en nube pasó el 1 de diciembre de 2026.

## 1. Crear el servicio Node

En Render, elegir **New → Web Service**, conectar el repositorio y configurar:

- Nombre: `reto-qr-node-driany`.
- Runtime: Docker; rama: `main`; directorio raíz: `node-api`.
- Dockerfile: `./Dockerfile`; health check: `/health`.
- Plan: **Free** (verificarlo antes de desplegar).
- Variable: `PORT=3000`.

Pulsar **Deploy Web Service** y esperar el estado **Live**.
URL: https://reto-qr-node-driany.onrender.com

## 2. Crear el servicio Go

Crear otro Web Service desde el mismo repositorio:

- Nombre: `reto-qr-go-driany`.
- Runtime: Docker; rama: `main`; directorio raíz: `go-api`.
- Dockerfile: `./Dockerfile`; health check: `/health`.
- Plan: **Free**.
- Variable: `STATS_API_URL=https://reto-qr-node-driany.onrender.com`.

Go lee `PORT` del entorno de Render. No agregar `/api/statistics` a `STATS_API_URL`: el cliente añade esa ruta. No usar `localhost` para comunicar servicios separados.

Pulsar **Deploy Web Service** y esperar **Live**.
URL: https://reto-qr-go-driany.onrender.com

## 3. Probar desde Cursor

Primero despertar Node y después Go. Ejecutar cada comando y esperar `{"status":"ok"}`; si Render muestra una página de arranque, esperar y repetir:

```bash
curl --max-time 180 https://reto-qr-node-driany.onrender.com/health
curl --max-time 180 https://reto-qr-go-driany.onrender.com/health
```

Probar el flujo completo:

```bash
curl --max-time 30 https://reto-qr-go-driany.onrender.com/api/qr \
  -H 'Content-Type: application/json' \
  -d '{"matrix":[[3,0],[0,4]]}'
```

La respuesta debe incluir Q identidad, R igual a la entrada y estadísticas con máximo 4, mínimo 0, suma 9 y promedio 1,125.

Desde la raíz del proyecto, ejecutar la verificación completa:

```bash
GO_API_URL=https://reto-qr-go-driany.onrender.com \
STATS_API_URL=https://reto-qr-node-driany.onrender.com \
node scripts/integration.mjs
```

Resultado verificado: `Integration passed: 9 matrices, both real APIs, and invalid inputs.`

## 4. Actualizaciones y límites gratuitos

Los servicios tienen despliegue automático desde `main`. Después de subir cambios en el directorio de una API, revisar **Events** y **Logs** en Render hasta ver **Live**.

Render suspende servicios Free tras 15 minutos sin tráfico; volver a iniciarlos tarda aproximadamente un minuto. Go espera hasta cinco segundos a Node: si Node está dormido, despertar primero su `/health` evita que el primer cálculo falle por timeout.

Las 750 horas gratuitas mensuales se comparten entre todos los servicios del workspace; dos APIs activas consumen dos horas por cada hora transcurrida. También hay cuotas de transferencia y compilación. Revisar **Billing → Monthly Included Usage**; mantener el plan Free no equivale a uso ilimitado. Sin método de pago, alcanzar ciertos límites suspende servicios o nuevas compilaciones. Con un método de pago, algunos excesos pueden facturarse.

Fuentes: [plan Free y límites](https://render.com/docs/free), [Docker](https://render.com/docs/docker), [Web Services y puertos](https://render.com/docs/web-services).
