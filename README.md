# HBK Missions Service

Servicio multi-tenant que ofrece un tablón de misiones inspirado en los contratos de Star Citizen. Los miembros pueden tomar contratos individuales o de equipo, completar objetivos y obtener Méritos de Temporada dentro de una categoría competitiva.

## Responsabilidad

Missions posee:

- el pool y publicación de ofertas de misión;
- la rotación manual, programada o periódica de plantillas predefinidas;
- la aceptación y límite de contratos activos por jugador;
- contratos, equipos, fases, objetivos y validación de resultados;
- Méritos de Temporada separados por categoría;
- leaderboards individuales y de equipos;
- cierre de temporada y determinación de ganadores.

Missions no posee identidad, parties, perfiles ni logros permanentes. Al finalizar una temporada comunica los puestos premiados a Achievements, que materializa y muestra los logros en el perfil del usuario.

## Principios de producto

- Los Méritos de Temporada no son XP permanente ni niveles.
- Cada categoría mantiene una clasificación independiente.
- Una temporada nueva comienza en cero sin borrar temporadas anteriores.
- Cada objetivo confirmado acredita méritos una sola vez.
- Una misión de equipo compite en la tabla de equipos; no multiplica puntos entre sus miembros.
- El límite de contratos activos es configurable y se evalúa por jugador.
- Una plantilla que el jugador ya tiene activa se oculta y no puede volver a aceptarse hasta terminar, sujeto a cooldown.
- Las reglas publicadas quedan congeladas para los contratos ya aceptados.

## Estado del despliegue

Missions está implementado en Go y desplegado en **staging** como AWS Lambda detrás del API Gateway compartido. La API es accesible desde Internet por HTTPS, pero las rutas de negocio requieren un token de acceso válido. Las operaciones administrativas y de moderación también verifican el rol correspondiente.

Verificación del 29 de noviembre de 2026:

| Entorno | URL base | Resultado sin credenciales |
| --- | --- | --- |
| Staging | `https://stg-api.thehullbreakers.com` | `GET /api/v1/missions/offers`, `GET /api/v1/missions/definitions` y `GET /api/v1/seasons` devolvieron `401 Unauthorized`. |
| Producción | `https://api.thehullbreakers.com` | El gateway respondió por HTTPS, pero las mismas rutas devolvieron `404 Not Found`. El despliegue de Missions en producción no está confirmado. |

En staging, `GET /api/v1/missions/healthz` devolvió `404 Not Found`; no debe usarse como comprobación de disponibilidad.

## Documentación

- [Catálogo de carreras, seeds y sincronización en cada deploy](seeds/README.md)
- [Índice de documentación](docs/INDEX.md)
- [Especificación de producto](docs/PRODUCT-SPECIFICATION.md)
- [Reglas de dominio](docs/DOMAIN-RULES.md)
- [Arquitectura y límites](docs/ARCHITECTURE.md)
- [Autenticación y autorización](docs/AUTHENTICATION.md)
- [Escenarios locales de temporada](docs/LOCAL-SEASON-PREVIEWS.md)
- [Constitución SDD](specs/constitution.md)
- [Índice SDD](specs/index.md)
