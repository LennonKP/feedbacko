# Evolução do Feedbacko: times, planos e revisão

Documento de planejamento na branch `codex/teams-plans-review-workflow`.
Registro da proposta original. A implementação e suas limitações atuais estão em [TEAMS_OPERATIONS.md](TEAMS_OPERATIONS.md).
Os nomes, limites comerciais e escolhas marcadas como proposta ainda podem mudar.

## Atualização de direção — 08/11/2026

Decisão para o lançamento inicial: não aplicar cotas comerciais de times, participantes, entregas ou armazenamento. Um plano ativo continua permitindo criar times; convidados continuam gratuitos. As hipóteses de limites e cobrança por colaboradores abaixo ficam como histórico, não como requisitos de implementação. Decisão comercial posterior: plano único de R$ 50/mês com checkout recorrente Mercado Pago, documentado em [MERCADOPAGO.md](MERCADOPAGO.md). Serviço de e-mail de produção ainda precisa ser escolhido e configurado.

## 1. Direção confirmada

- Uma pessoa com plano pode criar times e convidar outras pessoas.
- Uma pessoa pode participar de vários times, inclusive de donos diferentes.
- Convidados podem criar uma conta sem plano e participar dos times recebidos.
- Um time pode representar a colaboração com um único cliente, mesmo com apenas uma pessoa do lado do cliente.
- Após entrar, a pessoa encontra seus times e, se tiver direito pelo plano, pode criar outro.
- Convites chegam por e-mail com apresentação cuidada e cadastro simplificado; contas existentes entram para aceitar.
- A situação de aprovação deve ser derivada do histórico de decisões e da política aplicável, permitindo mudanças posteriores sem apagar decisões anteriores.

## 2. Vocabulário proposto

Este glossário descreve a evolução. O `CONTEXT.md` na raiz continua descrevendo o produto atual até a implementação e validação do novo modelo.

**Time**: espaço de colaboração que reúne membros, entregas e suas regras de acesso. Pode representar uma relação com um cliente ou uma equipe que trabalha em conjunto.

**Dono**: pessoa responsável pelo time, cujo plano sustenta sua operação. Ser dono é diferente de ser o autor original do time.

**Membro**: vínculo de uma pessoa com um time, com permissões próprias naquele espaço. Ter uma conta não concede participação em nenhum time automaticamente.

**Convite**: oferta de participação em um time para um endereço de e-mail, com papel definido. Só cria uma participação depois de aceito pela identidade correspondente.

**Plano**: oferta que define recursos e limites disponíveis para contratar.

**Assinatura**: vínculo de uma pessoa com um plano e sua vigência comercial. Participar como convidado não exige assinatura própria.

**Entrega**: conjunto de peças submetido a colaboração e revisão dentro de um time.

**Peça**: mídia individual, ordenada e com descrição opcional, que compõe uma versão da entrega.

**Rodada de revisão**: versão submetida à avaliação, acompanhada da política, dos aprovadores e das decisões correspondentes.

**Decisão**: manifestação identificada de aprovação ou solicitação de alterações sobre uma rodada. Uma nova manifestação preserva as anteriores.

**Situação de aprovação**: resultado calculado pela política da rodada sobre as decisões válidas mais recentes dos participantes.

## 3. Estrutura e propriedade dos dados

Relações propostas:

```text
Pessoa ── Assinatura ── Plano
Pessoa ── possui ── Time
Pessoa ── Membro ── Time
Time ── Convites
Time ── Entregas ── Rodadas ── Peças
Rodada ── Política + Aprovadores + Decisões
Peça da rodada ── Comentários
Entrega ── Regra de visibilidade
```

O usuário é global; a participação e o papel são locais ao time. Um usuário pode ser dono em um time e revisor em outro. O cadastro não exige criar empresa, escolher plano ou informar pagamento.

Proposta inicial: cada time possui exatamente um dono e ele também é membro. `createdBy` registra autoria histórica; `owner` controla responsabilidade atual. Convites aceitos não transferem propriedade. Transferência de dono exige que o destinatário tenha um plano compatível e aceite a responsabilidade.

