# Guia de Metodologia — SDD (Spec-Driven Development)

## O que é SDD aqui

SDD (Spec-Driven Development) é um jeito de trabalhar em que **a especificação escrita é a fonte de verdade**, e o código é gerado/alterado a partir dela — não o contrário. A diferença para "documentação tradicional" é que a spec:

- é **viva**: começa incompleta e evolui a cada sessão de trabalho;
- é **o input principal para a IA**, não um artefato pós-fato;
- separa claramente o que é **regra de negócio confirmada** do que é **hipótese/pendência**;
- registra **decisões**, não só o estado final — para que uma IA (ou pessoa) entrando semanas depois entenda o "porquê", não só o "o quê".

Isso resolve o problema central deste projeto: **nem tudo está definido no dia 1**. As regras de negócio dos módulos do ERP vão sendo descobertas e refinadas ao longo de dias/semanas de conversa com stakeholders. O método abaixo assume isso como normal, não como exceção.

---

## O ciclo de vida em 5 fases

O desenvolvimento de um módulo (ou de uma feature dentro de um módulo) passa por estas fases. **Elas não são sequenciais e rígidas** — é comum voltar da fase 4 para a fase 1 quando uma regra nova aparece. O que importa é sempre saber **em qual fase cada pedaço da spec está**.

```
1. DESCOBERTA  →  2. ESPECIFICAÇÃO  →  3. PLANEJAMENTO  →  4. IMPLEMENTAÇÃO  →  5. EVOLUÇÃO
     ↑                                                                              │
     └──────────────────────────── regra nova / mudança de regra ───────────────────┘
```

### Fase 1 — Descoberta
Objetivo: entender o problema de negócio antes de pensar em tabelas ou endpoints.

- A IA deve **perguntar, não assumir**, sempre que uma regra de negócio não estiver escrita em nenhum documento do projeto.
- Perguntas típicas desta fase: quem são os atores, quais entidades existem, quais operações fazem sentido (CRUD? fluxo com estados? aprovação?), existe multi-tenancy, quais dados são sensíveis/auditáveis.
- Saída da fase: uma primeira versão do `module-spec.md` (template em `03-templates/01-module-spec.md`), com várias seções marcadas `🔶 A DEFINIR`. **Isso é um resultado válido**, não um bloqueio.

### Fase 2 — Especificação
Objetivo: transformar as respostas da fase 1 em uma spec estruturada e completa o suficiente para planejar.

- Preencher entidades, campos, regras de negócio conhecidas, permissões, casos de erro.
- Tudo que ainda não foi decidido continua `🔶 A DEFINIR` — **não preencher com suposição da IA sem sinalizar**.
- Se uma regra é assumida por conveniência (ex: "assumindo soft delete como no padrão"), marcar como `🟡 ASSUMIDO (confirmar)` e não `✅ CONFIRMADO`.
- Saída: `module-spec.md` + `data-model.md` (template `03-templates/03-data-model.md`) prontos para virar plano técnico.

### Fase 3 — Planejamento técnico
Objetivo: traduzir a spec de negócio para a arquitetura técnica padrão do projeto.

- Mapear entidades → structs Go, definir se é módulo tenant-scoped ou global, listar endpoints e permissões (`<modulo>:<ação>`), listar erros com prefixo do módulo.
- Base técnica sempre vem de `02-tech-stack/GO_API_CONTEXT.md` — **não reinventar padrão de pasta, erro, paginação ou autenticação por módulo**.
- Se o módulo tiver fases (MVP → incrementos), registrar em `04-roadmap.md`.
- Saída: plano de implementação claro (pode ser uma lista curta de arquivos a criar/alterar — ver checklist).

### Fase 4 — Implementação
Objetivo: código.

- Seguir o checklist `06-new-module-checklist.md`.
- Implementar em fatias pequenas e testáveis (ex: uma entidade por vez, não o módulo inteiro de uma vez) — favorece revisão e reduz retrabalho quando uma regra muda no meio do caminho.
- Testes unitários cobrindo ≥ 90% do código da service (ver `05-boas-praticas/boas-praticas-dev.md`).
- Artefatos Bruno para cada endpoint novo.

### Fase 5 — Evolução (incremento de regras)
Objetivo: absorver mudanças sem reescrever tudo.

Esta é a fase mais importante do método e a mais negligenciada em projetos tradicionais. Fluxo obrigatório quando uma regra muda ou uma nova é descoberta **depois** que já existe código:

1. **Não editar a spec em silêncio.** Adicionar uma entrada em `05-decision-log.md` explicando: o que mudou, por que, e o que ficou obsoleto.
2. Atualizar a seção correspondente em `module-spec.md` (ou `feature-spec.md` se for algo pontual), movendo o status de `🔶 A DEFINIR` → `✅ CONFIRMADO`, ou de `✅ CONFIRMADO` → `✅ CONFIRMADO (v2, ver decision-log #N)`.
3. Pedir à IA um **diff de impacto**: quais arquivos de código, testes e specs de outros módulos são afetados por essa mudança (ver prompt de Evolução em [04-prompts-para-ia.md](04-prompts-para-ia.md)).
4. Implementar a mudança isoladamente, sem aproveitar para refatorar outras partes não relacionadas (ver princípio de escopo em `05-boas-praticas/boas-praticas-dev.md`).

> Regra prática: se você está prestes a apagar uma seção inteira da spec para reescrevê-la do zero, pare — isso é sinal de que a decisão anterior não foi registrada. Registre-a no decision-log antes de sobrescrever.

---

## Como perguntar à IA (e como a IA deve perguntar)

### Convenção de status nas specs

Toda regra de negócio, campo ou comportamento em uma spec deve ter um destes marcadores:

| Marcador | Significado |
|---|---|
| `✅ CONFIRMADO` | Validado com stakeholder/dono do negócio |
| `🟡 ASSUMIDO (confirmar)` | A IA ou o dev assumiu por padrão/convenção, precisa validar |
| `🔶 A DEFINIR` | Conhecidamente pendente, sem suposição ainda |
| `🚫 FORA DE ESCOPO` | Discutido e explicitamente adiado para fase futura |

### Regra para a IA nunca inventar regra de negócio

Quando a IA encontrar um `🔶 A DEFINIR` que é necessário para a tarefa atual, ela deve **parar e perguntar** (usar a ferramenta de pergunta ao usuário, ou deixar claro em texto), em vez de assumir silenciosamente. Suposições técnicas de baixo risco (ex: nome de variável, ordenação de import) não precisam de pergunta — apenas regra de negócio, contrato de API, ou modelo de dados.

### Perguntas-guia por fase (usar como checklist de entrevista)

**Descoberta:**
- Quem usa esta funcionalidade e com que frequência?
- Existe um fluxo de estados (ex: pendente → aprovado → concluído) ou é CRUD simples?
- Quais campos são obrigatórios vs. opcionais? Algum tem regra de unicidade?
- Isso precisa ser isolado por empresa (tenant) ou é dado global do sistema?
- Quem pode criar/ler/editar/excluir? Existe hierarquia de permissão (ex: admin da empresa vs. usuário comum)?
- Existe integração com outro módulo já existente (ex: IAM para permissões, Audit para rastreabilidade)?

**Especificação:**
- Esse campo aceita valores nulos? Tem valor default?
- O que acontece ao excluir um registro que tem dependentes (cascata, bloqueio, soft delete)?
- Existe paginação/filtro esperado na listagem? Quais campos são filtráveis?
- Quais erros de negócio (não técnicos) essa operação pode gerar?

**Evolução:**
- Essa mudança quebra contrato de API existente (breaking change)?
- Precisa de migração de dados nos registros já existentes?
- Outros módulos dependem do comportamento atual?

---

## Boas práticas de consumo de tokens

- **Carregue só o que a tarefa precisa.** Para implementar um módulo, o contexto normalmente é: `GO_API_CONTEXT.md` + a spec do módulo específico. Não é necessário carregar specs de outros módulos nem o guia de metodologia inteiro em toda tarefa.
- **Specs pequenas e por módulo**, nunca um documento monolítico único com todos os módulos do ERP.
- **Decision log é append-only e curto por entrada** (5-10 linhas) — não é ata de reunião.
- **Evite pedir à IA para "reler tudo" a cada iteração.** Referencie apenas a seção específica que mudou.
- **Prefira diffs a reescritas.** Ao evoluir uma spec ou código, peça a alteração pontual, não a regeração do arquivo inteiro.
- Mais detalhes de boas práticas de código (não só de spec) em [05-boas-praticas/boas-praticas-dev.md](05-boas-praticas/boas-praticas-dev.md).

---

## Papéis neste método

- **Você (dono do produto/negócio)**: responde às perguntas de descoberta, valida regras marcadas `🔶 A DEFINIR` ou `🟡 ASSUMIDO`, aprova specs antes da implementação.
- **IA**: conduz a entrevista de descoberta, escreve/atualiza specs a partir das respostas, propõe plano técnico, implementa seguindo o padrão de `02-tech-stack/`, mantém o decision-log atualizado.
- **Specs**: são o contrato entre os dois. Código sem spec correspondente (mesmo que mínima) é dívida técnica de documentação, não só de código.
