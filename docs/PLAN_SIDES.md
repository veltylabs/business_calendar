---
PLAN: "refactor(sides): eliminar etiquetas wasm/!wasm de business_calendar"
EXECUTOR: local
REVIEWER: none
---

> Leer `AGENTS.md` en la raíz del repo antes de cualquier cambio.
> **Terminar por cuenta propia:** cuando pase la verificación final, marcar el paso en `webtyp/docs/EXECUTION_ORDER_MASTER_PLAN.md`. Nunca `git stash`, `git reset`, `git restore`, `git checkout -- <archivo>` ni publicar (`gopush`/`git commit`/`git push`).

# Eliminar etiquetas `wasm`/`!wasm` en `business_calendar`

Master: `webtyp/docs/EXECUTION_ORDER_MASTER_PLAN.md` (Paso 7).
Regla: skill `project-layout` («Sides: by folder and imports, never by tags»).

## Archivos con etiqueta `wasm`/`!wasm` (`grep '^//go:build.*wasm'`)

| Archivo | Etiqueta actual | Destino | Motivo |
|---|---|---|---|
| `seed/demo.go` | `//go:build wasm` | Borrar etiqueta | Imports isomórficos; compila en ambos lados. |
| `sync_schedule_wasm.go` | `//go:build wasm` | Borrar archivo | Stub vacío de `startAutoSync()`; `sync_timer.go` es isomórfico y retorna si `m.holidays == nil`. |
| `sync_timer.go` | `//go:build !wasm` | Borrar etiqueta | Solo importa `webtyp.com/time` (isomórfico) y sale temprano cuando `m.holidays == nil`. |
| `ui/svg.go` | `//go:build !wasm` | Mover a `ui/buildassets/svg.go` y borrar `ui/svg.go` | Código de build (`webtyp.com/svg/sprite`) que solo corre mientras `sitec` construye. |
| `ui/css.go` | `//go:build !wasm` | Mover a `ui/buildassets/css.go` y borrar `ui/css.go` | Código de build (`webtyp.com/css`, `webtyp.com/widgetstyle`) que solo corre mientras `sitec` construye. |
| `tests/sync_test.go` | `//go:build !wasm` | Borrar etiqueta | Imports isomórficos (`orm`, `storage/mem`, `webtyp.com/time`); compila en ambos lados. |
| `stories/given.go` | `//go:build !wasm` | Borrar etiqueta | Módulo independiente `stories/`; nunca se compila para browser. |
| `stories/h_calendar_01_schedule_and_holiday.go` | `//go:build !wasm` | Borrar etiqueta | Módulo independiente `stories/`. |
| `stories/h_calendar_02_live_hours_update.go` | `//go:build !wasm` | Borrar etiqueta | Módulo independiente `stories/`. |
| `tests/demo_test.go` | `//go:build wasm` | Mantener `//go:build wasm` | Llama a `demotest.EveryCase` (`webtyp.com/layout/app/demotest` importa `syscall/js`); `gotest` lo ejecuta en la pasada `wasm`. |

## Etapas

### Etapa 1 — Quitar etiquetas en raíz, `seed/`, `tests/` y `stories/`
1. Borrar `sync_schedule_wasm.go`.
2. Quitar `//go:build !wasm` (y la línea en blanco siguiente) de:
   - `sync_timer.go`
   - `tests/sync_test.go`
   - `stories/given.go`
   - `stories/h_calendar_01_schedule_and_holiday.go`
   - `stories/h_calendar_02_live_hours_update.go`
3. Quitar `//go:build wasm` (y la línea en blanco siguiente) de `seed/demo.go`.

### Etapa 2 — Mover `ui/svg.go` y `ui/css.go` a `ui/buildassets/`
1. En `ui/browser.go`: renombrar `iconHours` a `IconHours` (en su declaración y en `Icon: IconHours`).
2. Crear `ui/buildassets/svg.go` (`package buildassets`) importando `"github.com/veltylabs/business_calendar/ui"`, `"webtyp.com/svg"`, `"webtyp.com/svg/sprite"`, con la función de paquete `func IconSvg() *sprite.Sprite` usando `ui.ID` y `ui.IconHours`.
3. Crear `ui/buildassets/css.go` (`package buildassets`) importando `"github.com/veltylabs/business_calendar/ui"`, `"webtyp.com/css"`, `"webtyp.com/widgetstyle"`, con `hoursCSS()`, `calendarCSS()` usando `widgetstyle.For(&ui.HoursView{})` / `widgetstyle.For(&ui.CalendarView{})` y `ui.Part*`, y `func RenderCSS() *css.Stylesheet { return css.NewStylesheet(hoursCSS(), calendarCSS()) }`.
4. Borrar `ui/svg.go` y `ui/css.go`.

## Verificación

```bash
gotest
```

Debe terminar en verde sin `sides ❌` (`vet ✅, style ✅, race ✅, tests ✅, wasm ✅, tests index ✅`).
