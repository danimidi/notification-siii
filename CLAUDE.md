# Principios de trabajo

## Idioma

- Escribe en inglés el código, los comentarios, los mensajes de commit y la documentación, salvo este CLAUDE.md: va en español, igual que todo lo que añadas en él.
- Escribe las specs en el mismo idioma de la descripción de la feature que te doy; mantén en inglés el código, los nombres de los tests, los mensajes de commit, el README y los identificadores (p. ej. AC-01).

## Spec primero

- Antes de construir algo no trivial, debe existir en `specs/` una spec con criterios de aceptación numerados (AC-01, AC-02...).
- Si no existe, escríbela (o ejecuta `/spec`) y consigue mi aprobación antes de escribir código.

## TDD

- Ciclo obligatorio: escribe el test, EJECÚTALO y muestra que falla; escribe el código mínimo; ejecútalo y muéstralo en verde; después refactoriza.
- Nunca des algo por terminado sin haber ejecutado los tests y mostrado la salida.

## Ambigüedad y decisiones

- Cuando algo sea ambiguo, pregúntame. No inventes requisitos.
- Explica en pocas líneas cada decisión de diseño importante y sus trade-offs.
- Prefiere la solución simple. Nada de abstracciones sin una necesidad concreta.

## Cambios y commits

- Cambios pequeños. Commits atómicos con conventional commits (`feat:`, `fix:`, `test:`, `refactor:`, `docs:`, `chore:`).
- Nunca escribas secretos en el código ni en los commits.

## Revisión de código generado por IA

- Sé crítico. Revisa concurrencia, errores ignorados, casos límite y tests que nunca podrían fallar.

## Proyecto
