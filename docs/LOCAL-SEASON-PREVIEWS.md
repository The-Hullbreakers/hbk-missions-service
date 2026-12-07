# Escenarios locales de temporada

Este cargador genera **datos de vista previa**, no capturas de imagen. Por defecto usa DynamoDB Local en HTTP loopback y tres tablas propias; con `--table` y `--confirm-remote` también puede escribir en una tabla remota existente como `hbk-missions-stg`. No escribe nunca en `hbk-users*` (solo lee los `HandlerName` activos).

Los nombres de tabla destino están limitados por lista blanca: en AWS ambiental solo `hbk-missions-stg` y `hbk-missions-preview-*`; en loopback esos mismos nombres más `hbk-missions-local`. Cualquier otro nombre se rechaza antes de llamar a AWS. En loopback `--apply` solo crea tablas `hbk-missions-preview-*`; el resto debe existir ya, igual que en remoto.

Requisitos: DynamoDB Local en `http://localhost:8000`, tabla `hbk-users` para `mid-season`, Python 3.9+ y AWS CLI v2. En loopback usa el par local fijo `test`/`test` (el mismo del servicio y las pruebas) para compartir la partición de credenciales en instancias sin `-sharedDb`; los destinos remotos usan las credenciales ambientales de AWS CLI y nunca las sobrescriben. El catálogo HBK compartido más First Blood aporta 204 ofertas.

```sh
# Inspeccionar sin escribir (predeterminado).
python3 -B scripts/seed_season_scenarios.py --scenario mid-season
# Cargar los tres escenarios en tablas separadas y persistentes.
python3 -B scripts/seed_season_scenarios.py --scenario off-season --apply
python3 -B scripts/seed_season_scenarios.py --scenario fresh-start --apply
python3 -B scripts/seed_season_scenarios.py --scenario mid-season --apply
```

| Escenario | Tabla | Resultado esperado |
| --- | --- | --- |
| `off-season` | `hbk-missions-preview-off-season` | 408 filas de definición (current más versión), ninguna temporada activa, oferta, contrato ni merito. |
| `fresh-start` | `hbk-missions-preview-fresh-start` | Una temporada `ACTIVE` no oficial, 204 ofertas, cero meritos. |
| `mid-season` | `hbk-missions-preview-mid-season` | Una temporada `ACTIVE` no oficial, 204 ofertas, un contrato por competidor y meritos en las categorías representadas por el roster. |

## Competidores del mid-season

El roster sale de `--users-table` (predeterminado `hbk-users`; solo se aceptan nombres `hbk-users*`): sin `--users` toma los `HandlerName` de todos los miembros `active`, hasta 12, y los usa como recipientes del escenario. En tablas que mezclan usuarios reales con cuentas generadas por pruebas, fija el roster explicito por username:

```sh
python3 -B scripts/seed_season_scenarios.py --scenario mid-season \
  --users xChiro --apply
```

Cada username listado debe existir como `HandlerName` de un miembro `active` en la tabla de usuarios o la carga se rechaza antes de escribir. Se exige al menos un competidor.

Cuando el shared stack local usa `AUTH_MODE=staging`, la tabla local `hbk-users` no representa el roster real de autenticación. En ese caso lee el roster real de AWS sin escribir fuera de DynamoDB Local. Usa una tabla `hbk-missions-preview-*` dedicada: `hbk-missions-local` ya contiene la temporada `ACTIVE` `local-training` del bootstrap local y una segunda temporada activa haría que la API de temporada vigente responda 422:

```sh
python3 -B scripts/seed_season_scenarios.py --scenario mid-season \
  --endpoint-url http://localhost:8000 --table hbk-missions-preview-mid-season \
  --users-table hbk-users-staging --users-remote --users-region us-east-2 --apply
```

