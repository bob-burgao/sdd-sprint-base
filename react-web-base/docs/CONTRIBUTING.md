# 🤝 Guia de Contribuição

Obrigado por seu interesse em contribuir com o FrontBase! Este documento fornece diretrizes para contribuir com o projeto.

## 📋 Índice

1. [Código de Conduta](#código-de-conduta)
2. [Como Contribuir](#como-contribuir)
3. [Processo de Development](#processo-de-development)
4. [Padrões de Código](#padrões-de-código)
5. [Pull Request Process](#pull-request-process)
6. [Reportando Bugs](#reportando-bugs)
7. [Sugerindo Melhorias](#sugerindo-melhorias)

## Código de Conduta

Este projeto segue um código de conduta profissional. Ao participar, você concorda em:

- Usar linguagem acolhedora e inclusiva
- Respeitar diferentes pontos de vista
- Aceitar críticas construtivas
- Focar no que é melhor para a comunidade
- Mostrar empatia com outros membros

## Como Contribuir

### Tipos de Contribuição

Você pode contribuir de várias formas:

- 🐛 **Reportar bugs**
- 💡 **Sugerir melhorias**
- 📝 **Melhorar documentação**
- 💻 **Implementar features**
- 🧪 **Adicionar testes**
- 🎨 **Melhorar UI/UX**

### Configuração Inicial

1. **Fork o repositório**

2. **Clone seu fork**
   ```bash
   git clone https://github.com/seu-usuario/frontbase.git
   cd frontbase
   ```

3. **Adicione o upstream**
   ```bash
   git remote add upstream https://github.com/passadocar/frontbase.git
   ```

4. **Instale dependências**
   ```bash
   npm install
   ```

5. **Crie uma branch**
   ```bash
   git checkout -b feature/minha-feature
   # ou
   git checkout -b fix/meu-fix
   ```

## Processo de Development

### 1. Mantenha seu fork atualizado

```bash
git checkout main
git pull upstream main
git push origin main
```

### 2. Desenvolva em uma branch

```bash
# Crie uma branch a partir da main
git checkout -b feature/nome-da-feature

# Faça suas alterações
# ...

# Commit suas mudanças
git add .
git commit -m "feat: adiciona nova funcionalidade"
```

### 3. Teste suas alterações

```bash
# Rode os testes
npm run test

# Verifique o lint
npm run lint

# Teste a build
npm run build

# Rode o projeto localmente
npm run dev
```

### 4. Push e Pull Request

```bash
# Push para seu fork
git push origin feature/nome-da-feature

# Abra um Pull Request no GitHub
```

## Padrões de Código

### Convenções de Nomenclatura

#### Arquivos
- Componentes: `PascalCase.tsx` → `UserProfile.tsx`
- Hooks: `useCamelCase.ts` → `useUserData.ts`
- Utilities: `camelCase.ts` → `formatDate.ts`
- Types: `camelCase.ts` → `models.ts`

#### Código
- Componentes/Classes: `PascalCase`
- Funções/Variáveis: `camelCase`
- Constantes: `UPPER_SNAKE_CASE`
- Interfaces/Types: `PascalCase`

### TypeScript

```typescript
// ✅ BOM
interface UserProps {
  name: string;
  age: number;
  onUpdate: (user: User) => void;
}

export function UserCard({ name, age, onUpdate }: UserProps) {
  // ...
}

// ❌ EVITAR
export function UserCard(props: any) {
  // ...
}
```

### React

```typescript
// ✅ BOM - Function component com tipos
export function MyComponent({ title, onClose }: MyComponentProps) {
  const [isOpen, setIsOpen] = useState(false);
  
  return (
    <div onClick={onClose}>
      {title}
    </div>
  );
}

// ❌ EVITAR - Sem tipos, class component
export class MyComponent extends React.Component {
  render() {
    return <div>{this.props.title}</div>;
  }
}
```

### Imports

```typescript
// Organize imports nesta ordem:
// 1. React/bibliotecas externas
import { useState, useEffect } from 'react';
import { useQuery } from '@tanstack/react-query';

// 2. Imports internos (@/)
import { Button } from '@/components/ui/button';
import { useAuth } from '@/hooks/api/useAuth';

// 3. Imports relativos
import { LocalComponent } from './LocalComponent';
```

### Commits Semânticos

Use o padrão de commits semânticos:

```bash
feat: adiciona nova funcionalidade
fix: corrige bug específico
docs: atualiza documentação
style: formata código (sem mudança de lógica)
refactor: refatora código (sem mudança de comportamento)
test: adiciona ou atualiza testes
chore: atualiza dependências ou configurações
perf: melhora performance
ci: atualiza CI/CD
```

Exemplos:
```bash
feat: adiciona página de relatórios
fix: corrige validação de CPF no formulário
docs: atualiza guia de contribuição
refactor: reorganiza estrutura de componentes
test: adiciona testes para useClients hook
```

### Formatação

O projeto usa **Tailwind CSS** para estilização:

```tsx
// ✅ BOM - Classes organizadas e legíveis
<div className="
  flex items-center justify-between
  p-4 mb-2
  bg-white rounded-lg shadow
  hover:shadow-lg transition-shadow
  md:p-6 lg:p-8
">

// ❌ EVITAR - Classes desorganizadas
<div className="p-4 bg-white flex rounded-lg shadow items-center mb-2 hover:shadow-lg justify-between md:p-6 transition-shadow lg:p-8">
```

## Pull Request Process

### Antes de Submeter

- [ ] Código segue os padrões do projeto
- [ ] Testes estão passando (`npm run test`)
- [ ] Lint está limpo (`npm run lint`)
- [ ] Build funciona (`npm run build`)
- [ ] Documentação atualizada (se necessário)
- [ ] Commit messages são semânticos
- [ ] Branch está atualizada com main

### Template de PR

```markdown
## Descrição
Breve descrição do que foi feito

## Tipo de mudança
- [ ] Bug fix
- [ ] Nova feature
- [ ] Breaking change
- [ ] Documentação

## Checklist
- [ ] Código segue os padrões do projeto
- [ ] Self-review foi feito
- [ ] Comentários foram adicionados em código complexo
- [ ] Documentação foi atualizada
- [ ] Nenhum warning novo foi introduzido
- [ ] Testes foram adicionados/atualizados
- [ ] Testes passam localmente
- [ ] Build funciona

## Screenshots (se aplicável)
Cole screenshots aqui

## Notas adicionais
Qualquer informação extra relevante
```

### Review Process

1. **Automated checks**: CI/CD roda automaticamente
2. **Code review**: Pelo menos 1 aprovação necessária
3. **Testing**: Revisor testa localmente
4. **Merge**: Após aprovação, merge para main

## Reportando Bugs

### Template de Bug Report

```markdown
**Descrição do Bug**
Descrição clara e concisa do bug

**Para Reproduzir**
Passos para reproduzir:
1. Vá para '...'
2. Clique em '....'
3. Role até '....'
4. Veja o erro

**Comportamento Esperado**
Descrição do que deveria acontecer

**Screenshots**
Se aplicável, adicione screenshots

**Ambiente:**
 - OS: [e.g. macOS, Windows, Linux]
 - Browser: [e.g. Chrome, Safari, Firefox]
 - Versão: [e.g. 22]

**Contexto Adicional**
Qualquer outra informação relevante
```

### Onde Reportar

- GitHub Issues para bugs
- Marque com label `bug`
- Seja específico e detalhado

## Sugerindo Melhorias

### Template de Feature Request

```markdown
**Sua sugestão está relacionada a um problema?**
Descrição clara do problema. Ex: "Eu sempre fico frustrado quando..."

**Descreva a solução que você gostaria**
Descrição clara e concisa da solução proposta

**Descreva alternativas consideradas**
Outras soluções ou features que você pensou

**Contexto adicional**
Screenshots, mockups, ou informações extras
```

### Guidelines

- Verifique se já não existe uma issue similar
- Seja claro e específico
- Explique o "porquê" da sugestão
- Se possível, inclua mockups ou exemplos

## Revisão de Código

### O que procuramos

#### Funcionalidade
- ✅ Código faz o que deveria fazer
- ✅ Edge cases estão cobertos
- ✅ Não quebra funcionalidades existentes

#### Qualidade
- ✅ Código é limpo e legível
- ✅ Segue padrões do projeto
- ✅ Não há código duplicado
- ✅ Lógica complexa está comentada

#### Performance
- ✅ Não introduz problemas de performance
- ✅ Queries otimizadas
- ✅ Re-renders minimizados

#### Segurança
- ✅ Validação de inputs
- ✅ Sem exposição de dados sensíveis
- ✅ Autenticação/autorização adequadas

#### Testes
- ✅ Testes cobrem casos principais
- ✅ Testes são significativos
- ✅ Testes passam consistentemente

## Estrutura de Branches

```
main                    → Produção
├── develop            → Desenvolvimento
    ├── feature/xxx    → Nova funcionalidade
    ├── fix/xxx        → Correção de bug
    ├── refactor/xxx   → Refatoração
    └── docs/xxx       → Documentação
```

### Naming Convention

```bash
feature/nome-descritivo     # Nova feature
fix/descrição-do-bug        # Bug fix
refactor/area-refatorada    # Refatoração
docs/tipo-de-documento      # Documentação
test/area-testada          # Testes
chore/tipo-de-tarefa       # Tarefas gerais
```

## Questões?

- 📖 Consulte o [Developer Guide](./DEVELOPER_GUIDE.md)
- 🐛 Abra uma issue
- 💬 Entre em contato com a equipe

## Licença

Ao contribuir, você concorda que suas contribuições serão licenciadas sob a mesma licença do projeto.

---

**Obrigado por contribuir! 🎉**
