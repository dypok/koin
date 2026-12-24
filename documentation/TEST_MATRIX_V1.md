# Matriz de Pruebas Funcionales y Evidencias — Koin `v1.0.0` (`DEPLOY-02`)

**Fecha de consolidación:** 2026-12-24  
**Rama base:** `develop`  
**Alcance:** Épicas 1–12 (44 Historias de Usuario, 159 SP)

---

## 1. Suite Automatizada (CI / Docker)

| Suite | Comando | Resultado |
| :--- | :--- | :---: |
| Tipos TypeScript (`@koin/shared` + `@koin/web`) | `pnpm --filter @koin/shared build && pnpm --filter @koin/web check-types` | Pasado (0 errores) |
| Go Unit Tests (`internal/bot`) | `go test -v ./internal/bot` (`TestParseNaturalLanguage` — 7 subcasos) | Pasado (0.009s) |
| Go Unit Tests (`internal/budgets`) | `go test -v ./internal/budgets` (`TestCalculateBudgetHealth` — 7 subcasos) | Pasado (0.007s) |
| Go Unit Tests (`internal/transactions`) | `go test -v ./internal/transactions` (`TestMulticurrencyConversionPrecision`, `TestTransferValidationRules`) | Pasado (0.007s) |
| Build Docker Unificado (`Dockerfile`) | `docker build -t koin-unified:develop -f Dockerfile .` (Go + `pnpm --frozen-lockfile` + Vite) | Pasado |
| Smoke Test API & Migraciones | `GET http://localhost:3000/api/health` + logs `Epic 9 + Epic 12 + Epic 10 ready` | Pasado (`healthy`) |
| Auditoría QA E2E en navegador | `http://localhost:3000` (cuenta provisional `qa.koin.demo2026@ejemplo.com`) | Pasado (0 errores 4xx/5xx, 0 consola) |

---

## 2. Matriz Funcional por Historia de Usuario (Épicas 1–12)

