# Prompts para IA, por fase do SDD

> Referenciado por [01-GUIA-METODOLOGIA-SDD.md](01-GUIA-METODOLOGIA-SDD.md) § "Boas práticas de consumo de tokens". Cada prompt abaixo é um ponto de partida — copie, preencha os `<placeholders>` e ajuste. O objetivo de cada template é dois: (1) já entrar pedindo à IA o comportamento certo da fase (perguntar vs. assumir, escopo, saída esperada) e (2) **carregar o mínimo de contexto necessário**, para não gastar tokens relendo documentos que não mudam por tarefa.

Contexto técnico geral (stack, estrutura de pastas, convenção de erros) já está em [CLAUDE.md](../../CLAUDE.md) e é carregado automaticamente — nenhum destes prompts precisa repeti-lo.

---

## 1 — Descoberta

Objetivo: entender a regra de negócio antes de pensar em tabela/endpoint. Saída: `module-spec.md` ou `feature-spec.md` com seções `🔶 A DEFINIR` onde falta decisão.

**Contexto a carregar**: nenhum documento de outro módulo. Só o que já existe (se houver) da própria feature/módulo.

```
Vamos iniciar a Fase 1 (Descoberta) do SDD para <nome da feature/módulo>.

Contexto: <1-2 frases do porquê isso está sendo pedido agora>.

Conduza a entrevista de descoberta usando as perguntas-guia de
01-GUIA-METODOLOGIA-SDD.md § "Perguntas-guia por fase" (atores, entidades,
fluxo de estados vs. CRUD simples, multi-tenancy, permissões, integração com
outros módulos). Não presuma nenhuma regra de negócio — se eu não responder
uma pergunta, marque como 🔶 A DEFINIR e siga em frente, não bloqueie.

Não escreva código nesta fase. Antes de escrever, confira
docs/features/sprints/00-SPRINTS.md para saber qual sprint está em andamento
(ou se uma sprint nova precisa ser aberta). Saída esperada: um rascunho de
docs/features/sprints/<sprint-atual>/features/<feature>.md (ou module-spec,
se for módulo novo) com o que já ficou claro em ✅ CONFIRMADO e o resto em
🔶 A DEFINIR.
```

---

## 2 — Especificação

Objetivo: transformar as respostas da Fase 1 em spec completa o suficiente para planejar. Saída: spec com regras, contrato de API e erros preenchidos.

**Contexto a carregar**: a spec/rascunho gerado na Fase 1. Specs de outras features só se esta depende explicitamente delas.

```
Vamos avançar docs/features/sprints/<sprint-atual>/features/<feature>.md da Fase 1 para a Fase 2
(Especificação) do SDD.

Preencha: entidades/campos, regras de negócio, contrato de request/response,
casos de erro (com prefixo <PREFIXO_>_xxx, conferindo o próximo código livre
em common/err_exceptions.go), critério de aceite.

Regra: nada de suposição silenciosa. Se assumir algo por convenção (ex:
mesma política já usada por outra feature deste módulo), marque
🟡 ASSUMIDO (confirmar) e me avise no resumo da resposta. Se depender de uma
decisão que eu ainda não dei, marque 🔶 A DEFINIR e pare para perguntar antes
de prosseguir com essa seção específica.

Não escreva código nesta fase.
```

---

## 3 — Planejamento técnico

Objetivo: traduzir a spec de negócio para a arquitetura técnica do projeto (structs, endpoints, permissões, erros). Saída: plano curto de arquivos a criar/alterar.

**Contexto a carregar**: a spec da feature (Fase 2 concluída). `CLAUDE.md` já cobre o padrão técnico — não é necessário carregar `GO_API_CONTEXT.md` inteiro à parte.

```
docs/features/sprints/<sprint-atual>/features/<feature>.md está com a Fase 2 concluída. Vamos para a Fase 3
(Planejamento técnico).

Mapeie a spec para o padrão técnico do projeto (ver CLAUDE.md): módulo
tenant-scoped ou global, endpoint(s) e verbo HTTP, permissões exigidas
(<modulo>:<ação>, se houver), lista de erros com código sequencial a partir
do próximo livre no prefixo <PREFIXO_>, e se a feature é nova ou se reaproveita
um pacote app/<modulo> já existente.

Saída esperada: uma lista curta de arquivos a criar/alterar (não o código
ainda) + confirmação de qual repository/pattern está sendo reaproveitado.
Se algo no planejamento expuser uma lacuna que a Fase 2 não cobriu, pare e
volte para a Fase 2 antes de seguir.
```

---

## 4 — Implementação

Objetivo: código. Saída: `entity → repository → service → handler → routes → service_test`, Bruno, docs de status atualizados.

**Contexto a carregar**: a spec da feature + o plano da Fase 3 (se foi gerado em mensagem separada, referenciar, não colar de novo).

```
Implemente docs/features/sprints/<sprint-atual>/features/<feature>.md (Fase 4) seguindo o plano da Fase 3.

Escopo: só esta feature — não refatore nem adicione abstração além do que a
spec pede. Reaproveite o pacote app/<modulo> e o Repository já existentes
quando a spec indicar reaproveitamento.

Checklist de saída:
- entity.go → repository.go → service.go → handler.go → routes.go
- service_test.go cobrindo ≥90% de service.go (mock de Repository em memória,
  mesmo padrão de app/item/service_test.go)
- artefato(s) Bruno em bruno/<modulo>/ (happy path + principais erros)
- se o módulo ainda não estiver registrado: RegisterRoutes em
  internal/server/router.go
- atualizar "Status de implementação" na spec e a nota de estado em
  implementation-sequence.md

Se encontrar qualquer regra de negócio não coberta pela spec, pare e
pergunte — não assuma.
```

---

## 5 — Evolução

Objetivo: absorver uma regra que mudou ou foi descoberta depois que a feature já tem código, sem reescrever tudo. Saída: decision-log atualizado, diff de impacto, alteração isolada.

**Contexto a carregar**: a spec da feature afetada + `decision-log.md` (só as entradas relacionadas, não o arquivo inteiro se ele já estiver grande — peça a seção).

```
A regra <descreva a mudança> mudou/foi descoberta em docs/features/sprints/<sprint-atual>/features/<feature>.md,
que já tem código implementado.

Siga a Fase 5 (Evolução) do SDD:
1. Antes de tocar em código ou spec, registre uma entrada em
   docs/features/decision-log.md (formato D-<N>: Contexto/Decisão/Impacto/
   Reverte-altera se aplicável).
2. Atualize só a seção afetada da spec (não reescreva o documento inteiro),
   movendo o status conforme o que mudou.
3. Antes de implementar, me dê um diff de impacto: quais arquivos de código,
   testes e specs de outros módulos são afetados por essa mudança.
4. Implemente a mudança isoladamente — não aproveite para refatorar partes
   não relacionadas.

Se a mudança for grande o suficiente para parecer uma feature nova, pare e
sugira tratá-la como tal (voltar à Fase 1) em vez de forçar como evolução.
```

---

## Nota de uso

Estes prompts assumem que `CLAUDE.md` (raiz do repo) já está carregado automaticamente — não repita nele o que já está lá. Se uma sessão for cobrir várias fases em sequência (ex: Descoberta → Especificação no mesmo dia), não é necessário recolar o prompt inteiro da fase anterior — basta "avance para a Fase N" referenciando o documento já em progresso.