Para uma designer trabalhando com uma cliente individual, o time pode se chamar “Marca da Ana”, reunindo designer e cliente. Não é necessário que cliente represente uma empresa ou tenha colegas. Um espaço pessoal de rascunhos com um único membro também cabe no modelo.

### Como tratar o Cliente atual

Hoje existe `tenant → clients → posts`. O desenho proposto permite que o próprio time represente a colaboração com cada cliente; isso não deve criar automaticamente uma camada extra obrigatória de “cliente” dentro dele.

Proposta para o MVP: entregas pertencem diretamente ao time. Um campo de identificação do cliente pode ser opcional, sem duplicar participação e permissões. Caso haja demanda por uma agência com vários clientes no mesmo time, decidir entre agrupamento por cliente com acesso restrito ou times separados. Uma lista opcional de clientes não deve virar uma segunda fronteira de autorização por acidente.

Na migração, não assumir que todo `tenant` atual vira exatamente um time: um estúdio com vários clientes pode gerar vários times, preservando a associação das entregas e a privacidade entre clientes.

## 4. Papéis e visibilidade

Proposta mínima, com nomes provisórios:

| Ação | Dono | Criador | Revisor |
|---|---|---|---|
| Administrar assinatura | Sim, a própria | Não | Não |
| Convidar/remover membros e alterar papéis | Sim | Não inicialmente | Não |
| Criar e editar rascunhos | Sim | Sim | Não |
| Enviar e retirar de revisão | Sim | Sim | Não |
| Ver rascunhos | Sim | Sim | Não |
| Ver entregas enviadas | Conforme visibilidade | Conforme visibilidade | Conforme visibilidade |
| Comentar | Se tiver acesso | Se tiver acesso | Se tiver acesso |
| Decidir aprovação | Se designado | Se designado | Se designado |

O papel de criador não exige plano próprio: o plano do dono sustenta a colaboração. O direito de criar um time próprio depende da assinatura da própria pessoa.

Visibilidade e obrigação de aprovar são independentes. Uma pessoa pode acompanhar uma entrega sem precisar aprová-la. Um aprovador obrigatório precisa ter acesso; uma regra incompatível deve ser rejeitada antes do envio.

Proposta: dono tem acesso administrativo a todas as entregas do time, informado claramente ao configurar visibilidade. Confirmar esse comportamento antes de oferecer “somente pessoas específicas”. Arquivos e comentários seguem a mesma autorização da entrega, inclusive no acesso direto à mídia.

## 5. Entrada e troca de time

- Com um único time: abrir diretamente esse time, mantendo acesso ao seletor.
- Com vários: abrir o último acessível ou mostrar a lista na primeira entrada.
- Sem time e sem plano: explicar que pode aceitar um convite ou contratar para criar seu time. Não transformar isso em erro ou bloquear a conta.
- Sem time e com plano: apresentar a criação do primeiro time.
- Exibir “Criar time” para quem tem o direito; se o limite foi atingido, explicar qual limite e como resolvê-lo.
- Acesso por convite retorna ao convite após autenticação, sem perder o contexto.
- Não listar convites de outro e-mail nem dados de times dos quais a pessoa não participa.

## 6. Convites e experiência de cadastro

### E-mail proposto

Assunto: **Marina convidou você para o time Marca da Ana no Feedbacko**.

O corpo tem marca do Feedbacko, nome do remetente e do time, explicação curta do que será possível fazer, botão “Aceitar convite”, validade e alternativa em texto simples. Exemplo de mensagem: “Revise as peças e converse sobre os ajustes em um só lugar. Você pode participar gratuitamente; não precisa contratar um plano.”

Não incluir peças privadas no e-mail. A página deve ser clara, responsiva e acessível, com estados de convite vencido, revogado, já aceito ou conta incorreta. Pré-visualizar o template com dados fictícios antes de integrar o envio real. Provedor de e-mail e autenticação ainda serão escolhidos; nenhum envio faz parte desta etapa de planejamento.

### Pessoa nova

