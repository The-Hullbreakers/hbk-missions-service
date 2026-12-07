# Catálogo de misiones HBK

`seeds/` contiene el catálogo operativo actual: 18 archivos `hbk-*-missions.json`
con 203 misiones explícitas más `intro-missions.json`, que conserva únicamente la
misión introductoria `intro-first-contact` ("Primera sangre" / "First Blood").
Las traducciones inglesas versionadas están en `seeds/translations/`. Todos los
catálogos `hbk-*` están habilitados para `staging`; el arranque local usa ese
mismo selector. El seed predeterminado de producción contiene solo First Blood.

Los catálogos de carreras, PvP, competitivo y equipo anteriores fueron retirados.
No vuelven a entrar por la ruta predeterminada y no deben copiarse aquí salvo una
nueva decisión de catálogo.

Para generar nuevas misiones SOLO/TEAM con ayuda de IA, sigue la guía
[AI Mission Catalog Authoring](../docs/AI-MISSION-CATALOG-AUTHORING.md).
La misión introductoria First Blood se mantiene manualmente y está fuera del
alcance de generación automática.

## Carga completa en la aplicación local

```sh
python3 -B scripts/seed_local_missions.py          # validar sin escribir
python3 -B scripts/seed_local_missions.py --apply  # cargar y verificar
```

Usa `http://localhost:8000`, tabla `hbk-missions-local`, región `us-east-1`,
conforme a la configuración del entorno local compartido. Solo admite endpoints
loopback. Si la tabla no tiene temporadas, crea `local-training` como ACTIVE y
no oficial; reutiliza cualquier temporada activa existente. Si hay temporadas
inactivas pero ninguna activa, exige activar una explícitamente.

Carga el español y el inglés de las 204 misiones habilitadas (203 HBK más First
Blood). Cada archivo fuente se aplica en su propia transacción: ninguno supera
33 misiones ni el límite de 100 operaciones de DynamoDB. Si una carga falla a
mitad de la colección, los catálogos anteriores pueden estar aplicados; repetir
el comando es seguro porque la sincronización es idempotente.

## Uso del seed operativo

Requisitos: Python 3.9+ y AWS CLI v2; sin paquetes Python adicionales. `--render`
funciona sin credenciales ni AWS CLI. Las operaciones remotas usan las credenciales
de AWS CLI del ambiente seleccionado. `--apply` exige `--confirm-remote` cuando el
destino no es un DynamoDB Local loopback (`localhost`, `127.0.0.1`, `::1`); una URL
inválida también se trata como remota. `--dry-run` y `--render` no escriben.

```sh
# JSON AWS atributo-valor: current + versión + oferta por misión.
# staging renderiza 612 items (204 misiones x 3 filas).
python3 -B scripts/seed_missions.py --environment staging --render \
  --season-id TEMPORADA-DE-EJEMPLO > /tmp/missions-seed.json

# production renderiza solo las 3 filas de First Blood.
python3 -B scripts/seed_missions.py --environment production --render \
  --season-id TEMPORADA-DE-EJEMPLO

# Consultar y validar staging sin escribir.
python3 -B scripts/seed_missions.py --environment staging \
  --table hbk-missions-stg --region us-east-2 --dry-run

# Aplicar manualmente a la temporada activa descubierta en la tabla remota.
python3 -B scripts/seed_missions.py --environment staging \
  --table hbk-missions-stg --region us-east-2 --apply --confirm-remote

# DynamoDB Local/manual con tabla existente.
AWS_ACCESS_KEY_ID=dummy AWS_SECRET_ACCESS_KEY=dummy \
python3 -B scripts/seed_missions.py --environment staging --table hbk-missions-local \
  --endpoint-url http://localhost:8000 --region us-east-1 --apply
```

Sin `--catalog`, el comando sincroniza la colección predeterminada completa.
`--catalog <archivo>` conserva el comportamiento explícito de un solo catálogo y
es útil para depuración, pero no es la ruta de carga completa. No insertar el JSON
renderizado con `put-item`: `--apply` actualiza ofertas y versiones de forma
transaccional y es la única vía soportada.

## Versionado y temporadas

- La definición current tiene `SK=code`; la inmutable, `SK=code#version`.
- Toda modificación del contenido publicado exige incrementar `version`; no se
  permiten downgrades ni modificar una versión publicada.
