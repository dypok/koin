# Auditoría QA E2E & Plan de Inducción (Onboarding) — Koin v1.0.0

**Fecha:** 24/12/2026  
**Entorno probado:** `http://localhost:3000` (build unificado Docker `koin-app` + PostgreSQL 16 `koin-db`)  
**Cuenta provisional:** `qa.koin.demo2026@ejemplo.com` / `QA Koin Demo` (Moneda base `COP`, perfil inicial `Personal`)  
**Salud técnica:** `0` errores HTTP (`4xx`/`5xx`) en 50 respuestas inspeccionadas · `0` errores en consola.  
**Última captura verificada por host:** `final_step_89.png` (`http://localhost:3000`)

---

## 1. Cobertura de Flujos E2E

| Flujo | Ruta | Estado | Observaciones clave |
| :--- | :--- | :--- | :--- |
| Login y Registro | `/` → `/accounts` | Fricción | Validación de contraseña en vivo OK, pero sin onboarding post-registro; sin sesión muestra login manteniendo URL `/accounts`. |
| Cuentas Multidivisa | `/accounts` | OK con fricciones | Creación automática (`Efectivo`, `Banco`), `Nu USD`, `Tarjeta de Crédito COP` (`-$ 450.000`), toggle de conversión activa (`$ 4.769.974` ↔ `-$ 450.000`) y modal de compartir OK. |
| Registro Rápido (2 toques) | Modal `+ Nuevo Movimiento` | OK con fricciones | Gastos COP/USD, ingreso, transferencia y Toast `DESHACER` OK. Tasa mostrada con 6 decimales (`3479.982346`). |
| Historial y Filtros | `/transactions` | Fricción | Filtros por tipo/cuenta OK; búsqueda solo consulta notas (no categorías/cuentas), sin edición directa y botón eliminar oculto hasta hover. |
| Compromisos y Proyección | `/transactions/recurring` | **Falla (P0)** | `Flujo Proyectado a 30 Días` no se refresca reactivamente tras crear un compromiso hasta cambiar horizonte (`15d`/`60d`) o recargar. |
| Presupuestos y Bolsillos | `/budgets`, `/goals` | OK (desktop) / **Falla (móvil)** | Gastos sin presupuesto, estados semafóricos y `Fondo de emergencia` (`10% → 15%`, aporte sugerido `$ 708.333/mes`) funcionan; en `390x844` hay truncamiento y overflow severo. |
| Inicio y Balance | `/home` | Fricción / Bugs menores | KPIs, Patrimonio Neto (`6M`/`12M`) y Flujo de Caja OK. Tipos crudos (`bank`/`cash`/`credit`), `"Ayer"` por desfase UTC vs local, y dona repitiendo color morado. |
| Configuración (6 pestañas) | `/settings/*` | OK con fricciones | Conversor rápido (`100 USD = $ 347.998`), tabla de tasas y cambio `Coral + Modo Claro` OK; scrollbar horizontal en tabs en `1280x800` y jerga técnica en textos. |
| Móvil (`390x844`) | Varias | **Falla visual (P0)** | Barra inferior no fija (`position: fixed`), overflow en `/goals` (`735px` en `390px`), nombres truncados en `/budgets` y teclado de `+ Nuevo Movimiento` recortado. |

---

## 2. Hallazgos Priorizados (Para `UX-01` y `UX-02`)

### Prioridad P0 — Bugs funcionales y móvil
1. **Reactividad en `ProjectedCashflowPanel` (`REC-02`):** al crear o editar una regla en `/transactions/recurring`, disparar `fetchProjection()` automáticamente sin obligar a recargar o cambiar horizonte.
2. **Barra de navegación inferior en móvil (`App.tsx`):** fijarla al viewport con `fixed bottom-0 inset-x-0` y añadir `pb-20` al contenido principal en móvil para que no quede al final del scroll.
3. **Overflow horizontal en `/goals` (`GoalsView.tsx`):** permitir `flex-wrap` y reorganizar montos/botones en fila inferior en pantallas pequeñas (`<640px`) para mantener ancho `<= 390px`.
4. **Layout móvil en `/budgets` (`BudgetsView.tsx`):** apilar nombre, montos y acciones verticalmente en `<640px` para evitar nombres truncados a una letra (`A...`, `S.`) y filtros recortados (`En Orde...`).
5. **Modal `+ Nuevo Movimiento` en móvil:** limitar altura con scroll interno limpio, hacer sticky el footer/acciones y permitir cierre con tecla `Escape`.

