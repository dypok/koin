# Roadmap de Ejecución — Koin v1.0.0 (Épicas 1–10)

Hoja de ruta unificada de **Koin** donde todas las épicas (1–10) forman parte del lanzamiento **`v1.0.0`** sobre el stack real en producción:
- **Backend:** Go 1.26 + Chi Router + `pgxpool` + `shopspring/decimal` + Argon2id + JWT
- **Frontend:** React 19 + TypeScript 5.7 + Vite 6 + Tailwind CSS 3.4 + Zustand 5 + Recharts
- **Base de Datos:** PostgreSQL 16 Multi-Schema (`koin_auth`, `koin_finance`, `koin_analytics`, `koin_system`)
- **Móvil:** Capacitor 7 (Android)
- **Infraestructura:** Turborepo + pnpm + Docker / Heroku Container (`Dockerfile` + `heroku.yml`) + GitHub Actions CI/CD

---

## Mapa de Ejecución (Todo dentro de v1.0.0)

```mermaid
flowchart LR
    A["Epics 1-7 + FX-01 + Epic 8 (Listo)"] --> B["Epic 9: Metas y Split"]
    B --> C["Epic 10: Móvil Avanzado y Offline"]
    C --> D["Cierre v1.0.0: DEPLOY-01 y DEPLOY-02"]
```

---

## 1. Completado en `v1.0.0` (43 / 70 SP)

### Épicas Base (Épicas 1–7 — 27 / 29 HUs, 92 / 98 SP)
- [x] **Epic 1 — Monorepo y DevOps** (`SETUP-01`, `SETUP-02`, `SETUP-03`) — 9 SP
- [x] **Epic 2 — Autenticación** (`AUTH-01`, `AUTH-02`, `AUTH-03`) — 8 SP
- [x] **Epic 3 — Perfiles Independientes y Temas** (`PROF-01`..`PROF-04`) — 18 SP
- [x] **Epic 4 — Cuentas Financieras y RBAC** (`ACC-01`..`ACC-04`) — 13 SP
- [x] **Epic 5 — Registro Ultrarrápido (<3s) y Multidivisa** (`TXN-01`..`TXN-05`) — 21 SP
- [x] **Epic 6 — Presupuestos, Analíticas y Exportación** (`BUD-01`, `BUD-02`, `ANL-01`..`ANL-03`) — 16 SP
- [x] **Epic 7 — Android Nativo** (`MOB-01`, `MOB-02`, `MOB-03`) — 7 SP

### Estabilización, `FX-01` y UI Semántica
- [x] **Bugfix de listas vacías JSON (`nil` slices en Go):** inicialización con `make([]T, 0)` en repositorios Go y lectura defensiva (`res?.data`) en stores Zustand.
- [x] **`FX-01` (5 SP) — Divisa Base, Tasas del Día y Conversión Activa:** pestaña *Divisas y Tasas* (`SettingsHub`), worker cada 12h + `POST /api/v1/currencies/rates/sync`, edición manual `PUT /api/v1/currencies/rates`, recálculo histórico opcional y toggle de conversión activa en *Cuentas Financieras*.
- [x] **Corrección semántica de colores:** separación de `--destructive` respecto al tema Coral y colores fijos para gastos (`rose`), ingresos (`emerald`), transferencias (`sky`) y conversiones neutras.
- [x] **Vista previa JSON mejorada:** franja KPI de 5 columnas y tabla interactiva (`Cuentas`, `Movimientos`, `Compromisos`) antes de restaurar respaldos.

### Epic 8 — Soberanía de Datos y Automatización (11 SP)
- [x] **`DATA-01` (5 SP) — Restauración JSON e Importador CSV Bancario:** restauración SQL atómica e importador CSV con presets (`Genérico`, `Bancolombia`, `Nu`, `Nequi`, `BBVA`, `Revolut`), mapeo de columnas y deduplicación.
- [x] **`REC-02` (3 SP) — Scheduler Automático de Recurrentes y Proyección 30 Días:** worker cada 6h en Go (`process-due`) y panel de flujo proyectado (`15d` / `30d` / `60d`).
- [x] **`ANL-04` (3 SP) — Evolución Histórica de Patrimonio Neto:** gráfico de área/línea en Recharts (`6M` / `12M`).