- Las ofertas tienen identidad estable por código y temporada. Las aceptaciones
  futuras toman el contenido actualizado; contratos aceptados conservan sus
  términos congelados y no son escritos por este script.
- Más de una temporada activa es un error. La transacción comprueba que la
  temporada elegida sigue activa.
- Sin temporada activa se actualizan solamente las definiciones, con advertencia
  y resultado `definitions_only_no_active_season`. `--require-active-season`
  convierte esa situación en error antes de cualquier escritura.
- Quitar una misión del catálogo no elimina filas ya publicadas. La retirada es
  una operación separada y revisada.

## Limpieza manual de misiones retiradas

`scripts/prune_mission_catalog.py` es un comando operativo separado. No está
conectado a CI/CD ni al despliegue. Carga la colección elegible, consulta solo las
particiones `DEFINITION` y `OFFER`, y clasifica como retiradas únicamente las filas
cuyo `DefinitionCode` está en la lista exacta de 48 misiones legadas retiradas por
este cambio. Las filas sin código usable y cualquier código actual, futuro o ajeno
al catálogo sembrado se reportan como `skipped_unknown`; nunca se borran. El
comando nunca consulta ni escribe `CONTRACT`, `SEASON`, méritos, ledger, identidad
ni datos de usuarios.

```sh
# 1. Revisión obligatoria: no escribe.
python3 -B scripts/prune_mission_catalog.py --environment staging \
  --table hbk-missions-stg --region us-east-2

# 2. Solo después de revisar stale_keys y confirmar el objetivo.
python3 -B scripts/prune_mission_catalog.py --environment staging \
  --table hbk-missions-stg --region us-east-2 --apply --confirm-remote
```

El borrado usa lotes transaccionales de máximo 100 `Delete` condicionados por el
mismo `DefinitionCode` observado. Si un lote falla, se detiene y el error debe
revisarse; repetir el dry-run muestra lo que queda pendiente. El resultado
`deleted` es verificación posterior, no una estimación.

## Pipeline y permisos

El workflow existente sigue invocando `scripts/seed_missions.py --environment
staging|production`; por eso el comportamiento predeterminado ahora selecciona la
colección correcta por ambiente sin modificar IAM, secrets ni automatización de
borrado. En staging sincroniza la colección HBK más First Blood; en producción
solo First Blood. El paso explícito de First Blood existente es idempotente.
Pull requests solo validan y prueban. Un fallo del seed marca el despliegue como
fallido, aunque SAM ya haya desplegado.

El rol de despliegue conserva los permisos actuales de seed. El comando de prune
manual necesita credenciales operativas con permisos de lectura/borrado
suficientes; no se añadió ese permiso al rol de despliegue ni se autoriza su uso
automático.

## Catálogo introductorio

`intro-missions.json` contiene una sola misión SOLO PVP_FPS,
`intro-first-contact`: una baja verificada contra otro jugador en el universo
persistente PU/LIVE, con un único objetivo de `UnitLimit: 1` y recompensas bajas.
Está habilitada para `staging` y `production`. La consume el tutorial interactivo
de la web, que localiza la oferta por `DefinitionCode`. Debe conservarse al
reemplazar o limpiar el resto del catálogo.

## Verificación

```sh
make seed-tests
python3 -m unittest discover -s tests/unit/seeds -v
AWS_ACCESS_KEY_ID=dummy AWS_SECRET_ACCESS_KEY=dummy \
  DYNAMODB_SEED_TEST_ENDPOINT=http://localhost:18000 make seed-integration-tests
```

La integración crea tablas temporales aisladas `hbk-seed-test-<uuid>` o
`hbk-prune-test-<uuid>` y solo admite el endpoint loopback dedicado de pruebas en
el puerto 18000. Comprueba redeploy, versiones inmutables, cambios de temporada,
cancelación atómica, preservación de contratos y borrado limitado de filas
retiradas.

El antiguo publicador local de traducciones (`cmd/local-translation-backfill`)
era una herramienta histórica acotada a los archivos legados retirados. No forma
parte de la publicación del nuevo catálogo: las nuevas filas se crean bilingües
desde el seed y no requieren backfill.