1. Abre o convite e vê time, remetente e papel oferecido.
2. Confirma o nome; o e-mail já vem preenchido e vinculado ao convite.
3. Conclui autenticação com o mínimo de passos.
4. Aceita explicitamente o convite e entra no time, com orientação para sua primeira tarefa.

Proposta de autenticação a validar: link por e-mail de uso único para o acesso inicial, aproveitando a caixa postal do convite. Abrir uma URL em `GET` não aceita convite nem consome credenciais: verificadores automáticos de e-mail não podem aceitar em nome do usuário. A confirmação ocorre por ação explícita. Não exigir perfil completo, senha, dados de empresa ou checkout para revisar.

### Pessoa com conta

Se estiver autenticada com o e-mail convidado, pode aceitar diretamente. Se não, faz login e retorna ao convite. Se estiver em outra conta, vê orientação para trocar; não associar o convite silenciosamente ao usuário atual. Não trocar o método de autenticação de contas existentes sem uma migração definida.

### Regras necessárias

- Estados do convite: pendente, aceito, revogado e expirado; falha de entrega de e-mail é outro estado operacional.
- Token imprevisível, armazenado por hash, com prazo e uso único; não colocar token em logs.
- O convite comprova acesso à caixa postal quando resgatado pelo fluxo válido; digitar o mesmo e-mail em um cadastro não basta.
- Aceite transacional e idempotente: dois cliques criam uma única participação.
- Revalidar papel permitido, existência do time, autorização atual do convite e capacidade do plano no aceite.
- Ao reenviar, invalidar o token anterior. Se já for membro, orientar em vez de criar vínculo duplicado.
- Revogar convites pendentes ao remover o direito de administrá-los ou encerrar o time.
- Persistir convite e intenção de envio juntos; permitir nova tentativa sem criar novos convites a cada falha do provedor.
- Aplicar limites por remetente e destinatário, e acompanhar falhas de envio.
- A remoção do membro revoga o acesso mesmo se sua sessão ainda existir.

## 7. Planos e assinatura pessoal

O usuário contrata; os times que possui consomem os direitos dessa assinatura. Participar de um time de outra pessoa não consome a cota de times próprios nem depende de assinatura própria.

Os limites precisam ser agregados entre todos os times do dono. Exemplo: se o plano permite certo armazenamento total, criar outro time não renova a franquia. Recursos e permissões de um time dependem do plano do dono; o plano de um convidado não altera o time.

### Estrutura comercial para explorar

| Modalidade provisória | Para quem | Diferenciação possível |
|---|---|---|
| Conta convidada, sem assinatura | Clientes e colaboradores | Participar, comentar e decidir conforme permissão; não criar times próprios |
| Individual | Designer independente | Criar times, convidar clientes, revisão com pessoas específicas, limites menores de armazenamento e colaboração interna |
| Estúdio | Pequena equipe/agência | Mais times, criadores e armazenamento; maior capacidade operacional |
| Operação maior, posteriormente | Agências com maior volume | Mais capacidade, administração e integrações justificadas por demanda |

Não definir preços ou cotas numéricas sem observar tamanho de arquivos, retenção, tráfego e uso recorrente. São hipóteses comerciais, não pesquisa de mercado.

Recomendação inicial: manter aprovação identificada, histórico de decisões e regras básicas de visibilidade nos planos pagos desde o primeiro. Diferenciar primeiro por capacidade. Não tornar os revisores externos o principal custo por assento: convidar o cliente é a ação central do produto. Medir e controlar abuso mesmo quando convidados não forem cobrados individualmente.

Possíveis dimensões de limite, escolhendo poucas no lançamento:

- Times próprios ativos, somados por dono.
- Armazenamento total, incluindo versões e arquivos de times arquivados.
- Pessoas com permissão de criação, com regra explícita de contagem: proposta de contar usuários distintos entre os times do dono, evitando cobrar várias vezes pelo mesmo colaborador.
- Tamanho máximo por arquivo, para controlar uploads grandes; evitar limite separado para cada ação cotidiana.

