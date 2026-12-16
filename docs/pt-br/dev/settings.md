🌐 [English](../../en/dev/settings.md) | **Português** | 🏠 [Índice](../index.md)

---

# Configurações

As preferências do próprio Perci82 Dev, em duas abas: **Geral** e **Ambiente de Trabalho**. Toda mudança é salva e aplicada na hora; não há botão Salvar.

![Configurações → Geral](../../img/dev-settings.png)

## Geral

A aba **Geral** reúne o idioma, o tema e a bandeja do sistema.

### Idioma

**Idioma** escolhe o idioma do aplicativo inteiro, inclusive das mensagens de progresso das ações e do menu da bandeja:

- **Definido pelo sistema** — português quando o idioma do sistema (`LC_ALL`, `LC_MESSAGES` ou `LANG`) é português; inglês nos demais casos.
- **Português (Brasil)**.
- **English**.

A troca vale na hora, sem reiniciar. Detalhes técnicos de erros aparecem em inglês. O Perci82 System tem a sua própria configuração de idioma.

### Tema

- **Definido pelo sistema** segue a preferência de claro ou escuro, a cor de destaque e o alto contraste do ambiente gráfico, e muda junto com eles enquanto o aplicativo está aberto.
- Os 13 presets do OITO2: Everforest Light, Everforest Dark, Rosé Pine, Rosé Pine Moon, Rosé Pine Dawn, Nord Dark, Nord Light, Dracula, Alucard, Catppuccin Latte, Catppuccin Frappé, Catppuccin Macchiato e Catppuccin Mocha.

O Perci82 Dev guarda o tema separado do tema do Perci82 System.

### Bandeja do sistema

**Mostrar o Perci82 Dev na bandeja do sistema** liga ou desliga o ícone da bandeja na hora (vem desligado). Quando ligado:

- fechar a janela principal a esconde na bandeja em vez de encerrar o aplicativo; use **Sair** no menu do ícone para encerrar de vez;
- o Perci82 Dev abre oculto na bandeja junto com a sessão gráfica, pelo `~/.config/autostart/io.github.oito2.perci82.dev.desktop` (removido quando a bandeja é desligada).

