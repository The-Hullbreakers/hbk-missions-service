# Catálogo grupal PU/LIVE

Seis misiones TEAM del universo persistente LIVE de Star Citizen, en español e
inglés (`seeds/translations/team-missions-v1.en.json`). Renderizado offline,
sin AWS ni emulador:

```sh
python3 -B scripts/seed_missions.py --catalog seeds/team-missions.json \
  --environment staging --season-id local-training --render
```

`staging` aquí es solo el selector del catálogo offline; no es el pipeline ni
una publicación. El catálogo no está habilitado para `production`.

## Méritos del equipo TSG (`team-live-tsg-nyx`)

| Miembros verificados | Méritos del equipo |
|---|---|
| 4 | 1.100 |
| 5 | 1.200 |
| 6 | 1.300 |
| 7+ | 1.400 |

Base `contrato-completado` (1.100 × 1 unidad) más una unidad única de
`participantes-adicionales` (100, tope 3) por cada jugador verificado distinto
a partir del quinto. Solo se acredita al equipo, no por miembro. El revisor
rechaza toda la entrega si el contrato no se completó o participan menos de
cuatro, y rechaza unidades de bonus duplicadas o inelegibles aunque la base sea
válida. La elegibilidad del bonus y el mínimo de roster son reglas de
moderación manual: el seed no aplica ninguna condición nueva en el backend.

Las otras cinco misiones pagan objetivo verificado más recompensa de cierre:
HRT 270+30, VHRT/ERT 450+50, minería 3×90+30, salvamento 2×135+30 y transporte
2×135+30 (máximos 300/500/300/300/300).

Fuentes: [notas de RSI Alpha 4.8](https://robertsspaceindustries.com/en/comm-link/Patch-Notes/21168-Star-Citizen-Alpha-48)
y Group Warrant de Northrock: [HRT](https://starcitizen.tools/Bounty_Assignment:_Group_Warrant_(HRT)),
[VHRT](https://starcitizen.tools/Bounty_Assignment:_Group_Warrant_(VHRT))
y [ERT](https://starcitizen.tools/Bounty_Assignment:_Group_Warrant_(ERT)).
