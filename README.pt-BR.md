[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# ARA 2020 — Planejador de Robôs de Construção

![logo](assets/logo.svg)

**Trabalho pesado para máquinas, canteiros seguros para pessoas.**

## O que faz

Planeja robôs de alvenaria, impressão e inspeção no canteiro por área, ritmo do robô, perigo e supervisão humana, ranqueando ganhos seguros primeiro.

> Auxílio de planejamento de canteiro apenas: não substitui engenheiros licenciados, responsáveis de segurança ou regulação local de construção.

Formato de entrada: JSON `{"items":[{"name": "...", `area_m2` (Área (m²)), `robot_rate_m2_day` (Ritmo do robô (m²/dia)), `hazard_pct` (Perigo (%)), `supervision_pct` (Supervisão humana (%))}]}`. Each item gets a 0–100 score, a level (`strong`/`steady`/`review`), flags, and horas de equipe estimadas economizadas; the summary reports count, average, best item, items needing attention and total derived.

## Captura de tela

![print](assets/print.png)

## Demonstração (determinística, offline, dados fictícios)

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
   "name": "Braço de alvenaria, bloco A",
   "score": 65.9,
   "level": "steady",
   "derived": 64.7,
   "flags": []
  },
  {
   "name": "Robô amarrador de armadura",
   "score": 55.7,
   "level": "steady",
   "derived": 50.4,
   "flags": []
  },
  {
   "name": "Drone de escaneamento do canteiro",
   "score": 93.0,
   "level": "strong",
   "derived": 121.5,
   "flags": [
    "strong"
   ]
  },
  {
   "name": "AGV de transporte de materiais",
   "score": 75.4,
   "level": "strong",
   "derived": 85.2,
   "flags": []
  },
  {
   "name": "Escalador de inspeção de fachada",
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
  "best": "Drone de escaneamento do canteiro",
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

## Testes

```bash
make check
```

## Privacidade

Local e privado: o servidor escuta só em 127.0.0.1:20200, sem rede externa, sem CDN, sem telemetria, só biblioteca padrão, zero dependências.

## Limites honestos

As notas são estimativas ponderadas transparentes das quatro entradas, não medições. Valores derivados são estimativas de planejamento; valide com dados reais e profissionais qualificados antes de agir.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
