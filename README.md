# Scraper de Baixo Recurso

Motor híbrido de extração e download, pensado para Termux e Linux de baixo consumo.

## Arquitetura

- **Go**: transporte HTTP, validação de destinos, sessões, parsing leve, playlists M3U e downloads.
- **Node.js**: processamento complementar de HTML/DOM e adaptadores que realmente precisem de JavaScript.
- **CLI + biblioteca Go + worker IPC**: interfaces sobre o mesmo núcleo.

O worker Node é obrigatório na instalação completa, mas operações que não precisam dele continuam no caminho Go para evitar custo desnecessário. Scripts remotos não são executados automaticamente: DOM não é navegador e `node:vm` não é uma sandbox de segurança.

## Requisitos

- Go 1.24+
- Node.js 22+
- npm

## Desenvolvimento

```sh
go test ./...
npm --prefix node ci
npm --prefix node test
go run ./cmd/scraper version
go run ./cmd/scraper extract https://example.com
go run ./cmd/scraper playlist https://example.com/list.m3u
```

## CLI inicial

- `extract URL`: título, descrição, canonical e links de mídia encontrados no HTML.
- `images URL`: imagens referenciadas no HTML.
- `playlist URL`: interpreta M3U/M3U8 textual.
- `download URL -o FILE`: baixa um recurso HTTP(S) público, com limites e validação.
- `version`: versão do executável e estado básico do worker Node.

## Segurança e limites

O núcleo rejeita esquemas diferentes de HTTP(S), loopback, IPs privados/link-local e redirecionamentos para esses destinos. Isso é uma proteção inicial contra SSRF, não uma garantia para ambientes de rede complexos. Respeite autenticação, direitos autorais, termos e limites das fontes. Não use o motor para contornar controles de acesso.

## Plataformas

A CI valida Go em Android/Termux (armv7 e arm64) e Linux (armv7, arm64 e amd64). O runtime Node é instalado separadamente para a arquitetura do sistema.
