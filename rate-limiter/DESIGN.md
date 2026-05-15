# Diseño del Rate Limiter

## Problema

El objetivo es implementar un prototipo funcional de rate limiter. El servicio
recibe solicitudes HTTP, identifica al cliente usando el encabezado `X-API-Key`
y decide si la solicitud puede continuar o debe rechazarse con `429 Too Many
Requests`.

## Objetivos

- Mantener una solución chica, explícita y fácil de revisar.
- Separar la lógica de negocio de la capa HTTP.
- Cubrir el comportamiento principal con pruebas.
- Aislar el almacenamiento detrás de una interfaz para poder reemplazar la
  implementación en memoria por Redis en una versión distribuida.
- Usar un enrutador HTTP legible, con métodos declarados de forma explícita.

## Fuera de alcance

- Rate limiting distribuido real entre múltiples instancias.
- Autenticación o provisionamiento de API keys.
- Métricas, dashboards o automatización de despliegue.
- Límites dinámicos por endpoint, usuario o plan comercial.

## Algoritmo

La solución usa un **sliding window log** estricto.

Para cada API key se guardan los timestamps de las solicitudes que ocurrieron
dentro de la ventana activa. En cada solicitud:

1. Se cargan los timestamps asociados a la key.
2. Se descartan los timestamps más antiguos que la ventana configurada.
3. Si la cantidad de solicitudes activas es menor al límite, se agrega el
   timestamp actual y se permite la solicitud.
4. Si la cantidad de solicitudes activas ya alcanzó el límite, se rechaza la
   solicitud y se informa `Retry-After` según cuándo expire la solicitud activa
   más antigua.

Elegí sliding window porque `RATE_LIMIT_CAPACITY=5` debe significar "como
máximo 5 solicitudes dentro de la ventana configurada". Un token bucket es útil
cuando se quieren permitir ráfagas y recarga progresiva, pero en pruebas de
estrés puede permitir más solicitudes que la capacidad inicial si la prueba dura
varios segundos. Para este challenge preferí una semántica más estricta y fácil
de validar.

## Arquitectura

```text
cmd/server
  Punto de entrada del proceso.

internal/app
  Construye las dependencias: configuración, almacenamiento, limitador,
  enrutador HTTP y servidor.

internal/config
  Lee configuración desde variables de entorno y define valores por defecto.

internal/httpapi
  Expone /health y /limited.
  Usa go-chi/chi para declarar rutas y métodos de forma explícita.
  Traduce solicitudes y respuestas HTTP hacia y desde el dominio.
  Separa rutas, manejadores, DTOs, encabezados, constantes y utilidades JSON.

internal/ratelimit
  Define contratos y tipos compartidos del dominio:
  Limiter, Decision, Clock y errores.

internal/ratelimit/slidingwindow
  Implementa el algoritmo sliding window.

internal/ratelimit/store
  Define el puerto de almacenamiento para mutar ventanas de forma atómica.

internal/ratelimit/store/memory
  Implementa almacenamiento en memoria con mutex.
```

El flujo principal es:

```text
Solicitud HTTP
  -> enrutador chi
  -> httpapi.Handler
  -> ratelimit.Limiter
  -> slidingwindow.Limiter
  -> store.WindowStore
  -> memory.Store
```

La capa HTTP depende de la interfaz `ratelimit.Limiter`, no de la implementación
concreta. La implementación `slidingwindow` depende de `store.WindowStore`, no
de memoria directamente. Ese corte permite reemplazar `store/memory` por
`store/redis` sin cambiar manejadores ni algoritmo.

## API

### `GET /health`

Respuesta:

```json
{ "status": "ok" }
```

### `GET /limited`

Requiere:

```text
X-API-Key: user-123
```

Respuesta permitida:

```json
{ "allowed": true, "remaining": 4 }
```

Respuesta rechazada:

