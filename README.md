<div align="center">
  <img src="web/logo.svg" width="94" alt="ARA 309 logo">
  <h1>ARA 309 · TrendLab</h1>
  <p><strong>Encontre o ritmo dos seus dados.</strong><br>Um laboratório interativo de séries temporais, feito em Go.</p>
  <p><img src="https://img.shields.io/badge/Go-1.22%2B-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.22+"> <img src="https://img.shields.io/badge/vers%C3%A3o-1.0.0-b6f279?style=for-the-badge" alt="versão 1.0.0"> <img src="https://img.shields.io/badge/licen%C3%A7a-MIT-6fd9ba?style=for-the-badge" alt="MIT"></p>
</div>

<p align="center"><img src="assets/preview.svg" alt="Prévia da interface ARA 309 TrendLab" width="100%"></p>

## Visão geral

O **TrendLab** transforma uma sequência de observações em uma leitura visual e matemática da tendência. ARA 309 ajusta uma regressão linear, estima valores futuros e calcula indicadores que ajudam a entender o comportamento da série.

<p align="center"><img src="assets/trendlab-demo.gif" alt="Demonstração animada da previsão no ARA 309" width="92%"></p>

## O que ele faz

| Recurso | Como ajuda |
| --- | --- |
| Regressão linear | Resume a direção e a intensidade média da tendência. |
| Previsão | Projeta até 60 períodos a partir da reta ajustada. |
| Média móvel | Suaviza oscilações locais usando uma janela configurável. |
| Indicadores | Apresenta média, R² e desvio padrão dos resíduos. |
| Importação CSV | Lê uma coluna `value`/`valor` ou a primeira coluna numérica. |
| API JSON | Permite integrar a análise a outros sistemas. |

## Inicie a experiência

Requisitos: Go 1.22 ou superior. Na pasta do projeto:

```bash
go run . -serve
```

Abra `http://localhost:8080`. A interface já carrega uma série demonstrativa; altere os números para explorar outros padrões.

### Análise de CSV pela linha de comando

```bash
go run . -csv dados.csv -periods 4
```

O resultado é impresso como JSON. CSVs podem ter cabeçalho; quando há uma coluna chamada `value` ou `valor`, ela é usada. Caso contrário, a primeira coluna numérica é selecionada.

## API

`POST /api/analyze` recebe uma lista ordenada de observações:

```json
{
  "values": [{"label":"1","value":18},{"label":"2","value":21},{"label":"3","value":19}],
  "periods": 3,
  "window": 2
}
```

A resposta inclui inclinação, intercepto, R², média, erro residual, previsões e médias móveis. `GET /api/health` informa a versão ativa.

## Matemática por trás da tela

Para observações indexadas por (x_i), a inclinação é calculada por mínimos quadrados:

$$\beta_1 = \frac{\sum_i (x_i-\bar{x})(y_i-\bar{y})}{\sum_i(x_i-\bar{x})^2}, \qquad \beta_0 = \bar{y}-\beta_1\bar{x}$$

A previsão no período seguinte usa \(\hat{y}(x)=\beta_0+\beta_1x\). O coeficiente \(R^2\) descreve o ajuste da reta aos dados observados; ele não garante que a tendência continuará. As previsões são estimativas e devem ser interpretadas com contexto.

## Estrutura

```text
ARA-309-TrendLab/
├── main.go              # Motor matemático, CLI e API HTTP
├── web/                 # Interface responsiva
└── assets/              # Prévia e demonstração do projeto
```

## Feito por

Projeto **ARA 309 TrendLab**, desenvolvido por [@allyxzs](https://github.com/allyxzs).

<div align="center"><sub>Matemática clara. Decisões melhores.</sub></div>