---

## 2. Pendiente para Cerrar `v1.0.0`

### A. Epic 9 — Metas de Ahorro y Colaboración Avanzada (10 SP) *(Implementada)*
- [x] **`GOAL-01` (5 SP) — Bolsillos / Metas de Ahorro (*Sinking Funds*):**
  - Metas virtuales vinculadas opcionalmente a una cuenta con fecha objetivo, aporte mensual sugerido, historial de aportes/retiros y barra plana de 4px.
- [x] **`COLLAB-01` (5 SP) — División de Gastos y Liquidación en Cuentas Compartidas:**
  - División `equal` (50/50), `percentage` (%) o `exact` (monto exacto) entre miembros de una cuenta compartida.
  - Balance neto de liquidación (*"Perfil A le debe $X a Perfil B"*) saldable en 1 toque.

### B. Epic 10 — Móvil Nativo Avanzado y Offline-First (11 SP)
- [ ] **`MOB-04` (3 SP) — Biometría Nativa Android:**
  - Conectar huella / rostro al desbloqueo de perfiles con PIN reutilizando la columna `use_biometrics` en `koin_auth.profiles`.
- [ ] **`MOB-05` (5 SP) — Modo Offline-First con Cola de Sincronización:**
  - Cola local en `IndexedDB` / storage nativo de Capacitor con `client_tx_id` idempotente en Go y sincronización automática al reconectar.
- [ ] **`MOB-06` (3 SP) — App Shortcuts, Quick Tile y Lector Local de Notificaciones:**
  - Atajo de ícono / Quick Tile directo a `QuickEntryPad` y detección opcional y local de notificaciones/SMS bancarios.

### C. Higiene Técnica, Despliegue y QA (`DEPLOY-01`, `DEPLOY-02` — 6 SP)
- [ ] **Alineación de versiones a `1.0.0`:** sincronizar `package.json`, `apps/server/package.json`, `apps/web/package.json`, `packages/shared/package.json` y `README.md`.
- [ ] **Compatibilidad Capacitor Android:** alinear plugins `@capacitor/app`, `@capacitor/haptics` y `@capacitor/status-bar` (`^8.x`) con `@capacitor/core` / `@capacitor/android` (`^7.6.10`).
- [ ] **Higiene de documentación:** actualizar `documentation/USER_STORIES.md` al stack real (Go + `pgxpool`).
- [ ] **CI/CD GitHub Actions:** integrar workflows `.github/workflows/{ci,deploy,android}.yml` y plantilla de PR (rama `chore/github-ci-cd`).
- [ ] **`DEPLOY-01` (3 SP) — Despliegue Productivo en Heroku:** aprovisionar `heroku-postgresql:essential-0`, configurar `NODE_ENV=production`, `JWT_SECRET` y `CORS_ALLOWED_ORIGINS`, desplegar contenedor unificado y verificar `/api/health` y navegación SPA.
- [ ] **`DEPLOY-02` (3 SP) — Matriz de Pruebas Funcionales y Evidencias:** 1 caso de prueba por HU, evidencias de velocidad (`<3s`), tests automatizados en Go (`go test -race ./...`) y validación de compilación APK Android.

---

## 3. Resumen de Esfuerzo Pendiente para `v1.0.0`

| Bloque | HUs | Story Points | Estado |
| :--- | :--- | :---: | :---: |
| **Epics 1–7 + FX-01 + Epic 8** | 31 HUs | **108 SP** | Listo |
| **Epic 9 — Metas y Colaboración** | `GOAL-01`, `COLLAB-01` | **10 SP** | En curso |
| **Epic 10 — Móvil Avanzado y Offline** | `MOB-04`, `MOB-05`, `MOB-06` | **11 SP** | Pendiente |
| **Cierre v1.0.0 — Deploy & QA** | `DEPLOY-01`, `DEPLOY-02` | **6 SP** | Pendiente |
| **TOTAL PENDIENTE `v1.0.0`** | **7 HUs** | **27 SP** | |
