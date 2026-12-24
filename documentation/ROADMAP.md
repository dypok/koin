# Roadmap de Ejecución — Koin (v0.7 → v1.0 → v1.3)

Hoja de ruta actualizada y ejecutable de **Koin** sobre el stack real en producción:
- **Backend:** Go 1.26 + Chi Router + `pgxpool` + `shopspring/decimal` + Argon2id + JWT
- **Frontend:** React 19 + TypeScript 5.7 + Vite 6 + Tailwind CSS 3.4 + Zustand 5 + Recharts
- **Base de Datos:** PostgreSQL 16 Multi-Schema (`koin_auth`, `koin_finance`, `koin_analytics`, `koin_system`)
- **Móvil:** Capacitor 7 (Android)
- **Infraestructura:** Turborepo + pnpm + Docker / Heroku Container (`Dockerfile` + `heroku.yml`)

---

## Mapa de Ejecución

```mermaid
flowchart LR
    A["Estado Actual (v0.7.0 + develop)"] --> B["v1.0.0: Cierre, FX-01 y Deploy"]
    B --> C["v1.1.0: Epic 8 Soberanía y Automatización"]
    C --> D["v1.2.0: Epic 9 Metas y Colaboración"]
    D --> E["v1.3.0: Epic 10 Móvil Avanzado y Offline"]
```

---

## 1. Estado Actual (v0.1.0 – v0.7.0 + `develop`)

### Épicas completadas en backlog (27 / 29 HUs — 92 / 98 SP)
- [x] **Epic 1 — Monorepo y DevOps** (`SETUP-01`, `SETUP-02`, `SETUP-03`) — 9 SP
- [x] **Epic 2 — Autenticación** (`AUTH-01`, `AUTH-02`, `AUTH-03`) — 8 SP
- [x] **Epic 3 — Perfiles Independientes y Temas** (`PROF-01`..`PROF-04`) — 18 SP
- [x] **Epic 4 — Cuentas Financieras y RBAC** (`ACC-01`..`ACC-04`) — 13 SP
- [x] **Epic 5 — Registro Ultrarrápido (<3s) y Multidivisa** (`TXN-01`..`TXN-05`) — 21 SP
- [x] **Epic 6 — Presupuestos, Analíticas y Exportación** (`BUD-01`, `BUD-02`, `ANL-01`..`ANL-03`) — 16 SP
- [x] **Epic 7 — Android Nativo** (`MOB-01`, `MOB-02`, `MOB-03`) — 7 SP

### Avances en rama `develop` (pendientes de merge a `main`)
6 commits por delante de `main` con mejoras de dashboard y presupuestos:
- Botón rápido responsivo de *Nuevo Movimiento* en navbar móvil.
- Vistas de *Inicio y Balance* (`HomeDashboardView`) y *Presupuestos* (`BudgetsView`) con widgets en vivo y sección de gastos sin presupuesto.
- Mejoras de contraste SVG, eje temporal continuo, capas de tooltips y distribución por categoría en gráficos Recharts.

---

## 2. Release v1.0.0 — Cierre del Backlog Actual + Bloqueantes

Objetivo: dejar Koin estable, desplegado en producción, con gestión completa de divisas y respaldo de pruebas.

### A. Estabilización y consolidación técnica
- [x] **Bugfix de listas vacías JSON (`nil` slices en Go):** inicialización con `make([]T, 0)` en repositorios Go (`budgets`, `analytics`, `categories`, `transactions`, `accounts`, `profiles`, `recurring`) y lectura defensiva (`res?.data`) en stores Zustand (`budgetStore`, `analyticsStore`, `transactionStore`). Resuelve el error `Cannot read properties of null (reading 'data')` en Presupuestos.
- [ ] **Merge `develop` → `main`:** integrar los 6 commits de `develop` sin regresiones.
- [ ] **Alineación de versiones a `1.0.0`:** sincronizar `package.json` raíz, `apps/server/package.json` (`0.6.0`), `apps/web/package.json` (`0.7.0`), `packages/shared/package.json` (`0.7.0`) y `README.md` (`v0.4.3`).
- [ ] **Compatibilidad Capacitor Android:** alinear versiones de `@capacitor/app`, `@capacitor/haptics` y `@capacitor/status-bar` (actualmente `^8.x`) con `@capacitor/core` / `@capacitor/android` (`^7.6.10`).
- [ ] **Higiene de documentación:** actualizar `documentation/USER_STORIES.md` para reflejar el stack real (Go + `pgxpool` en lugar de Express + Drizzle + Swagger).

### B. `FX-01` (5 SP) — Divisa Base, Tasas del Día y Conversión Activa *(Implementada)*
**Problema previo:** la divisa base solo se cambiaba dentro de *Configuración → Perfiles → Administrar → Editar* (sin recalcular históricos), las tasas de `koin_system.exchange_rates` eran valores semilla estáticos sin sincronización diaria, y no existía un interruptor para ver saldos convertidos a la tasa del día.

