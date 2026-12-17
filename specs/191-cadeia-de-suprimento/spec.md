# Spec 191 — Cadeia de suprimento: CI no `trilha new` e SBOM na release

**Feature Branch**: `191-cadeia-de-suprimento` | **Created**: 2026-12-17 | **Status**: Entregue (0.168.0)

- **Roadmap**: B5 em `specs/roadmap-mercado-2026-12.md`. **Versão**: 0.168.0

## Jornada e risco

Jornada: um time gera o app com `trilha new` e o publica no GitHub. Pior impacto: dependência
com vulnerabilidade conhecida em produção, ou uma Action de tag mutável rodando com token de
escrita. No framework: release sem como o consumidor conferir de que módulos ela é feita.

## O que muda

1. **Scaffold** (`internal/scaffold/templates/base/github/`, gravado em `.github/`): `ci.yml`
   com `permissions: contents: read`, checkout sem credenciais, Actions por SHA (os mesmos do
   CI do framework: `actions/checkout` v7.0.1, `actions/setup-go` v7.0.0), `go mod verify`,
   `go vet`, `go test`, `trilha gen --check` (a versão do `go.mod`, sem dependência nova) e
   `govulncheck@v1.1.4`; `dependabot.yml` com `gomod` e `github-actions`. O Go do CI é
   `stable` (a stdlib que o govulncheck julga é a corrigida); o piso `go 1.22` do app não muda.
   `trilha check` não entra: ele repete `vet` e `test`, e exige `TRILHA_SECRET`.
2. **Release**: `scripts/sbom.sh` roda `go mod verify` em cada módulo e `scripts/sbom` (Go,
   biblioteca padrão) escreve um CycloneDX 1.5 por módulo, determinístico; `release.sh` gera
   antes do push e anexa depois de criar a release.
3. **Tag assinada**: só com `user.signingkey` já configurada. **Nesta máquina não está**
   (`git config user.signingkey` vazio): a tag segue anotada. **Pendência do dono**: gerar/
   configurar a chave de assinatura e, no GitHub, cadastrá-la para o selo "Verified".
4. **SECURITY.md**: já tem o prazo de 72 horas para a resposta inicial; nada a acrescentar.

## Fora de escopo

Atestado de procedência (SLSA/`gh attestation`) e grafo de dependências no SBOM (`go mod graph`):
o primeiro depende do workflow do GitHub, o segundo não é pedido ainda.

## Constitution Check

| Princípio | Como respeita |
|---|---|
| II — zero dependências | `scripts/sbom` só usa a stdlib; o workflow do app roda `go run` do módulo já requerido; `TestNoExternalDeps` verde |
| VI — testes | `TestWriteShipsSupplyChainCIAndDependabot` (falhou antes), `TestReleaseVerificaEAnexaOSBOM`, `TestReleaseAssinaATagSoComChaveConfigurada`, `scripts/sbom` (4 casos), e2e do `new` |
| VII — segurança por padrão | token mínimo, SHA, sem `persist-credentials` |

## Segurança e privacidade

- Fronteira: Actions de terceiros e módulos baixados → CI do app e release. OWASP Top 10:2025 A03;
  SSDF PS.1, PW.4, PS.3; ASVS 5.0 V15 (configuração e dependências).
- O SBOM lista caminhos e versões públicas dos módulos; nenhum dado de usuário.
- Exceção registrada: o `ci.yml` gerado não roda o app na versão-piso (1.22); o `go test` do
  piso é do CI do próprio app, se ele quiser.

## Tarefas

- [x] T001 Teste do scaffold que falha (CI e Dependabot ausentes)
- [x] T002 Templates e gravação em `.github/`
- [x] T003 `scripts/sbom` + testes; `scripts/sbom.sh`
- [x] T004 `release.sh`: verify, SBOM, upload, tag assinada condicional + testes
- [x] T005 Docs en/pt (`reference/cli`), `CHANGELOG.md`, `version`, `ROADMAP.md`
- [x] T006 `make test`, `make security`, release 0.168.0

## Evidências

Números da suíte no relatório da release.

| Nível | Comando | Passaram | Falharam | Pularam |
|---|---|---|---|---|
| Unidade + integração + e2e da CLI | `make test` (`go test -json`, inclui subtestes) | 1666 | 0 | 2 |
| Segurança | `make security` (no `release.sh`) | verde | 0 | — |
