[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# ARA 2020 — Construction Robot Planner

![logo](assets/logo.svg)

**Heavy work for machines, safe sites for people.**

## What it does

Plans bricklaying, printing and inspection robots on site by area, robot rate, hazard and human supervision, ranking safe wins first.

> Site planning aid only: it does not replace licensed engineers, safety officers or local construction regulation.

Input format: JSON `{"items":[{"name": "...", `area_m2` (Area (m²)), `robot_rate_m2_day` (Robot rate (m²/day)), `hazard_pct` (Hazard (%)), `supervision_pct` (Human supervision (%))}]}`. Each item gets a 0–100 score, a level (`strong`/`steady`/`review`), flags, and estimated crew hours saved; the summary reports count, average, best item, items needing attention and total derived.

## Screenshot

![print](assets/print.png)

## Demo (deterministic, offline, fictional data)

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
   "name": "Bricklaying arm, block A",
   "score": 65.9,
   "level": "steady",
   "derived": 64.7,
   "flags": []
  },
  {
   "name": "Rebar tying crawler",
   "score": 55.7,
   "level": "steady",
   "derived": 50.4,
   "flags": []
  },
  {
   "name": "Site scanning drone",
   "score": 93.0,
   "level": "strong",
   "derived": 121.5,
   "flags": [
    "strong"
   ]
  },
  {
   "name": "Material hauling AGV",
   "score": 75.4,
   "level": "strong",
   "derived": 85.2,
   "flags": []
  },
  {
   "name": "Facade inspection climber",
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
  "best": "Site scanning drone",
  "caution": 2,
  "total_derived": 351.5
 }
}
```

## Score chart

![grafico](assets/grafico.svg)

## API

- `GET /api/health` → `{"ok":true,"agente":"ara2020","porta":20200}`
- `GET /api/demo` → demo analysis JSON
- `POST /api/plan` with the input JSON above → analysis JSON

The web UI is fully trilingual (EN/PT/ES selector, preference saved in localStorage, English by default).

## Tests

```bash
make check
```

## Privacy

Local and private: the server binds only to 127.0.0.1:20200, no external network, no CDN, no telemetry, standard library only, zero dependencies.

## Honest limits

Scores are transparent weighted estimates from the four inputs, not measurements. Derived values are planning estimates; validate with real data and qualified professionals before acting.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