`--users-remote` solo cambia la lectura de usuarios; el destino de contratos, ofertas, temporada y méritos sigue siendo `--endpoint-url`/`--table`. Sin `--users-remote`, el roster se lee del mismo endpoint y credenciales ambientales que el destino. Para servir la vista previa, apunta el servicio local a la tabla preview con `DYNAMODB_TABLE=hbk-missions-preview-mid-season` como se indica abajo; `--apply` se rechaza antes de escribir si el destino ya tiene otra temporada `ACTIVE`.

## Destino remoto (staging)

Sin `--endpoint-url`, `--table` apunta al AWS ambiental y `--apply` exige `--confirm-remote`; la tabla remota nunca se crea, debe existir y pasar la validacion de esquema. La inspeccion sigue siendo de solo lectura:

```sh
# Inspeccionar.
python3 -B scripts/seed_season_scenarios.py --scenario mid-season \
  --table hbk-missions-stg --users-table hbk-users-staging --region us-east-2
# Aplicar con los miembros activos reales de staging.
python3 -B scripts/seed_season_scenarios.py --scenario mid-season \
  --table hbk-missions-stg --users-table hbk-users-staging --region us-east-2 \
  --apply --confirm-remote
```

## Convergencia y preservacion

El cargador es dueño solo de las filas preview: contratos y meritos cuyo `SK` empieza por `preview-contract-`. Nunca desactiva ni borra una temporada existente: si el escenario activa una temporada y el destino ya tiene otra temporada `ACTIVE` distinta, `--apply` se rechaza antes de cualquier escritura. Al aplicar converge borrando las filas preview que ya no corresponden (competidores retirados o contenido divergente) e insertando las que faltan; los borrados divergentes de una misma clave confirman primero y el resto comparte transacciones `transact-write-items` de hasta 100 acciones, aunque cargas mayores siguen abarcando varias transacciones y una rerun converge cualquier estado parcial. Las filas ajenas — contratos `seed-*` aceptados por usuarios reales, read models `PLAYER_*`, `RANKED_ACK`, ofertas de otras temporadas, incluso identidades `preview-*` que no sean `preview-contract-` — nunca se modifican ni bloquean la carga; una fila esperada con contenido divergente (temporada, oferta, definicion) sigue abortando sin escribir.

Para apuntar el servicio Go local a una vista previa (ejemplo mid-season):

```sh
DYNAMODB_ENDPOINT=http://localhost:8000 \
DYNAMODB_TABLE=hbk-missions-preview-mid-season \
AWS_REGION=us-east-1 PORT=8081 go run ./cmd/hbk-missions-service
```

El servicio exige autenticacion OIDC configurada para navegar desde el navegador; no omitas el login ni introduzcas tokens o claves en scripts. En Lambda local, los nombres son `DYNAMODB_ENDPOINT_URL` y `DYNAMODB_TABLE_NAME`. Cambia `DYNAMODB_TABLE` a `hbk-missions-preview-off-season` o `hbk-missions-preview-fresh-start` y reinicia el servicio para observar las otras fases. Para volver a tus datos previos, restablece el valor original de `DYNAMODB_TABLE` (habitualmente `hbk-missions-local`). No borres tablas para cambiar de escenario.

La carga repetida es idempotente cuando el catalogo y el roster no han cambiado. La vista previa muestra recuentos, no nombres, correos ni identificadores de usuario. Solo `--apply` escribe. Estas tablas son para desarrollo y no representan resultados oficiales ni prueban autenticacion OIDC real.

El escenario `mid-season` fija `StartsAt` cerca del punto medio de una ventana
activa de 21 dias, seguida de un descanso simulado de 7. La API devuelve
`preview_ends_at` sin una serie recurrente: el contador termina, pero el
scheduler no reemplaza la temporada de prueba. Las recargas conservan la
fecha y el ID de la temporada, incluso al convertir el calendario sintetico
anterior. `--apply` completa las bajas e inserciones antes de guardar el
calendario. La inspeccion sigue siendo de solo lectura
y reporta `calendar_pending`. Las demas fases no cambian.
