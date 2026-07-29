# 📚 Documentação - FrontBase

Bem-vindo à documentação completa do FrontBase! Este diretório contém todos os documentos necessários para desenvolver, manter e contribuir com o projeto.

## 📖 Documentos Disponíveis

### 🚀 Para Começar

- **[../README.md](../README.md)**: Overview do projeto e quick start
- **[DEVELOPER_GUIDE.md](./DEVELOPER_GUIDE.md)**: Guia completo do desenvolvedor ⭐

### 🏗️ Arquitetura e Estrutura

- **[ARCHITECTURE.md](./ARCHITECTURE.md)**: Arquitetura técnica do projeto
- **[API_STRUCTURE.md](./API_STRUCTURE.md)**: Estrutura da API e integração
- **[sdd/](./sdd/)**: Plano de transformação em base whitelabel (SDD) e contrato de integração com o iam-service

### 🎨 Design e UI

- **[STYLE_GUIDE.md](./STYLE_GUIDE.md)**: Guia de estilo e componentes UI

### 🤝 Contribuição

- **[CONTRIBUTING.md](./CONTRIBUTING.md)**: Como contribuir com o projeto
- **[CHANGELOG.md](./CHANGELOG.md)**: Histórico de mudanças

---

## 📑 Guia de Navegação

### Se você é novo no projeto...

1. Leia o [README principal](../README.md) para entender o projeto
2. Configure seu ambiente seguindo o [DEVELOPER_GUIDE.md](./DEVELOPER_GUIDE.md)
3. Familiarize-se com a [ARCHITECTURE.md](./ARCHITECTURE.md)
4. Consulte o [STYLE_GUIDE.md](./STYLE_GUIDE.md) ao desenvolver UI

### Se você vai contribuir código...

1. Leia o [CONTRIBUTING.md](./CONTRIBUTING.md) primeiro
2. Siga os padrões do [DEVELOPER_GUIDE.md](./DEVELOPER_GUIDE.md)
3. Consulte [API_STRUCTURE.md](./API_STRUCTURE.md) para integrações
4. Use o [STYLE_GUIDE.md](./STYLE_GUIDE.md) para componentes

### Se você está resolvendo problemas...

1. Veja a seção de Troubleshooting no [DEVELOPER_GUIDE.md](./DEVELOPER_GUIDE.md)
2. Consulte a [ARCHITECTURE.md](./ARCHITECTURE.md) para entender fluxos
3. Verifique o [CHANGELOG.md](./CHANGELOG.md) para mudanças recentes

---

## 🎯 Documentos por Persona

### Desenvolvedor Frontend

**Documentos essenciais**:
- [DEVELOPER_GUIDE.md](./DEVELOPER_GUIDE.md) - Setup e padrões
- [STYLE_GUIDE.md](./STYLE_GUIDE.md) - Componentes e UI
- [API_STRUCTURE.md](./API_STRUCTURE.md) - Como integrar com API

**Seções importantes**:
- Estrutura de Componentes
- Hooks customizados
- Formulários com validação
- Estilização com Tailwind

### Desenvolvedor Backend

**Documentos essenciais**:
- [API_STRUCTURE.md](./API_STRUCTURE.md) - Estrutura esperada
- [ARCHITECTURE.md](./ARCHITECTURE.md) - Fluxos de dados

**Seções importantes**:
- Autenticação JWT
- Fluxo de seleção de empresa (context-switch)
- Estrutura de respostas
- Validação de dados

### Tech Lead / Arquiteto

**Documentos essenciais**:
- [ARCHITECTURE.md](./ARCHITECTURE.md) - Decisões arquiteturais
- [DEVELOPER_GUIDE.md](./DEVELOPER_GUIDE.md) - Stack completa

**Seções importantes**:
- Camadas da aplicação
- Gerenciamento de estado
- Performance e otimizações
- Decisões técnicas

### Designer UI/UX

**Documentos essenciais**:
- [STYLE_GUIDE.md](./STYLE_GUIDE.md) - Sistema de design completo

**Seções importantes**:
- Cores e tipografia
- Componentes disponíveis
- Padrões de interface
- Responsividade

### QA / Tester

**Documentos essenciais**:
- [DEVELOPER_GUIDE.md](./DEVELOPER_GUIDE.md) - Setup de teste
- [CONTRIBUTING.md](./CONTRIBUTING.md) - Padrões de qualidade

**Seções importantes**:
- Como rodar testes
- Estrutura de testes
- Casos de teste

---

## 📊 Visão Geral da Documentação