O ícone precisa de um ambiente gráfico com suporte a StatusNotifierItem: KDE, XFCE e COSMIC o mostram nativamente; o GNOME só o mostra com a extensão "AppIndicator and KStatusNotifierItem Support". Sem esse suporte, a opção não liga e diz o motivo, e fechar a janela encerra o app em vez de escondê-lo. O menu da bandeja está descrito na [Visão Geral](overview.md#bandeja-do-sistema).

## Ambiente de Trabalho

![Configurações → Ambiente de Trabalho](../../img/dev-settings-work-environment.png)

A aba **Ambiente de Trabalho** organiza as pastas com que o Perci82 Dev trabalha: o workspace, a estrutura dele (localhost, anotações de projeto e backups) e o **Normalizar permissões**.

### Caminho do Workspace

A pasta que guarda os arquivos dos apps do [Docker](docker.md) (`<workspace>/localhost/`) e em relação à qual a exportação de [Contextos de IA](ai-contexts.md) grava os caminhos. Sem um caminho salvo, o Perci82 Dev usa `~/workspace`, mostrado como padrão. Um selo diz se a pasta existe (**criada** ou **não criada**).

**Selecionar Pasta** abre o seletor de pastas (onde também dá para criar uma pasta) e salva a pasta escolhida na hora. Só é aceita uma pasta escolhida nessa janela.

Enquanto houver contêineres ou [Pastas de Desenvolvimento](docker.md#pastas-de-desenvolvimento) registrados, **Selecionar Pasta** fica desativado: os contêineres, as montagens e os comandos dos apps usam caminhos dentro do workspace atual. Remova-os (ou exporte em **Docker → Exportar/Importar**) para trocar o workspace.

### Estrutura do workspace

Cada pasta é ligada ou desligada na hora, com o selo **criada** ou **não criada**. **Criar estrutura** aparece quando uma pasta ligada ainda não existe e cria o workspace e todas as pastas ligadas que faltam; as que já existem ficam como estão.

- **Habilitar localhost** (ligado por padrão): `<workspace>/localhost`, a pasta dos contêineres Docker. A estrutura cria `html/`, `data/` e `logs/` dentro dela; `databases/mariadb` é criada pelo contêiner MariaDB. Desligada, nenhum contêiner pode ser criado nem importado (**Docker → Criar Contêiner** mostra o motivo). Só pode ser desligada sem contêineres nem Pastas de Desenvolvimento registrados. A pasta localhost fica sempre dentro do workspace.
- **Habilitar DevNotes**: a pasta de [anotações de projeto](#anotações-de-projeto). Ao ligar, usa `<workspace>/DevNotes`, criada na hora; **Selecionar pasta DevNotes** escolhe qualquer outra pasta.
- **Habilitar Backups**: um hub de backups. Ao ligar, usa `<workspace>/Backups`, criada na hora; **Selecionar pasta de Backups** escolhe qualquer outra pasta. Os diálogos de **Backup** e **Restore** do MariaDB abrem na subpasta `mariadb/`, e os de todas as exportações e importações (Docker, Repositórios, Contextos de IA, os backups da desinstalação, logs dos contêineres) em `exports/`; as duas são criadas privadas (700). O backup automático feito antes de atualizar a imagem do MariaDB vai para `mariadb/auto/`.

### Anotações de projeto

Uma pasta fora dos repositórios com uma subpasta por projeto que tem contexto de IA: `PROJECT.md` (as regras do projeto), `notes/`, `plans/` e `references/`. A subpasta de cada projeto é, por padrão, o nome da pasta dele, ou a pasta escolhida para ele em **Contextos de IA → Gerenciar Projetos** (sempre dentro desta; dentro da pasta do grupo para um projeto num grupo). Os agentes de programação recebem acesso à subpasta do projeto quando um contexto é aplicado ou atualizado. Veja [Contextos de IA](ai-contexts.md#anotações-de-projeto).

Só é aceita uma pasta escolhida no diálogo de **Selecionar pasta DevNotes** (não uma escolhida para outra configuração). Desligar **Habilitar DevNotes** a remove, e cada projeto volta a guardar as regras no próprio `.instructions/PROJECT.md`. Depois de mudar esta pasta, use **Atualizar** em **Contextos de IA → Gerenciar Projetos → Contextos aplicados**.

### Normalizar permissões

**Aplicar ajustes** tira a permissão de escrita do grupo e de outros usuários das pastas e arquivos seus nas pastas do workspace que o MEGAsync sincroniza: 777 vira 755, 666 vira 644 e 775 vira 755. Isso resolve um projeto que uma cópia ou um arquivo compactado deixou gravável por todos.

A janela lista cada pasta do workspace sincronizada pelo MEGA (uma pasta com `.megaignore` na raiz, até três níveis abaixo), com quantos itens dela serão alterados. As pastas de `localhost/` vêm marcadas. Depois:

- o ajuste roda no log de execução e não pede senha;
- a permissão de execução e os arquivos privados (600) ficam como estão, então `vendor/bin`, scripts e chaves continuam funcionando, e o Git não vê mudança;
- links simbólicos não são seguidos nem alterados;
- itens de outro usuário são só contados;
- os dados do MariaDB (`localhost/databases`) e as [Pastas de Desenvolvimento](docker.md#pastas-de-desenvolvimento) montadas ficam de fora;
- pastas que o MEGA não sincroniza, como uma pasta de repositórios, nunca aparecem na lista.

## Onde as configurações ficam salvas

No `~/.perci/config.yaml`, compartilhado com o Perci82 System. Cada aplicativo grava só as próprias chaves e mantém as outras como estão, inclusive chaves que ele não conhece. Um `config.yaml` que é um link simbólico (de um gerenciador de dotfiles) continua sendo link: o alvo dele é gravado.

| Chave | Guarda |
|---|---|
| `language` | O idioma: `system`, `pt-BR` ou `en` |
| `gui_theme` | O tema |
| `workspace_path` | A pasta do workspace |
| `project_notes_path` | A pasta de anotações de projeto |
| `localhost_disabled` | Se a pasta localhost está desligada (ausente: ligada) |
| `backups_path` | A pasta de backups |
| `tray_enabled` | Se a bandeja do sistema está ligada |
| `docker` | O stack Docker e os apps dele |
| `moodle_plugins` | As pastas de desenvolvimento montadas nos apps |
| `git_accounts` | As contas Git e as configurações dos repositórios delas |
| `ai_contexts` | As pastas com contexto de IA |
| `ai_context_categories` | As categorias das pastas com contexto de IA |
| `agent_skills` | As skills instaladas, por escopo |
| `mcp_servers` | Os servidores MCP registrados, por escopo |
| `mcp_binaries` | Os binários de servidores MCP que o Perci82 Dev instalou, com versão e SHA-256 |

O Perci82 Dev também guarda os arquivos do stack Docker em `~/.perci/appstack/` e os arquivos gitconfig das contas Git em `~/.perci/git/`. As configurações salvas pelo Perci 1.9 continuam funcionando.
