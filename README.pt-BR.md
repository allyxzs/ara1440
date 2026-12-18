# ARA 1440 — Supernova Watch

[English](README.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Registro de observação de supernovas e transientes com análise da forma da curva de luz.

A interface web é totalmente trilíngue (EN padrão, PT, ES), com seletor visível e preferência salva.

## O que faz

- Alimente um registro de observação em JSON (dia, magnitude, banda); receba magnitude/dia de pico e taxas de subida e queda por mínimos quadrados.
- Heurística de forma: ainda subindo, queda rápida, queda moderada, platô ou rebrilho.
- Interface com gráfico de pico da curva de luz, registro JSON editável e tabela de observações.

![print](assets/print.png)

## Demo (determinística, offline)

```console
$ ./bin/ara1440 demo
Supernova Watch — demo (2026-12-18)
  SN 2026demo (fictional): 13 points over 60 days
  peak 13.2 mag at day 12 · rise -0.479 mag/day · decline 0.093 mag/day
  shape: fast-declining · latest 17.6 mag
```

## Gráfico gerado pelo próprio código

![grafico](assets/grafico.svg)

## Como rodar

Go 1.22+, standard library only. O lançador compila o binário na primeira execução.

```console
./bin/ara1440 demo
./bin/ara1440 log exemplo/registro.json
./bin/ara1440 grafico assets/grafico.svg
./bin/ara1440 serve        # http://127.0.0.1:14400
make check
```

## API local

| Route | Description |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1440","porta":14400}` |
| `GET /api/demo` | registro fictício da demo + relatório |
| `POST /api/analyze` | `{name, observations:[{day,mag,band}]}` → relatório |

## Testes

A cobertura trilíngue é testada: a página servida traz os dicionários EN/PT/ES com as mesmas chaves, e os três READMEs existem e se linkam.

```console
make check
```

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:14400`, sem rede externa, sem CDN, sem telemetria, só biblioteca padrão, zero dependências.

## Limites honestos

- A classe de forma é uma heurística da curva de luz, não uma classificação espectroscópica.
- Reporte transientes candidatos aos levantamentos oficiais (ex.: TNS); esta ferramenta não envia nada.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