```
docs/
├── README.md              # Este arquivo (índice)
│
├── DEVELOPER_GUIDE.md     # Guia completo do desenvolvedor
│   ├── Visão Geral
│   ├── Stack Tecnológica
│   ├── Estrutura do Projeto
│   ├── Configuração do Ambiente
│   ├── Padrões de Desenvolvimento
│   ├── Arquitetura e Fluxos
│   ├── Autenticação e Autorização
│   ├── Integração com API
│   ├── Componentes e UI
│   ├── Testes
│   ├── Build e Deploy
│   ├── Convenções e Boas Práticas
│   └── Troubleshooting
│
├── ARCHITECTURE.md        # Arquitetura técnica
│   ├── Visão Geral
│   ├── Arquitetura de Alto Nível
│   ├── Camadas da Aplicação
│   ├── Fluxo de Dados
│   ├── Gerenciamento de Estado
│   ├── Autenticação e Segurança
│   ├── Performance e Otimizações
│   └── Decisões Arquiteturais
│
├── API_STRUCTURE.md       # Estrutura da API
│   ├── Estrutura de Arquivos
│   ├── Autenticação JWT
│   ├── Chamadas de API
│   └── Exemplos práticos
│
├── STYLE_GUIDE.md         # Guia de estilo e componentes
│   ├── Sistema de Design
│   ├── Cores
│   ├── Tipografia
│   ├── Espaçamento
│   ├── Componentes
│   ├── Padrões de Interface
│   ├── Responsividade
│   ├── Acessibilidade
│   ├── Animações
│   └── Ícones
│
├── CONTRIBUTING.md        # Como contribuir
│   ├── Código de Conduta
│   ├── Como Contribuir
│   ├── Processo de Development
│   ├── Padrões de Código
│   ├── Pull Request Process
│   ├── Reportando Bugs
│   └── Sugerindo Melhorias
│
└── CHANGELOG.md          # Histórico de mudanças
    ├── Versões
    └── Mudanças por versão
```

---

## 🔍 Busca Rápida

### Precisa encontrar...

**Como fazer autenticação?**
→ [DEVELOPER_GUIDE.md](./DEVELOPER_GUIDE.md#autenticação-e-autorização)

**Como criar um componente?**
→ [STYLE_GUIDE.md](./STYLE_GUIDE.md#componentes)

**Como fazer uma chamada de API?**
→ [API_STRUCTURE.md](./API_STRUCTURE.md#chamadas-de-api)

**Como funciona o cache?**
→ [ARCHITECTURE.md](./ARCHITECTURE.md#gerenciamento-de-estado)

**Qual o contrato exato com o iam-service?**
→ [sdd/03-INTEGRACAO-IAM-SERVICE.md](./sdd/03-INTEGRACAO-IAM-SERVICE.md)

**Como contribuir?**
→ [CONTRIBUTING.md](./CONTRIBUTING.md)

**Quais tecnologias são usadas?**
→ [DEVELOPER_GUIDE.md](./DEVELOPER_GUIDE.md#stack-tecnológica)

**Como rodar testes?**
→ [DEVELOPER_GUIDE.md](./DEVELOPER_GUIDE.md#testes)

**Quais cores usar?**
→ [STYLE_GUIDE.md](./STYLE_GUIDE.md#cores)

**Como fazer deploy?**
→ [DEVELOPER_GUIDE.md](./DEVELOPER_GUIDE.md#build-e-deploy)

---

## 📝 Mantendo a Documentação

### Quando atualizar?

- ✅ Ao adicionar nova funcionalidade
- ✅ Ao mudar arquitetura ou padrões
- ✅ Ao descobrir soluções para problemas comuns
- ✅ Ao adicionar novas dependências
- ✅ Ao mudar processo de desenvolvimento

### Como atualizar?

1. Identifique o documento relevante
2. Faça as alterações necessárias
3. Atualize a data de "Última atualização"
4. Adicione entrada no [CHANGELOG.md](./CHANGELOG.md) se relevante
5. Crie Pull Request com label `documentation`

### Checklist de Qualidade

- [ ] Informação está correta e atualizada
- [ ] Exemplos de código funcionam
- [ ] Links internos funcionam
- [ ] Formatação markdown correta
- [ ] Sem typos ou erros gramaticais
- [ ] Linguagem clara e objetiva

---

## 💡 Dicas

### Para Leitores

- 📱 Use o índice para navegar rapidamente
- 🔗 Siga os links entre documentos
- 💾 Baixe os docs para leitura offline
- 🔍 Use Ctrl+F para buscar termos
- ⭐ Marque páginas importantes

### Para Contribuidores

- ✍️ Escreva para iniciantes
- 📸 Adicione diagramas quando possível
- 💡 Inclua exemplos práticos
- ⚠️ Destaque pontos importantes
- 🔄 Mantenha consistência de formato

---

## 🆘 Precisa de Ajuda?

Se você não encontrou o que procurava na documentação:

1. 🔍 Tente a busca no repositório
2. 📖 Consulte documentação das bibliotecas
3. 🐛 Abra uma issue descrevendo o que procura
4. 💬 Entre em contato com a equipe

---

## 📚 Documentação Externa

Links úteis para documentação oficial:

- [React](https://react.dev/)
- [TypeScript](https://www.typescriptlang.org/docs/)
- [Vite](https://vitejs.dev/)
- [TanStack Query](https://tanstack.com/query/latest)
- [shadcn/ui](https://ui.shadcn.com/)
- [Tailwind CSS](https://tailwindcss.com/)
- [React Hook Form](https://react-hook-form.com/)
- [Zod](https://zod.dev/)

---

## ✨ Contribua com a Documentação

A documentação é tão importante quanto o código! Se você encontrou:

- ❌ Informações incorretas
- 📝 Seções confusas
- 🔗 Links quebrados
- 💡 Oportunidades de melhoria

Por favor, abra um Pull Request ou Issue!

---

**Última atualização**: Julho 2026

---

**🎉 Obrigado por usar nossa documentação!**
