# Roadmap de Ejecución — Koin v1.0.0 (Épicas 1–12)

Hoja de ruta unificada de **Koin** donde todas las épicas (1–12) forman parte del lanzamiento **`v1.0.0`** sobre el stack real en producción:
- **Backend:** Go 1.26 + Chi Router + `pgxpool` + `shopspring/decimal` + Argon2id + JWT
- **Frontend:** React 19 + TypeScript 5.7 + Vite 6 + Tailwind CSS 3.4 + Zustand 5 + Recharts
- **Base de Datos:** PostgreSQL 16 Multi-Schema (`koin_auth`, `koin_finance`, `koin_analytics`, `koin_system`)
- **Móvil:** Capacitor 7 (Android)
- **Canales Conversacionales:** WhatsApp Cloud API + Telegram Bot API (texto + audio STT)
- **Infraestructura:** Turborepo + pnpm + Docker / Heroku Container (`Dockerfile` + `heroku.yml`) + GitHub Actions CI/CD

---

## Mapa de Ejecución (Todo dentro de v1.0.0)

```mermaid
flowchart LR
    A["Epics 1-9 + FX-01 (Listo)"] --> B["Epic 11: Onboarding & QA Fixes"]
    B --> C["Epic 12: Bot WhatsApp/Telegram"]
    C --> D["Epic 10: Móvil Avanzado y Offline"]
    D --> E["Cierre v1.0.0: DEPLOY-01 y DEPLOY-02"]
```

---

## 1. Completado en `v1.0.0` (33 HUs — 118 SP)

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
- [x] **`DATA-01` (5 SP) — Restauración JSON e Importador CSV Bancario.**
- [x] **`REC-02` (3 SP) — Scheduler Automático de Recurrentes y Proyección 30 Días.**
- [x] **`ANL-04` (3 SP) — Evolución Histórica de Patrimonio Neto.**

### Epic 9 — Metas de Ahorro y Colaboración Avanzada (10 SP)
- [x] **`GOAL-01` (5 SP) — Bolsillos / Metas de Ahorro (*Sinking Funds*).**
- [x] **`COLLAB-01` (5 SP) — División de Gastos y Liquidación en Cuentas Compartidas.**

---

## 2. Pendiente para Cerrar `v1.0.0` (11 HUs — 41 SP)

### A. Epic 11 — Inducción (Onboarding), Pulido Visual y UX Diaria (9 SP) *(Ver [QA_AUDIT_AND_ONBOARDING_PLAN.md](QA_AUDIT_AND_ONBOARDING_PLAN.md))*
- [ ] **`ONB-01` (3 SP) — Tutorial Interactivo de Inducción Post-Registro:**
  - Flujo guiado de 4 pasos (`Perfil y Moneda Base` → `Saldos Iniciales` → `Registro 2 Toques` → `Control Proactivo`), omisible y relanzable desde Configuración.
- [ ] **`UX-01` (3 SP) — Hardening Móvil, Reactividad y Pulido Visual (QA P0/P1):**
  - Refresco reactivo de `ProjectedCashflowPanel`, barra inferior móvil fija (`fixed bottom-0`), fixes de overflow en `/goals` y truncamiento en `/budgets`, desfase UTC `"Ayer"`, traducción de tipos de cuenta, colores de dona, doble signo en tarjeta de crédito y limpieza de jerga técnica/inglés.
- [ ] **`UX-02` (3 SP) — Mejoras de Uso Diario:**
  - Edición de movimientos, búsqueda por categoría/cuenta, alerta de sobregiro en efectivo/débito, tasa redondeada con tooltip, aclaración de conversión inactiva, flujo de pago de tarjeta de crédito y cierre por `Escape` / footer sticky en modales.

### B. Epic 12 — Asistente Conversacional WhatsApp / Telegram (15 SP)
- [ ] **`BOT-01` (5 SP) — Vinculación Segura OTP / Deep-Link y Gateway Webhook:**
  - Tabla `koin_auth.bot_links`, endpoints de vinculación y webhooks firmados de Telegram y WhatsApp Cloud API con detección automática de perfil, cuentas, categorías y presupuestos.
- [ ] **`BOT-02` (5 SP) — Registro Multimodal por Texto y Notas de Voz (Audio STT + NLU):**
  - Transcripción de notas de voz + extracción estructurada de monto, divisa, cuenta y clasificación automática con botones interactivos (`Confirmar`, `Cambiar cuenta`, `Cambiar categoría`, `Deshacer`).
- [ ] **`BOT-03` (5 SP) — Uso Completo de la App en el Bot y Alertas Proactivas:**
  - Consultas `/saldos`, `/resumen`, `/presupuestos`, `/metas`, `/proximos`, `/perfil`, alertas automáticas de presupuesto 80%/100% y recordatorios de compromisos/cuotas.

### C. Epic 10 — Móvil Nativo Avanzado y Offline-First (11 SP)
- [ ] **`MOB-04` (3 SP) — Biometría Nativa Android:** huella/rostro conectada a `use_biometrics` en `koin_auth.profiles`.
- [ ] **`MOB-05` (5 SP) — Modo Offline-First con Cola de Sincronización:** cola local (`IndexedDB`/Capacitor) e idempotencia (`client_tx_id`) en Go.
- [ ] **`MOB-06` (3 SP) — App Shortcuts, Quick Tile y Lector Local de Notificaciones:** acceso directo a `QuickEntryPad` y detección local opcional de compras.

### D. Higiene Técnica, Despliegue y QA (`DEPLOY-01`, `DEPLOY-02` — 6 SP)
- [ ] **Alineación de versiones a `1.0.0`:** sincronizar `package.json`, `apps/server/package.json`, `apps/web/package.json`, `packages/shared/package.json` y `README.md`.
- [ ] **Compatibilidad Capacitor Android:** alinear plugins `@capacitor/*` (`^8.x`) con `@capacitor/core` / `@capacitor/android` (`^7.6.10`).
- [ ] **CI/CD GitHub Actions:** subir workflows `.github/workflows/{ci,deploy,android}.yml` desde la rama local `chore/github-ci-cd` (tras `gh auth refresh -h github.com -s workflow`).
- [ ] **`DEPLOY-01` (3 SP) — Despliegue Productivo en Heroku.**
- [ ] **`DEPLOY-02` (3 SP) — Matriz de Pruebas Funcionales y Evidencias.**

---

## 3. Resumen de `v1.0.0`

| Bloque | HUs | Story Points | Estado |
| :--- | :--- | :---: | :---: |
| **Epics 1–9 + FX-01** | 33 HUs | **118 SP** | Listo |
| **Epic 11 — Onboarding & Pulido QA** | `ONB-01`, `UX-01`, `UX-02` | **9 SP** | Pendiente |
| **Epic 12 — Bot WhatsApp / Telegram** | `BOT-01`, `BOT-02`, `BOT-03` | **15 SP** | Pendiente |
| **Epic 10 — Móvil Avanzado y Offline** | `MOB-04`, `MOB-05`, `MOB-06` | **11 SP** | Pendiente |
| **Cierre v1.0.0 — Deploy & QA** | `DEPLOY-01`, `DEPLOY-02` | **6 SP** | Pendiente |
| **TOTAL `v1.0.0`** | **44 HUs** | **159 SP** | |