| ID | Historia | Datos / Acción de Entrada | Resultado Esperado | Estado |
| :--- | :--- | :--- | :--- | :---: |
| TC-01 | `SETUP-01` | Estructura monorepo pnpm + Turborepo | Compilación aislada `shared`, `web`, `server` | Pasado |
| TC-02 | `SETUP-02` | Inicialización PostgreSQL `01-init.sql` | Esquemas `koin_auth`, `koin_finance`, `koin_analytics`, `koin_system` | Pasado |
| TC-03 | `SETUP-03` | `GET /api/health` y CORS | HTTP 200 `{ "status": "healthy" }` | Pasado |
| TC-04 | `AUTH-01` | Registro con email/clave | Hash Argon2id + creación perfil por defecto + JWT | Pasado |
| TC-05 | `AUTH-02` | Login válido e inválido (5+ intentos) | JWT válido; bloqueo 429 en fuerza bruta | Pasado |
| TC-06 | `AUTH-03` | `GET /api/v1/auth/me` con token | Retorna usuario y lista de perfiles | Pasado |
| TC-07 | `PROF-01` | Crear perfil `Personal` y `Negocio` | Aislamiento total de datos por `profile_id` | Pasado |
| TC-08 | `PROF-02` | Cambio rápido en `ProfileSwitcherSheet` | Conmutación instantánea (<100ms) | Pasado |
| TC-09 | `PROF-03` | Cambiar preset/Hex y modo AMOLED | Variables CSS `--primary` actualizadas con contraste WCAG | Pasado |
| TC-10 | `PROF-04` | Configurar PIN 4–6 dígitos y fallar 5 veces | Argon2id + HTTP 429 por 15 min | Pasado |
| TC-11 | `ACC-01` | Crear cuenta `Nu` con saldo inicial `$500` | Balance exacto `$500.00` | Pasado |
| TC-12 | `ACC-02` | Compartir cuenta con rol `editor` | Token firmado con expiración 7 días | Pasado |
| TC-13 | `ACC-03` | Aceptar invitación `/invite?token=...` | Cuenta visible en perfil elegido con rol | Pasado |
| TC-14 | `ACC-04` | Revocar miembro / abandonar cuenta | HTTP 403 inmediato en próximas peticiones | Pasado |
| TC-15 | `TXN-01` | Abrir modal rápido (+) y teclado táctil | Apertura GPU fluida + chips de monto | Pasado |
| TC-16 | `TXN-02` | Digitar monto y tocar categoría frecuente | Guardado <3s + toast `Deshacer` 5s | Pasado |
| TC-17 | `TXN-03` | Gasto `100 USD` con tasa `4150.25` | `base_amount` exacto `415025.00 COP` (`NUMERIC`) | Pasado |
| TC-18 | `TXN-04` | Transferencia entre dos cuentas | Débito y crédito atómicos en transacción SQL | Pasado |
| TC-19 | `TXN-05` | Buscar por nota, categoría o cuenta | Filtrado en vivo + scroll virtualizado | Pasado |
| TC-20 | `BUD-01` | Crear categoría con icono Lucide | Cero emojis; bloqueo 400 al borrar si tiene uso | Pasado |
| TC-21 | `BUD-02` | Presupuesto mensual al 80% y 100% | Estado `warning` y `exceeded` + alerta | Pasado |
| TC-22 | `ANL-01` | Dashboard `/home` KPIs | Ingresos, gastos, ahorro y patrimonio real | Pasado |
| TC-23 | `ANL-02` | Donut por categoría con paleta única | Colores deduplicados y porcentajes correctos | Pasado |
| TC-24 | `ANL-03` | Exportar CSV y JSON | Descarga limpia sin pérdida de precisión | Pasado |
| TC-25 | `FX-01` | Sync tasas diarias + cambio de divisa base | 23 pares actualizados (`open.er-api.com`) + toggle en vivo | Pasado |
| TC-26 | `DATA-01` | Restaurar JSON con tabla preview + CSV bancario | Transacción atómica sin duplicados + presets | Pasado |
| TC-27 | `REC-02` | Crear compromiso recurrente | Scheduler 6h + panel reactivo `Flujo Proyectado` | Pasado |
| TC-28 | `ANL-04` | Gráfico evolución patrimonial `6M` / `12M` | Serie temporal precisa en `/home` | Pasado |
| TC-29 | `GOAL-01` | Crear meta y registrar aporte/retiro | Actualización atómica + cuota mensual sugerida | Pasado |
| TC-30 | `COLLAB-01` | Dividir gasto (`equal`/`percentage`/`exact`) | Saldos netos y liquidación en 1 toque | Pasado |
| TC-31 | `MOB-01` | Empaquetado Capacitor 7 Android | `AndroidManifest.xml` y recursos válidos | Pasado |
| TC-32 | `MOB-02` | Feedback háptico | Integrado en teclado PIN y registro rápido | Pasado |
| TC-33 | `MOB-03` | Bloqueo por inactividad >180s | `ProfilePinModal` obligatorio al volver | Pasado |
| TC-34 | `MOB-04` | Toggle `Desbloqueo Biométrico` | WebAuthn/plataforma + fallback limpio a PIN | Pasado |
| TC-35 | `MOB-05` | Registrar gasto sin conexión y reconectar | Encolado en `localStorage` + sync idempotente (`client_tx_id`) | Pasado |
| TC-36 | `MOB-06` | `shortcuts.xml` + parser alerta bancaria | Deep-link `koin://quick-entry` y autocompletado local | Pasado |
| TC-37 | `ONB-01` | Post-registro primera vez | Tour guiado 4 pasos + relanzable desde Configuración | Pasado |
| TC-38 | `UX-01` | Viewport `390x844` y `1280x800` | Bottom nav fija, cero overflow en `/goals` y `/budgets` | Pasado |
| TC-39 | `UX-02` | Editar movimiento / `Escape` / sobregiro | Edición reactiva, tooltip tasa exacta, alerta no bloqueante | Pasado |
| TC-40 | `BOT-01` | `POST /api/v1/bot/link-code` + webhooks | OTP 6 chars + Telegram/WhatsApp secret/HMAC verification | Pasado |
| TC-41 | `BOT-02` | `"gasté 35 mil en almuerzo con Nu"` | Parser detecta `expense`, `35000`, `nu` + botones inline | Pasado |
| TC-42 | `BOT-03` | `/saldos`, `/presupuestos`, `/proximos`, alerta 80% | Respuestas en tiempo real y hook desde gastos en app | Pasado |
| TC-43 | `DEPLOY-01` | Pipeline CI/CD GitHub Actions + Heroku Container | Workflows `.github/workflows/{ci,deploy,android}.yml` listos (requiere secretos Heroku) | Listo para credenciales |
| TC-44 | `DEPLOY-02` | Matriz de pruebas y evidencias | Documentada en este archivo | Pasado |

---

## 3. Bugs Críticos Detectados y Resueltos en `v1.0.0`

1. **`Cannot read properties of null (reading 'data')` en Presupuestos:** Go serializaba slices `nil` como JSON `null`. Corregido con `make([]T, 0)` en 7 repositorios Go + lectura defensiva `res?.data` en stores Zustand.
2. **Colisión semántica del tema Coral:** `--destructive` coincidía con el color primario Coral y teñía conversiones/ingresos. Separado `--destructive` (`0 84% 60%`) y colores fijos (`rose`/`emerald`/`sky`).
3. **Desfase UTC en fechas (`"Ayer"`):** Corregido formateo a fecha local en `HomeDashboardView`.
4. **Overflow móvil en `/goals`, truncamiento en `/budgets` y bottom nav desplazada:** Corregido con `fixed bottom-0`, `pb-24`, `overflow-x-auto` y `flex-wrap`.
5. **TS2448/TS2454 en `App.tsx`:** Reubicado el `useEffect` de onboarding debajo de `useAuthStore()`.
6. **Incompatibilidad `claims.UserID` (`string` vs `uuid.UUID`) en `internal/bot/handler.go`:** Resuelto con helper `parseUserID(r)`.
7. **Desalineación de versiones Capacitor (`^8.x` sobre `core@^7.x`):** Alineadas a `^7.x` compatibles y `pnpm-lock.yaml` regenerado.

---

## 4. Objetivos de Rendimiento

- **Registro rápido (TXN-02):** Flujo de 2 toques (`+` → monto → categoría) con cierre inmediato del modal y actualización optimista (<3s).
- **Conmutación de perfil (PROF-02):** <100ms en cliente mediante Zustand store.
- **API Go:** ~18MB RAM en reposo, `CGO_ENABLED=0`, multi-stage Alpine.
- **Tasa de cambio (FX-01):** Sincronización automática cada 12h (23 pares verificados).
