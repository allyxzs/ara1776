# ARA 1776 — Laboratório de Remo Erg

[English](README.md) · **Português** · [Español](README.es.md)

![ARA 1776 demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="ARA 1776 logo">

> Parciais, cadência e séries do ergômetro — medidos na sua máquina.

Local e privado: roda só em `127.0.0.1:17760`, apenas biblioteca padrão, zero dependências, sem telemetria, nada sai da sua máquina. A interface e esta documentação são trilíngues — inglês principal, com português e espanhol (seletor na página, preferência salva localmente).

## O que faz

- Parcial por 500 m, potência em watts (relação Concept2 W = 2,80·(500/parcial)³) e cadência por série.
- Totais de distância e tempo, parcial e potência médias ponderadas pela distância.
- Alertas de ritmo quando a última série cai ou a cadência sobe demais.

![ARA 1776 print](assets/print.png)

![ARA 1776 chart](assets/grafico.svg)

## Demo

```console
$ ./bin/ara1776 demo
ARA 1776 — Rowing Erg Lab (demo, fixed offline data)
total_distance: 6000 m
total_time: 23:14.0
avg_split: 1:56.2
avg_watts: 229 W
- Warm-up | 2:06.0 | 175 W | 20 spm
- Piece 1 | 1:49.5 | 267 W | 28 spm
- Piece 2 | 1:51.5 | 252 W | 29 spm
- Cool-down | 2:09.0 | 163 W | 19 spm
```

## Como rodar

```console
./bin/ara1776 serve
./bin/ara1776 analyze exemplo/pecas.json
./bin/ara1776 grafico assets/grafico.svg
```

Depois abra http://127.0.0.1:17760 — inglês por padrão, seletor EN/PT/ES no topo.

## API

`GET /api/health` → `{"ok":true,"agente":"ara1776","porta":17760}` · `GET /api/demo` → resultado da demo · `POST /api/analyze` com o JSON de `exemplo/pecas.json` → cartões, linhas e códigos de alerta.

## Testes

`make check` roda a suíte de testes (núcleo, API HTTP, dicionários trilíngues da página e links dos READMEs), confere `assets/grafico.svg` byte a byte contra o comando `grafico` e roda a demo e o comando principal no arquivo de exemplo.

## Privacidade

Sem contas, sem nuvem, sem requisições externas. Sua entrada fica na página/CLI nesta máquina; a única preferência salva é o idioma da interface em `localStorage`.

## Limites honestos

Parciais e watts usam a relação padrão do ergômetro e os tempos informados; fator de arrasto, calibração e velocidade na água diferem. Apenas orientação de treino — não é orientação médica; pare e procure um profissional se sentir dor ou tontura.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