**Alcance:**
- [x] **Pestaña "Divisas y Tasas" en `SettingsHub.tsx`:** cambiar `baseCurrency` del perfil en 1 clic, eligiendo si recalcular el `base_amount` histórico (y presupuestos) o aplicar únicamente a nuevos movimientos.
- [x] **Sincronización diaria en backend Go:** endpoint `POST /api/v1/currencies/rates/sync`, `PUT /api/v1/currencies/rates` y worker automático cada 12h contra `open.er-api.com`, persistiendo en `koin_system.exchange_rates` con fecha `updated_at` visible, edición manual por par y fallback offline.
- [x] **Toggle de conversión activa del día:** permite activar/desactivar la visualización de saldos y totales convertidos en tiempo real con la tasa del día hacia la divisa elegida (con conversor rápido en Configuración).
- [x] **Guía UX en cambio de divisa de cuenta:** aviso claro en `AccountModal` cuando se edita una cuenta con movimientos (dirigiendo a *Configuración → Divisas y Tasas*).

### C. `DEPLOY-01` (3 SP) — Despliegue Productivo en Heroku
- [ ] Aprovisionar `heroku-postgresql:essential-0` y asociar `DATABASE_URL`.
- [ ] Configurar variables de entorno: `NODE_ENV=production`, `JWT_SECRET` (mínimo 32 caracteres), `CORS_ALLOWED_ORIGINS`.
- [ ] Desplegar contenedor unificado (`heroku.yml` + `Dockerfile`).
- [ ] Verificar `/api/health` (`"status": "healthy"`) y navegación SPA en producción (`pushState` / recargas).

### D. `DEPLOY-02` (3 SP) — Matriz de Pruebas Funcionales y Evidencias
- [ ] Documentar matriz de pruebas con al menos 1 caso de prueba por HU (29 actuales + `FX-01`).
- [ ] Registrar evidencias de velocidad (`<3s` en registro rápido, `<100ms` en conmutación de perfil).
- [ ] Ampliar tests automatizados en Go (`go test ./...`) para `auth`, `profiles`, `accounts`, `transactions`, `budgets` y `analytics`.
- [ ] Validar compilación APK Android (`npx cap sync android` + Gradle).

---

## 3. Evolución Post-v1.0 — HUs Faltantes (Épicas 8–10)

### Fase v1.1.0 — Epic 8: Soberanía de Datos y Automatización (11 SP) *(Implementada)*
- [x] **`DATA-01` (5 SP) — Restauración JSON e Importador CSV Bancario:**
  - Restaurar un backup JSON completo de perfil dentro de una transacción SQL atómica.
  - Importar extractos CSV (Bancolombia, Nu, Nequi, BBVA, Revolut) con mapeo de columnas y deduplicación por fecha, monto y nota.
- [x] **`REC-02` (3 SP) — Scheduler Automático de Recurrentes y Proyección 30 Días:**
  - Worker cada 6h en Go que ejecuta `process-due` automáticamente.
  - Vista de flujo proyectado (15d / 30d / 60d) mostrando el saldo libre real tras compromisos fijos y cuotas.
- [x] **`ANL-04` (3 SP) — Evolución Histórica de Patrimonio Neto:**
  - Gráfico de área/línea en Recharts con activos menos deudas/tarjetas consolidado en la moneda base del perfil (6M / 12M).

### Fase v1.2.0 — Epic 9: Metas de Ahorro y Colaboración Avanzada (10 SP)
- [ ] **`GOAL-01` (5 SP) — Bolsillos / Metas de Ahorro (*Sinking Funds*):**
  - Metas virtuales vinculadas a una cuenta (ej. *Fondo de emergencia*, *Viaje*, *Impuestos*) con fecha objetivo, aporte mensual sugerido y barra plana de 4px consistente con `BudgetsView`.
- [ ] **`COLLAB-01` (5 SP) — División de Gastos y Liquidación en Cuentas Compartidas:**
  - División `50/50`, porcentajes o montos exactos por miembro al registrar gastos compartidos.
  - Balance de liquidación (*"Perfil A debe $X a Perfil B"*) saldable en 1 toque mediante transferencia interna.

### Fase v1.3.0 — Epic 10: Móvil Nativo Avanzado y Offline-First (11 SP)
- [ ] **`MOB-04` (3 SP) — Biometría Nativa Android:**
  - Conectar huella / rostro al desbloqueo de perfiles con PIN reutilizando la columna `use_biometrics` ya existente en `koin_auth.profiles`.
- [ ] **`MOB-05` (5 SP) — Modo Offline-First con Cola de Sincronización:**
  - Almacenar movimientos sin señal en `IndexedDB` / storage nativo de Capacitor con `client_tx_id` idempotente en Go y sincronización automática al reconectar.
- [ ] **`MOB-06` (3 SP) — App Shortcuts, Quick Tile y Lector Local de Notificaciones:**
  - Atajo de ícono / Quick Tile en Android directo al `QuickEntryPad`.
  - Detección opcional y 100% local de notificaciones/SMS bancarios para pre-llenar monto y comercio.

---

## 4. Resumen de Esfuerzo Restante

| Fase | Alcance | HUs | Story Points |
| :--- | :--- | :---: | :---: |
| **v1.0.0** | Estabilización + `FX-01` + `DEPLOY-01` + `DEPLOY-02` | 3 HUs + cierre técnico | **11 SP** |
| **v1.1.0** | Epic 8 — Soberanía de Datos y Automatización | `DATA-01`, `REC-02`, `ANL-04` | **11 SP** |
| **v1.2.0** | Epic 9 — Metas de Ahorro y Colaboración | `GOAL-01`, `COLLAB-01` | **10 SP** |
| **v1.3.0** | Epic 10 — Móvil Nativo Avanzado y Offline-First | `MOB-04`, `MOB-05`, `MOB-06` | **11 SP** |
| **TOTAL PENDIENTE** | | **11 HUs** | **43 SP** |