### Prioridad P1 — Bugs visuales, copy y contraste
1. **Desfase UTC vs local en `Últimos Movimientos` (`/home`):** movimientos de hoy aparecen como `"Ayer"`; formatear usando fecha local del navegador.
2. **Tipos de cuenta sin traducir (`/home`):** reemplazar `bank`, `cash`, `credit`, `savings`, `investment` por etiquetas en español (`Banco`, `Efectivo`, `Crédito`, `Ahorros`, `Inversión`).
3. **Paleta de dona repetida (`CategoryDonutChart`):** asignar colores distintos cuando dos categorías consecutivas compartan tono.
4. **Doble signo en `AccountModal` para tarjetas de crédito:** al prefijar `-`, sanitizar cualquier `-` digitado por el usuario para evitar `- -450.000`.
5. **Espaciado y visibilidad en `/transactions`:** corregir `Hoy(4)` → `Hoy (4)` y dejar siempre visible (con opacidad sutil) el botón de eliminar en móvil/táctil.
6. **Jerga técnica y strings en inglés:** limpiar textos como `Modo actual: dark`, `COP · gold`, `iconos SVG de Lucide`, `UTF-8 con BOM`, `Volcado relacional`, `transacción SQL atómica`.
7. **Contraste de botones deshabilitados y `Coral + Claro`:** mejorar contraste de botones primarios deshabilitados y calibrar el cálculo de texto legible sobre `#F43F5E`.
8. **Scroll horizontal en tabs de `/settings/*`:** compactar padding/gap en `1280x800` para mostrar las 6 pestañas sin scrollbar.
9. **Flechas numéricas nativas en `/settings/currencies`:** ocultar spinners por defecto en modo oscuro o estandarizar estilo.
10. **Accesibilidad:** evitar botones anidados dentro de `role="button"` en `/transactions/recurring` y añadir `aria-label` en inputs de carga de archivos en `/settings/data`.

### Mejoras de uso diario (`UX-02`)
- **Edición directa de movimientos** en `/transactions`.
- **Búsqueda integral** por nota, nombre de categoría y nombre de cuenta.
- **Aviso de sobregiro** en cuentas de efectivo/débito cuando un gasto deja el saldo negativo (sin bloquear tarjetas de crédito).
- **Tasa de cambio legible** (`1 USD = 3.480 COP`) con decimales exactos en tooltip/detalle.
- **Aclaración en `Conversión del día: Inactiva`** indicando que el balance consolidado excluye cuentas en divisas distintas.
- **Flujo guiado de pago de tarjeta de crédito** desde Transferencias + indicador cupo usado vs disponible.
- **Footer sticky y soporte `Escape`** en todos los modales extensos (`Nuevo Compromiso`, `Nuevo Bolsillo`).

---

## 3. Roadmap del Tutorial de Inducción Post-Registro (`ONB-01`)

### Objetivo
Que un usuario recién registrado entienda en **menos de 45 segundos** cómo organizar sus finanzas en Koin, ajuste sus saldos reales iniciales y registre su primer movimiento real sin fricción.

### Arquitectura sugerida
- Guardar estado `onboardingCompleted` por perfil (en `theme_config` / columna dedicada en `koin_auth.profiles` o `localStorage` por `profileId` en primera iteración).
- Lanzar automáticamente al terminar `RegisterForm` cuando el perfil no tenga movimientos registrados.
- Permitir relanzarlo desde **Configuración → Perfiles de Usuario → Ver tutorial de inicio**.
- Diseño plano de 1px con barra de progreso de 4 pasos, botón **Omitir tutorial** siempre visible y soporte de teclado (`Escape` / `Enter`).

### Flujo interactivo en 4 pasos
1. **Paso 1 — Tu Perfil y Moneda Base:** explica el concepto de perfiles independientes estilo streaming y cómo tu moneda base (`COP` / `USD` / etc.) consolida cuentas en distintas divisas con tasa del día.
2. **Paso 2 — Pon al día tus Cuentas:** permite editar en línea el saldo inicial real de `Billetera Efectivo` y `Cuenta Bancaria` o abrir rápidamente el creador de tarjeta de crédito / cuenta en otra divisa.
3. **Paso 3 — Registra en 2 Toques:** vista guiada hacia `+ Nuevo Movimiento` destacando las categorías frecuentes, el teclado rápido y el botón `DESHACER` de 5 segundos.
4. **Paso 4 — Control Proactivo (Presupuestos, Proyección, Bolsillos y Bot):** mapa visual en 4 líneas mostrando cómo Koin conecta *Presupuestos Mensuales*, *Compromisos / Flujo Proyectado 30d*, *Bolsillos de Ahorro* y el futuro *Asistente de WhatsApp / Telegram* (`BOT-01`..`BOT-03`).
