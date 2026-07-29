# Planejamento de Sprints

> Índice central da evolução do projeto em sprints. As specs continuam em `docs/features/`, `decision-log.md` e `implementation-sequence.md` ficam no lugar (fora de qualquer sprint, como índices cross-sprint), e só as specs de feature/change/fix passam a viver dentro de `sprints/sprint-<NN>-<slug>/`.

## Fluxo de evolução de cada item

Mesmo ciclo de 5 fases já descrito em [`../../reference/01-GUIA-METODOLOGIA-SDD.md`](../../reference/01-GUIA-METODOLOGIA-SDD.md):

```
1. DESCOBERTA  →  2. ESPECIFICAÇÃO  →  3. PLANEJAMENTO  →  4. IMPLEMENTAÇÃO  →  5. EVOLUÇÃO
    ↑                                                                              │
    └──────────────────────────── regra nova / mudança de regra ───────────────────┘
```

O que muda com a adoção de sprints não é o ciclo em si — é só o **agrupamento** das specs por lote de trabalho, para ficar claro o que estava em andamento em cada momento, sem precisar inferir isso a partir de datas soltas em cada arquivo.

## Estrutura de uma sprint

```
docs/features/
├── decision-log.md              ← fica aqui, fora de qualquer sprint (cross-sprint, append-only)
├── implementation-sequence.md   ← fica aqui, fora de qualquer sprint (ordem de dependência cross-sprint)
└── sprints/
    ├── 00-SPRINTS.md            ← este arquivo (índice central)
    └── sprint-<NN>-<slug>/
        ├── 00-PLANEJAMENTO.md   ← escopo da sprint, tabela de itens e status
        ├── features/<item>.md   ← comportamento novo
        ├── changes/<item>.md    ← alteração de comportamento existente
        ├── fix/<item>.md        ← correção de bug
        └── referencias/         ← opcional: documentos de apoio que não são spec de feature em si
```

`features/`, `changes/` e `fix/` usam o mesmo template ([`../../reference/02-feature-spec.template.md`](../../reference/02-feature-spec.template.md)) — a pasta indica o tipo, não o formato do documento.

## O que delimita uma sprint

Por lote de trabalho (ad hoc), não por calendário. Uma sprint nova é criada quando um novo conjunto de itens relacionados começa. Não há duração fixa nem data de fechamento obrigatória — uma sprint fecha quando todos os itens dela chegam a `✅ Implementada` ou `🚫 Cancelada`.

## Gestão de status

| Marcador | Significado |
|---|---|
| 🔶 Planejada | Spec escrita, aguardando início da implementação |
| 🟡 Em implementação | Código em andamento |
| ✅ Implementada | Código + verificação concluídos |
| 🚫 Cancelada | Descontinuada antes de implementar |
| ⏸️ Adiada | Especificada, mas explicitamente postergada |

## Sprints

| Sprint | Escopo | Status | Link |
|---|---|---|---|
| sprint-00-exemplo | Módulo `item` de exemplo, entregue já com o scaffold do projeto base — demonstra o padrão completo `entity → repository → service → handler → routes → service_test` + Bruno | ✅ Implementada | [sprint-00-exemplo/00-PLANEJAMENTO.md](sprint-00-exemplo/00-PLANEJAMENTO.md) |

---
Para criar uma sprint nova: duplicar a estrutura acima com o próximo número (`sprint-NN-<slug-curto-do-escopo>`), preencher `00-PLANEJAMENTO.md` e acrescentar uma linha nesta tabela.