Convites pendentes precisam de limite próprio contra abuso; definir se reservam vaga de criador ou se a disponibilidade é verificada somente no aceite. Para o MVP, proposta de verificar no aceite e avisar ao dono quando não houver capacidade, sem perder o convite.

### Assinatura interrompida e redução de plano

Proposta: cancelamento mantém os direitos até o fim do período pago. Depois, uma janela de carência comunicada permite regularizar; passado esse prazo, os times ficam disponíveis para consulta e exportação, bloqueando criação, uploads, convites e novas decisões. Assim, o cancelamento de uma pessoa não apaga o trabalho dos clientes.

Downgrade acima da cota preserva os dados existentes, informa o excesso e bloqueia apenas operações que o aumentem. Não apagar arquivos nem remover membros automaticamente. Arquivamento não zera armazenamento usado. Política de retenção e prazo de eventual exclusão precisam ser definidos e comunicados antes da venda; não implementar exclusão implícita.

Um trial é opcional e não deve ser necessário para aceitar convites. Escolher cobrança mensal/anual e provedor somente após fechar unidade de cobrança e limites.

## 8. Revisões, decisões e situação derivada

O ciclo da entrega e o resultado da avaliação são conceitos separados:

- Ciclo proposto: `draft`, `sent`, `closed` (nomes provisórios).
- Resultado derivado: `pending`, `approved`, `changes_requested`.
- Fechar é uma ação explícita de arquivamento operacional, não sinônimo de aprovação.

Ao enviar para revisão, registrar a versão do conteúdo, a política e o conjunto de aprovadores. Proposta: “todo o time” resolve os membros elegíveis naquele instante; convites posteriores não mudam retroativamente a exigência. Registrar também quem deve ser excluído da aprovação, se houver regra contra autoaprovação; não presumir essa regra silenciosamente.

Cada decisão registra rodada, autor identificado, tipo, motivo opcional, instante do servidor e sequência determinística. Para cada aprovador, a decisão mais recente naquela rodada substitui seu efeito anterior, sem apagar o histórico. Ausência de decisão representa pendência; não gravar uma decisão fictícia de recusa.

Regra inicial proposta:

1. Uma solicitação de alterações vigente de qualquer aprovador obrigatório resulta em `changes_requested`.
2. Todos os aprovadores obrigatórios com aprovação vigente resultam em `approved`.
3. Caso contrário, resulta em `pending`, com indicação de quem falta responder.
4. Não permitir enviar com conjunto vazio de aprovadores; política sem aprovação, se desejada, deve ser uma opção explícita futura.

Ana e Bruno precisam aprovar. Ana aprova, depois Bruno aprova: aprovada. Ana solicita alterações depois: alterações solicitadas. Ana aprova novamente: aprovada. O histórico mostra todos os passos.

### Alterações após aprovação

- Mudança de decisão sobre o mesmo conteúdo: adicionar nova decisão na mesma rodada, se ainda aberta para revisão.
- Mudança de arquivos ou conteúdo submetido: criar nova rodada; as decisões anteriores continuam explicando a rodada antiga e não aprovam a nova.
- Mudança da política ou aprovadores: proposta de criar nova rodada, mesmo com o mesmo conteúdo, evitando reescrever as condições da aprovação anterior.
- Entrega fechada não recebe decisões. Reabrir é uma ação registrada; se conteúdo e política forem os mesmos, pode reativar a rodada existente. Se mudarem, criar outra.
- Remover um aprovador pendente não transforma uma entrega em aprovada: indicar bloqueio e solicitar uma nova rodada com política revisada. Decisões anteriores de membros removidos permanecem como fatos históricos; a substituição de um aprovador exige ação explícita.
- Um usuário removido perde acesso e não pode registrar novas decisões. O histórico mantém identidade e nome de exibição preservado para atribuição.

Comentários continuam ligados à peça da rodada, com respostas e resolução. Comentário não equivale a reprovação; solicitação de alterações é decisão explícita. Permitir comentários após aprovação é proposta desta evolução, enquanto a rodada permanecer aberta, substituindo o bloqueio atual.

