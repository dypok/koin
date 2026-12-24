## Resumen
<!-- Describe brevemente los cambios y la HU/épica asociada (ej. FX-01, DATA-01, REC-02). -->

## Tipo de cambio
- [ ] `feat`: nueva funcionalidad
- [ ] `fix`: corrección de error
- [ ] `refactor`: refactorización sin cambio funcional
- [ ] `ci` / `chore`: infraestructura, CI/CD o mantenimiento
- [ ] `docs`: documentación

## Rama destino
- [ ] Este PR apunta a **`develop`** (no a `main` directamente)
- [ ] Los commits siguen formato convencional (`feat:`, `fix:`, `ci:`, `docs:`, etc.)

## Checklist de calidad y directivas visuales
- [ ] `pnpm --filter @koin/shared build` y `pnpm --filter @koin/web check-types` pasan sin errores
- [ ] `go vet ./...` y `go test -race ./...` pasan sin errores (si aplica backend)
- [ ] Sin emojis en UI ni en base de datos (solo iconos vectoriales Lucide SVG)
- [ ] Diseño plano con bordes de 1px y sin `<Badge>` innecesarios
- [ ] No se subió ningún archivo `.env` ni secretos

## Verificación / Evidencia
<!-- Comandos ejecutados, endpoints verificados o capturas de pantalla si aplica. -->
