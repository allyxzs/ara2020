[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# ARA 2020 — Planificador de Robots de Construcción

![logo](assets/logo.svg)

**Trabajo pesado para máquinas, obras seguras para personas.**

## Qué hace

Planifica robots de albañilería, impresión e inspección en obra por área, ritmo del robot, peligro y supervisión humana, clasificando ganancias seguras primero.

> Ayuda de planificación de obra solamente: no sustituye ingenieros licenciados, responsables de seguridad ni regulación local de construcción.

Formato de entrada: JSON `{"items":[{"name": "...", `area_m2` (Área (m²)), `robot_rate_m2_day` (Ritmo del robot (m²/día)), `hazard_pct` (Peligro (%)), `supervision_pct` (Supervisión humana (%))}]}`. Each item gets a 0–100 score, a level (`strong`/`steady`/`review`), flags, and horas de equipo estimadas ahorradas; the summary reports count, average, best item, items needing attention and total derived.

## Captura de pantalla

![print](assets/print.png)

## Demostración (determinística, sin conexión, datos ficticios)

```bash
./bin/ara2020 demo
./bin/ara2020 plan exemplo/items.json
./bin/ara2020 grafico assets/grafico.svg
./bin/ara2020 serve   # http://127.0.0.1:20200
./bin/ara2020 --version
```

```json
{
 "agent": "ara2020",
 "date": "2026-12-18",
 "items": [
  {
   "name": "Brazo de albañilería, bloque A",
   "score": 65.9,
   "level": "steady",
   "derived": 64.7,
   "flags": []
  },
  {
   "name": "Robot atador de armadura",
   "score": 55.7,
   "level": "steady",
   "derived": 50.4,
   "flags": []
  },
  {
   "name": "Dron de escaneo de obra",
   "score": 93.0,
   "level": "strong",
   "derived": 121.5,
   "flags": [
    "strong"
   ]
  },
  {
   "name": "AGV de transporte de materiales",
   "score": 75.4,
   "level": "strong",
   "derived": 85.2,
   "flags": []
  },
  {
   "name": "Escalador de inspección de fachada",
   "score": 41.7,
   "level": "review",
   "derived": 29.7,
   "flags": [
    "review"
   ]
  }
 ],
 "summary": {
  "count": 5,
  "average": 66.3,
  "best": "Dron de escaneo de obra",
  "caution": 2,
  "total_derived": 351.5
 }
}
```

## Gráfico de notas

![grafico](assets/grafico.svg)

## API

- `GET /api/health` → `{"ok":true,"agente":"ara2020","porta":20200}`
- `GET /api/demo` → demo analysis JSON
- `POST /api/plan` with the input JSON above → analysis JSON

The web UI is fully trilingual (EN/PT/ES selector, preference saved in localStorage, English by default).

## Pruebas

```bash
make check
```

## Privacidad

Local y privado: el servidor escucha solo en 127.0.0.1:20200, sin red externa, sin CDN, sin telemetría, solo biblioteca estándar, cero dependencias.

## Límites honestos

Las notas son estimaciones ponderadas transparentes de las cuatro entradas, no mediciones. Los valores derivados son estimaciones de planificación; valida con datos reales y profesionales cualificados antes de actuar.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