Não depender apenas de timestamps do navegador. Uma ordem atribuída na gravação resolve empates e concorrência. Um resultado materializado pode acelerar filtros do painel, mas deve ser reconstruível do histórico e da política. A autorização para criar decisões sempre consulta participação e rodada atuais.

## 9. Base existente e mudanças necessárias

| Área | Hoje | Evolução |
|---|---|---|
| Identidade | Usuário, senha, sessão em um tenant | Identidade global, entrada pelo convite e seleção de time |
| Participação | `tenant_members` com papéis no banco | Convites e permissões efetivamente aplicadas |
| Propriedade | Tenant com carteira de clientes | Dono explícito e definição de correspondência cliente/time |
| Aprovação | Decisão por peça que pode concluir a entrega inteira de forma irreversível | Histórico identificado por rodada e resultado derivado |
| Revisões | Tabela de revisões; fluxo atual inicia revisão número 1 | Versões preservadas e nova rodada explícita |
| Revisores | Acesso por token da área e nome informado | Conta sem plano, participação e decisão autenticada |
| Comercial | Contas administrativas, sem plano | Assinatura pessoal e direitos agregados entre times próprios |

Preservar comentários antigos como autoria não verificada, sem convertê-los artificialmente em decisões de usuários autenticados. Uma aprovação anterior pode aparecer como “aprovação anterior à migração”, sem inventar aprovador nem política.

Links atuais não devem parar de funcionar sem plano de transição. Proposta: período temporário com orientação para convite/cadastro; encerramento explícito do acesso legado após migração dos clientes. A data e o comportamento precisam ser definidos antes da troca em produção.

## 10. Ordem de implementação e critérios de aceite

| Etapa | Entrega | Evidência de conclusão |
|---|---|---|
| 1 | Fechar time versus cliente, papéis e estados de revisão | Cenários de designer individual e pequena agência explicados sem acesso cruzado entre clientes |
| 2 | Identidade e participação em vários times | Uma conta acessa dois times, alterna entre eles e perde acesso imediatamente após remoção |
| 3 | Convites e cadastro simplificado | Usuário novo e existente aceitam; conta incorreta, convite revogado/expirado e duplo aceite são tratados |
| 4 | Template e envio transacional | Preview HTML/texto e mobile aprovados; falha e reenvio recuperáveis sem duplicar membros nem aceitar automaticamente |
| 5 | Entregas com permissões | Revisor não vê rascunhos ou entregas restritas; URLs diretas e mídia aplicam a mesma regra |
| 6 | Rodadas e histórico de decisões | Alterar opinião muda o resultado; alterar arquivo/política cria nova rodada; histórico anterior permanece |
| 7 | Direitos de plano e consumo | Dono cria times até a cota; convidado sem assinatura participa; cotas não reiniciam ao criar outro time; concorrência não excede limite |
| 8 | Migração e piloto | Dados atuais preservados, autoria legada explícita e clientes de times diferentes isolados |
| 9 | Checkout e ciclo comercial | Assinatura, cancelamento e downgrade exercitam as regras já definidas; eventos duplicados não duplicam direitos |

É possível desenvolver as etapas 2–8 com concessões administrativas de plano, antes de integrar cobrança. Isso permite validar o produto com usuários reais sem que o desenvolvimento do checkout bloqueie o convite e a revisão.

## 11. Decisões pendentes para a próxima discussão

1. Confirmar time como espaço de colaboração por cliente e se algum usuário precisa reunir vários clientes no mesmo time.
2. Confirmar plano pessoal com franquias agregadas, em vez de assinatura independente por time.
3. Confirmar entrada inicial por link/código de e-mail e estratégia para contas atuais com senha.
4. Confirmar papéis mínimos e acesso administrativo do dono às entregas restritas.
5. Confirmar se toda solicitação vigente de alterações impede a aprovação e quem pode reabrir/fechar.
6. Escolher poucas dimensões de plano e validar cotas e preços no piloto.

Nenhuma dessas propostas exige reescrever o aplicativo inteiro de uma vez. A migração deve aproveitar a relação de participação e o isolamento já existentes, introduzindo os novos conceitos de forma incremental.