```json
{ "error": "rate limit exceeded", "retry_after_ms": 60000 }
```

Encabezados relevantes:

- `X-RateLimit-Limit`
- `X-RateLimit-Remaining`
- `Retry-After`, solo cuando la solicitud es rechazada.

## Configuración

Variables de entorno:

- `HTTP_ADDR`, por defecto `:8080`
- `RATE_LIMIT_CAPACITY`, por defecto `5`
- `RATE_LIMIT_WINDOW`, por defecto `1m`

Los valores inválidos fallan al iniciar la aplicación. Por ejemplo, capacidad
menor o igual a cero, o ventanas de tiempo negativas.

## Manejo de errores

- Si falta `X-API-Key`, o viene solo con espacios, la API responde `400 Bad
  Request`.
- Si se usa un método no soportado sobre `/limited`, Chi responde `405 Method
  Not Allowed`.
- Si falla el limitador o el almacenamiento, el manejador registra el error y
  responde `500 Internal Server Error`.
- Si la configuración es inválida, la aplicación falla rápido durante el
  arranque.

## Concurrencia

El almacenamiento en memoria expone `UpdateWindow`, que recibe una función de
mutación y la ejecuta bajo un `sync.Mutex`. Esto hace atómico el flujo de leer,
limpiar timestamps viejos, contar solicitudes activas y guardar el nuevo estado.

Ese mutex global es suficiente para el prototipo. En una versión productiva se
podría mejorar la granularidad usando locks por key o moviendo la atomicidad a
Redis.

## Escalabilidad

La implementación actual es correcta dentro de un único proceso. Si se levantan
varias instancias, cada una tendría su propio estado en memoria y el límite
global sería incorrecto.

Para escalar horizontalmente reemplazaría `internal/ratelimit/store/memory` por
un adaptador Redis:

- Una sorted set por API key.
- Timestamp como score.
- Script Lua para ejecutar atómicamente:
  - borrar timestamps expirados,
  - contar solicitudes activas,
  - agregar la solicitud actual si corresponde,
  - calcular `Retry-After`,
  - renovar TTL.
- TTL por key para evitar crecimiento indefinido.
- Tiempos de espera y pool de conexiones configurados explícitamente.

Con ese cambio se mantiene estable el contrato `WindowStore`, por lo que no
deberían cambiar `httpapi` ni `slidingwindow`.

## Pruebas

Las pruebas cubren:

- Solicitudes permitidas hasta agotar la capacidad de la ventana.
- Rechazo de solicitudes extra antes de que expire la ventana.
- Nuevas solicitudes permitidas después de expirar la ventana.
- Estado independiente por API key.
- Rechazo de keys vacías.
- Comportamiento concurrente sin permitir más solicitudes que el límite.
- Respuestas HTTP principales: `400`, `200`, `429`, `405` y `/health`.

## Compromisos técnicos

- **Sliding window log vs token bucket:** sliding window es más estricto y más
  fácil de validar para el challenge. Token bucket sería mejor si quisiéramos
  permitir ráfagas controladas.
- **En memoria vs Redis:** el almacenamiento en memoria simplifica el prototipo
  y facilita las pruebas. Redis sería necesario para múltiples instancias.
- **Más paquetes vs archivo único:** la versión modular tiene más archivos, pero
  deja claros los límites entre dominio, algoritmo, almacenamiento, HTTP y
  ensamblado.
- **Chi vs ServeMux:** Chi permite declarar `router.Get(...)`, que expresa el
  método de forma directa y deja el manejador enfocado en la lógica de la
  solicitud.

## Uso de IA

Usé IA para acelerar el armado inicial, proponer estructura y refactorizar el
código. Revisé y ajusté manualmente las decisiones importantes: cambio de token
bucket a sliding window, separación por paquetes, contrato de almacenamiento,
uso de Chi y documentación. La implementación se mantuvo chica para poder
explicar cada parte en entrevista.
