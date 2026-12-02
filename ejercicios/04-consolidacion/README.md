# Ejercicio 04 · Consolidación: envío simulado y estadísticas

## Objetivo

Consolidar el trabajo con `struct`, estados tipados, métodos con receptor puntero, validación que devuelve `error`, slices y bucles. Procesar varios correos simulados y calcular cuántos se envían, cuántos fallan y sus porcentajes.

## Código del ejercicio

`main.go` procede del programa final proporcionado por Javier, guardado en su carpeta local `04-consolidación`. Para publicarlo se aplicaron únicamente formato con `gofmt` y sustitución de dos direcciones personales por `alumno1@example.com` y `alumno2@example.com`. No se cambió su lógica. **No se envía correo real**: `enviarCorreo()` solo valida y modifica `Estado`.

## Conceptos puestos en práctica

- `type Estado string` y constantes `Pendiente`, `Enviado` y `Fallido`.
- `Correo` como `struct` con destinatario, asunto, cuerpo y estado.
- `validarCorreo(c Correo) error`: `errors.New(...)` y `nil`.
- `(c *Correo) enviarCorreo()`: modificación del correo original mediante puntero.
- Slice `[]Correo` y recorrido por índice para conservar cambios en sus elementos.
- Recorrido con `range` para contar estados.
- Cálculo de porcentajes con `float64`, después del conteo, y comprobación `total != 0` para evitar dividir entre cero.

## Duda y corrección trabajada

Al calcular los porcentajes antes de acumular los contadores, se comunicó un resultado `NaN`. En la versión final del usuario, los porcentajes se calculan **después** del bucle y únicamente si el total es distinto de cero.

## Pruebas

```bash
go run ./ejercicios/04-consolidacion
go test ./...
```

Verificado el 2 de diciembre de 2026 con Go 1.23.2 (Linux/amd64). La ejecución simulada de los tres correos del programa produjo 2 enviados y 1 fallido, porcentajes `66.66666666666666` y `33.33333333333333`. Se ejecutaron y superaron **8 casos automatizados**, repartidos entre: 4 de validación, 2 de actualización de estado y 2 de estadísticas (incluida la lista vacía sin `NaN`).

`main_test.go` fue generado por el asistente para comprobar el código original. No es código escrito por el estudiante ni acredita por sí solo dominio conceptual. La salida mantiene la etiqueta `Estados:` del programa original para el contador de enviados.
