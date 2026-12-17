🌐 [English](../../en/dev/ai-contexts.md) | **Português** | 🏠 [Índice](../index.md)

---

# Contextos de IA

Um contexto de IA é o conjunto de arquivos de regras que o Perci82 Dev grava na pasta de um projeto para os agentes de programação: as regras comuns no `AGENTS.md`, um padrão por tecnologia em `.instructions/` e os arquivos próprios de cada agente. A lista lateral tem cinco telas: **Gerenciar Categorias**, **Gerenciar Grupos**, **Gerenciar Projetos**, **Gerenciar Contextos** e **Exportar/Importar**.

![Contextos de IA → Gerenciar Categorias](../../img/dev-ai-contexts.png)

## O que um contexto grava

| Arquivo | Gravado para | Contém |
|---|---|---|
| `AGENTS.md` | Todos os agentes | As regras comuns, a lista de padrões ativos (cada um com as tarefas que cobre) e um comentário final com os agentes |
| `.instructions/<PADRÃO>.md` | Todos os agentes | Um arquivo por padrão marcado |
| `.instructions/CUSTOM-<ID>.md` | Todos os agentes | Um arquivo por [contexto personalizado](#contextos-personalizados-1) marcado |
| `.instructions/PROJECT.md` | Todos os agentes | As regras do próprio projeto; criado uma vez e nunca reescrito (veja [Anotações de projeto](#anotações-de-projeto)) |
| `CLAUDE.md` | Claude Code | Importa o `AGENTS.md` e o `.instructions/PROJECT.md` |
| `.claude/rules/perci/*.md` | Claude Code | Os padrões que cobrem tipos de arquivo, carregados só quando o Claude Code trabalha num arquivo correspondente, e os contextos personalizados, carregados em toda sessão |
| `.claude/settings.json` | Claude Code | Regras de leitura que deixam segredos e pastas de dependências fora de alcance, mais os [acessos dos agentes](#acessos-dos-agentes) e as [regras de comandos](#regras-de-comandos) |
| `GEMINI.md` | Gemini | Importa o `AGENTS.md` e o `.instructions/PROJECT.md` |
| `.aiexclude` / `.geminiignore` | Gemini | Arquivos mantidos fora do Gemini Code Assist e do Gemini CLI (o `.geminiignore` não inclui `.gemini/`, para o Gemini CLI ler as próprias configurações) |
| `.gemini/settings.json` | Gemini | Os acessos do agente e as regras de comandos |
| `.codex/config.toml` / `.codex/rules/perci.rules` | ChatGPT CLI (Codex) | Os acessos do agente e as regras de comandos |
| `opencode.json` | OpenCode | Uma entrada em `instructions` que carrega as regras do projeto, mais os acessos do agente e as regras de comandos |

O Codex e o Antigravity leem o `AGENTS.md` como está. Os arquivos mantidos fora são credenciais (`.env`, `*.pem`, `*.key`, `config.php`, `wp-config.php`, `auth.json`…), pastas de dependências e de dados (`node_modules/`, `moodledata/`, `.git/`…), pastas de IDE e saídas de teste e de profiling; `build/`, `out/`, `env/` e `.next/` continuam legíveis quando o git rastreia arquivos nelas; quando o git não consegue listar os arquivos (por exemplo, quando demora mais de 10 segundos), elas ficam de fora e o log da execução avisa. O `dist/` é sempre legível. Um projeto cujo contexto foi aplicado por uma versão anterior continua deixando o `dist/` de fora até você usar **Atualizar** nele.

Quando **Aplicar**, **Atualizar**, **Atualizar todos** ou **Importar** substitui arquivos existentes, a confirmação oferece **Criar uma cópia .perci-bak dos arquivos substituídos** (desmarcada sempre): marcada, cada arquivo substituído que muda fica com uma cópia com o sufixo `.perci-bak`; desmarcada, ele é substituído sem cópia. Os arquivos de configuração dos agentes em que o Perci82 Dev só mescla as chaves dele (`.claude/settings.json`, `.gemini/settings.json`, `opencode.json`): eles podem guardar tokens, então não ganham cópia e mantêm as permissões. Um `CLAUDE.md` ou `GEMINI.md` que é um link para o `AGENTS.md` é mantido. O Perci82 Dev não altera o `opencode.jsonc`; ele informa qual entrada adicionar manualmente.

## Gerenciar Categorias

As categorias organizam os projetos: cada projeto pode ter uma categoria. Elas são apenas uma forma de organizar os projetos e não mudam nada nos arquivos deles. Digite um nome (até 40 caracteres, único, sem diferenciar maiúsculas) e clique em **Adicionar**; cada categoria mostra quantos projetos a usam. **Renomear** também renomeia a categoria nesses projetos. **Apagar** pede confirmação, dizendo quantos projetos ficarão sem categoria; nenhum arquivo dos projetos muda. As categorias ficam salvas como `ai_context_categories` no `~/.perci/config.yaml`, e a de cada pasta como `category` em `ai_contexts`.

## Gerenciar Grupos

Os grupos organizam projetos que compartilham, em algum nível, o contexto e a pasta de anotações. Um grupo é uma pasta dentro da [pasta de anotações](#anotações-de-projeto), como `<pasta de anotações>/edu/moodle` para os sites Moodle que desenvolvem os mesmos plugins, ou `<pasta de anotações>/edu/learnerflow` para um aplicativo e o plugin dele. Cada projeto do grupo mantém a própria pasta de anotações (com o seu `PROJECT.md`) dentro da pasta do grupo, e a pasta do grupo guarda as anotações do trabalho que eles compartilham, em subpastas que os agentes escolhem:

- Os agentes de cada projeto podem ler e escrever na pasta do grupo inteira (veja [Acessos dos agentes](#acessos-dos-agentes)).
- O `AGENTS.md` descreve o grupo: antes de uma tarefa, o agente analisa a pasta do grupo para entender o projeto inteiro que o grupo cobre. Antes de trabalhar num assunto compartilhado, ele lê o `INDEX.md` do grupo e usa a subpasta que ele indica; se não houver uma, o agente descobre qual se aplica ou cria uma, pergunta a você quando tiver dúvida, e registra a decisão no `INDEX.md`. O Perci cria o `INDEX.md` uma vez e nunca o altera.
- As **instruções** do grupo, quando definidas, vão para o `AGENTS.md` de cada projeto do grupo, por exemplo "as anotações de cada plugin em desenvolvimento ficam em `plgn-<componente>`".

A tela precisa da pasta de anotações de **Configurações**. A tabela lista cada grupo com a **DevNotes base** (a pasta do grupo) e quantos projetos ele tem:

- **Novo grupo** pede um nome (até 80 caracteres, único, sem diferenciar maiúsculas), a pasta (um caminho completo dentro da pasta de anotações; **Selecionar** a escolhe) e as instruções (até 4000 caracteres). A pasta do grupo não pode ser a própria pasta de anotações, coincidir com a pasta de outro grupo ou de um projeto, nem ficar dentro da pasta de anotações de um projeto.
- **Editar** muda esses dados; a pasta de um grupo com projetos fica travada. Renomear o grupo ou mudar as instruções deixa os projetos dele **desatualizados**: use **Atualizar** em **Contextos aplicados**.
- **Excluir** só funciona para um grupo sem projetos; a pasta e as anotações continuam onde estão.

Os projetos entram num grupo em [Gerenciar Projetos](#gerenciar-projetos). Os grupos ficam salvos como `ai_context_groups` no `~/.perci/config.yaml` (pastas relativas à pasta de anotações), e o de cada projeto como `group` em `ai_contexts`.

## Gerenciar Projetos

A tela tem duas abas: **Aplicar contexto** configura uma pasta, e [Contextos aplicados](#contextos-aplicados) lista todas as pastas registradas.

1. Clique em **Selecionar pasta**, em **Selecione a pasta do projeto**, e escolha a pasta do projeto (**Trocar pasta** escolhe outra).
2. Se quiser, escolha uma **Categoria** (**Sem categoria** por padrão) e um **Grupo** (**Nenhum** por padrão; veja [Gerenciar Grupos](#gerenciar-grupos)). **Grupo** precisa das [anotações de projeto](#anotações-de-projeto) ativas.
3. Informe o **Nome**: até 80 caracteres, único entre as pastas registradas (sem diferenciar maiúsculas).
   - Com as anotações de projeto ativas, **Pasta de anotações** mostra a pasta de anotações do projeto; digite outro caminho completo ou escolha um com **Selecionar**. Com um grupo, ela começa em `<pasta do grupo>/<nome da pasta do projeto>`, e dá para escolher qualquer pasta dentro da pasta do grupo, desde que não seja a de outro projeto.
4. Marque os **Agentes de IA** para os quais os contextos serão criados: ao menos um. A lista fica desabilitada até a pasta ser escolhida.
5. Escolha um **Tipo de projeto** ou marque os padrões um a um, mais os [contextos personalizados](#contextos-personalizados) que quiser.
6. Clique em **Aplicar**. Uma confirmação lista cada arquivo que será criado, atualizado ou removido e, quando arquivos existentes são substituídos, oferece uma cópia `.perci-bak` deles.

Aplicar grava os arquivos dos agentes e padrões marcados, remove os que o Perci gravou para os desmarcados (só enquanto não foram editados) e registra a pasta em **Contextos aplicados**. Quando nenhum arquivo muda, só o registro é atualizado.

Um projeto registrado pode entrar num grupo, sair dele ou trocar de grupo: escolha o novo **Grupo** (a pasta de anotações acompanha) e clique em **Aplicar**. Como em qualquer troca de pasta de anotações, a confirmação diz se a pasta atual será movida (a nova não existe ou está vazia) ou mantida onde está (a nova já tem arquivos). Um projeto cuja pasta de anotações já é a pasta escolhida (por exemplo, uma montada à mão antes de o grupo existir) entra sem mover nada.

### Agentes de IA

| Agente | ID no `config.yaml` |
|---|---|
| Claude Code | `claude` |
| Gemini (CLI + Code Assist) | `gemini` |
| Antigravity | `antigravity` |
| ChatGPT CLI (Codex) | `codex` |
| OpenCode | `opencode` |

### Tipos de projeto

Um tipo de projeto marca um conjunto de padrões de uma vez; as caixas continuam editáveis, e mudar uma delas volta o tipo para **Customizado**. Para uma pasta ainda sem padrão, o tipo indicado pelos arquivos dela já vem escolhido ("Sugerido pelos arquivos da pasta.").

| Tipo de projeto | Padrões marcados | Sugerido quando |
|---|---|---|
| Servidor MCP em Go | Go, Go: Servidor MCP, Documentação de projeto, Documentação: Servidor MCP | O `go.mod` requer `github.com/modelcontextprotocol/go-sdk` |
| Aplicativo Go + Wails | Go, Go: Wails v3, Documentação de projeto, Documentação: Aplicação Desktop | O `go.mod` requer `github.com/wailsapp/wails/v3` |
| Plugin Moodle | Moodle, PHP Perci82, MySQL/MariaDB, Documentação de projeto, Documentação: Plugin Moodle | O `version.php` define `$plugin->component` |
| Aplicativo Rust + Tauri v2 | Rust, Rust + Tauri v2, Documentação de projeto, Documentação: Aplicação Desktop | A pasta tem `src-tauri/` |
| Ferramenta Rust (CLI ou biblioteca) | Rust, Documentação de projeto | A pasta tem `Cargo.toml` |
| Ferramenta Dart (CLI ou pacote) | Dart, Documentação de projeto | A pasta tem um `pubspec.yaml` sem Flutter |
| Website | Website, Documentação de projeto, Documentação: Aplicação Web | — |
| Sistema PHP + Slim | PHP + Slim 4, PHP Perci82, MySQL/MariaDB, Documentação de projeto, Documentação: Aplicação Web | O `composer.json` requer `slim/slim` |
| Jogo Godot (Android) | Godot 4 (GDScript), Documentação de projeto, Documentação: Jogo | A pasta tem `project.godot` |

Aplicativo Rust + Tauri v2, Website e Sistema PHP + Slim mostram uma dica do que marcar manualmente: o complemento do frontend, Landing Page Design ou o complemento da camada de dados.

### Padrões

Um complemento aparece abaixo do padrão base; marcá-lo marca também a base, e Aplicar inclui sozinho uma base que faltar.

| Padrão | Arquivo | Cobre |
|---|---|---|
| Linux Bash | `BASH.md` | Scripts Bash/shell, ferramentas de linha de comando e instaladores |
| Go | `GO.md` | Código Go: estrutura, erros, concorrência, testes, lint e releases |
| Go: Servidor MCP | `GO-MCP.md` | Servidor MCP com o SDK oficial em Go (complementa o Go) |
| Go: Wails v3 | `WAILS.md` | Aplicativo desktop com Wails v3 (complementa o Go) |
| Rust | `RUST.md` | Código Rust: Cargo, estrutura, erros, unsafe, testes, lints, dependências e releases |
| Rust + Tauri v2 | `TAURI.md` | Aplicativo Rust + Tauri v2: comandos, permissões, CSP, build e atualizador (complementa Rust) |
| Tauri: Vanilla TS + Vite | `TAURI-VANILLA.md` | Frontend em TypeScript puro com Vite (complementa o Tauri) |
| Tauri: SvelteKit | `TAURI-SVELTEKIT.md` | Frontend em SvelteKit, estático (complementa o Tauri) |
| Tauri: React + Vite | `TAURI-REACT.md` | Frontend em React + TypeScript com Vite (complementa o Tauri) |
| PHP + Slim 4 | `PHP-SLIM.md` | Sistemas PHP com Slim 4: estrutura, rotas, middleware, injeção de dependências, segurança e testes |
| Slim: PDO | `SLIM-PDO.md` | Acesso a dados com PDO (complementa o Slim) |
| Slim: Doctrine DBAL | `SLIM-DBAL.md` | Acesso a dados com Doctrine DBAL (complementa o Slim) |
| Slim: Eloquent | `SLIM-ELOQUENT.md` | Acesso a dados com Eloquent (complementa o Slim) |
| Moodle | `MOODLE.md` | Plugins Moodle: estrutura de arquivos, APIs e arquitetura |
| PHP Perci82 | `PHP-PERCI82.md` | Como rodar PHP, as ferramentas, os testes e o banco no contêiner Docker do projeto (veja [abaixo](#php-perci82)) |
| Dart | `DART.md` | Código Dart: SDK, estrutura, linguagem, erros, async, testes, análise e publicação |
| Dart + Flutter | `FLUTTER.md` | Apps Flutter: arquitetura, widgets, estado, testes e publicação (complementa Dart) |
| Godot 4 (GDScript) | `GODOT.md` | Jogos em Godot 4 com GDScript, publicados no Android |
| MySQL/MariaDB | `MYSQL-MARIADB.md` | Esquema, migrations, otimização de consultas e configuração |
| TypeScript/Node | `TYPESCRIPT-NODE.md` | Backends, CLIs e bibliotecas em TypeScript e Node.js |
| Docker/Compose | `DOCKER.md` | Dockerfiles e Compose: imagens, build, segurança e execução |
| CI (GitHub Actions) | `GITHUB-ACTIONS.md` | Workflows: gatilhos, permissões, segurança, cache e releases |
| Website | `WEBSITE.md` | Sites: estrutura, acessibilidade, desempenho, SEO e hospedagem |
| Landing Page Design | `LANDING-PAGE.md` | Design e construção de landing pages |
| Documentação de projeto | `PROJECT-DOCUMENTATION.md` | README, docs/, CONTRIBUTING, licença, arquivos do GitHub e releases |
| Documentação: Servidor MCP | `PROJECT-DOCUMENTATION-MCP.md` | Documentação de um servidor MCP (complementa a Documentação de projeto) |
| Documentação: Plugin Moodle | `PROJECT-DOCUMENTATION-MOODLE.md` | Documentação de um plugin Moodle |
| Documentação: Aplicação Desktop | `PROJECT-DOCUMENTATION-DESKTOP.md` | Documentação de um aplicativo desktop |
| Documentação: Aplicação Mobile | `PROJECT-DOCUMENTATION-MOBILE.md` | Documentação de um aplicativo mobile |
| Documentação: Aplicação Web | `PROJECT-DOCUMENTATION-WEB.md` | Documentação de uma aplicação web |
| Documentação: Jogo | `PROJECT-DOCUMENTATION-GAME.md` | Documentação de um jogo |

O `MOODLE.md` pega a versão do Moodle do `version.php` da pasta (ou `public/version.php`); sem ele, diz "unknown".

Cada padrão que já está na pasta mostra um selo:

| Selo | Significado |
|---|---|
| **aplicado** | Igual ao que esta versão do Perci82 Dev gera |
| **desatualizado** | Gerado por uma versão anterior do Perci: Aplicar atualiza |
| **editado** | Editado à mão: Aplicar substitui, com uma cópia `.perci-bak` se você pedir |

### Contextos personalizados

Quando há [contextos personalizados](#contextos-personalizados-1), uma seção **Contextos Personalizados** os lista abaixo dos padrões. Eles são marcados como qualquer padrão; um tipo de projeto não os altera.

### Registrar um contexto existente

Uma pasta cujos arquivos já têm um contexto gerado pelo Perci, mas que não está em **Contextos aplicados**, mostra **Contexto não registrado** com os padrões e agentes encontrados. Informe o nome, escolha a categoria se quiser e clique em **Registrar**: a pasta entra na lista e nenhum arquivo é alterado.

### Contextos aplicados

A tabela lista todas as pastas registradas com **Nome**, **Pasta**, **Grupo** e **Estado**. **Filtrar** mostra todas, as **Sem categoria** ou as de uma categoria; **Grupo** mostra todas, as sem grupo (**Nenhum**) ou as de um grupo.

| Estado | Significado |
|---|---|
| **em dia** | Os arquivos são o que esta versão do Perci82 Dev gera para o contexto registrado |
| **desatualizado** | Gerado por uma versão anterior do Perci ou com arquivos faltando |
| **editado** | O `AGENTS.md` tem regras escritas à mão, ou um padrão registrado foi editado |
| **pendente** | A pasta não existe nesta máquina; depois de criada (por exemplo, clonando o repositório), aparece como desatualizada |

Um selo **seleção diferente** indica que os arquivos da pasta têm outros padrões ou agentes que os registrados.

| Ação | O que faz |
|---|---|
| **Atualizar** | Regera os padrões e agentes registrados, depois de uma confirmação com as mudanças; arquivos editados são substituídos, com uma cópia `.perci-bak` se você pedir |
| **Atualizar todos** | O mesmo para todas as pastas desatualizadas ou editadas que os filtros mostram; uma pasta que não existe é pulada |
| **Alterar** | Abre a pasta na aba **Aplicar contexto** com a categoria, o grupo, o nome, os agentes e os padrões registrados |
| **+** | Mostra a categoria da pasta e os padrões e agentes dela como selos |
| **Remover** | Remove os arquivos do Perci ainda não editados e tira a pasta da lista; arquivos editados e o `.instructions/PROJECT.md` ficam. Uma pasta que não existe só sai da lista |

**Atualizar** e **Alterar** ficam desligados para uma pasta pendente.

## Gerenciar Contextos

### Contextos do Perci82

Lista os padrões que o Perci82 Dev traz, com o que cada um cobre. **Visualizar** abre o texto do padrão como o Perci82 Dev o grava (marcadores como a versão do Moodle só são preenchidos ao aplicar). Esses contextos não podem ser editados.

### Contextos personalizados

Contextos com as suas próprias regras. **Adicionar novo contexto** abre um formulário com:

| Campo | O que é |
|---|---|
| **Nome** | Até 80 caracteres, único entre os seus contextos personalizados (sem diferenciar maiúsculas) |
| **Quando usar** | Opcional, até 300 caracteres: a frase com que o `AGENTS.md` lista o contexto, para os agentes saberem antes de quais tarefas lê-lo. Sem ela, a linha diz `Custom context "<nome>"` |
| **Conteúdo** | As regras, em Markdown, até 256 KiB |

Cada contexto personalizado tem **Visualizar**, **Editar** e **Apagar**. Eles ficam em `~/.perci/user-contexts/`, um arquivo `<id>.md` cada (o ID vem do primeiro nome e nunca muda, então renomear um contexto o mantém nos projetos que o usam). Desinstalar o Perci82 Dev mantém essa pasta.

Num projeto, o contexto personalizado é gravado em `.instructions/CUSTOM-<ID>.md`. Para o Claude Code ele também vira uma regra em `.claude/rules/perci/` sem filtro de arquivos, então é carregado em toda sessão. A primeira linha do arquivo traz uma assinatura SHA-256 do restante:

- Depois de **Editar** um contexto, os projetos que o usam aparecem como **desatualizado**; **Atualizar** em **Contextos aplicados** grava o novo texto.
- Uma cópia alterada à mão no projeto não confere com a assinatura e aparece como **editado**.
- **Apagar** é recusado enquanto uma pasta registrada usa o contexto; a mensagem cita essas pastas. Desmarque o contexto nelas, ou remova-as de **Contextos aplicados**, antes.

## Exportar/Importar

A tela tem duas abas, **Exportar** e **Importar**.

**Exportar** lista cada pasta com o nome, o caminho e os agentes e contextos aplicados como selos. Grava as pastas marcadas, com nomes, categorias, padrões e agentes, num arquivo YAML (`perci-contextos-ia.yaml` por padrão) legível só por você; `.yaml` é acrescentado quando o nome digitado não termina em `.yaml` nem `.yml`. O arquivo também leva o texto dos contextos personalizados que essas pastas usam, a [pasta de anotações](#anotações-de-projeto) de cada projeto que não usa a padrão, relativa à pasta de anotações, e os [grupos de projetos](#gerenciar-grupos) dos projetos, com pastas e instruções. O Perci82 Dev 1.5 não lê um arquivo que traz grupos de projetos. Uma pasta dentro do workspace (`workspace_path`, ou `~/workspace` quando não definido) é gravada com o caminho relativo a ele; as demais mantêm o caminho absoluto.

**Importar** lê esse arquivo (**Selecionar arquivo**) e lista cada pasta:

| Rótulo | Significado |
|---|---|
| **recebe o contexto** | A pasta existe aqui: o contexto é gerado e ela é registrada |
| **pendente: a pasta não existe** | Ela é registrada como pendente em **Contextos aplicados** |
| **já registrada aqui** | Mantida como está |
| **indisponível** | Não pode ser importada; o motivo é mostrado |

Caminhos relativos vão para o workspace desta máquina. Cada pasta recebe um nome nesta máquina (**Nome nesta máquina**), único aqui e na importação, e **Trocar pasta** escolhe outra pasta para ela. Padrões e agentes que esta versão não conhece ficam de fora e são listados. Cada pasta mostra também o grupo e a pasta de anotações que recebe aqui: os do arquivo, dentro da pasta de anotações desta máquina, ou os padrão quando os do arquivo já estão em uso aqui (a lista avisa). Um grupo de projetos do arquivo que esta máquina não tem é criado; se aqui houver um grupo com o mesmo nome e outra pasta, o projeto fica sem grupo. Os contextos personalizados que o arquivo traz são criados aqui quando as pastas importadas os usam; um que já existe aqui (mesmo ID) é mantido como está, com um aviso quando o texto difere do arquivo. Uma pasta do arquivo que é a sua pasta pessoal, uma pasta acima dela ou uma pasta oculta dela (como `~/.claude`), uma pasta fora da sua pasta pessoal e do workspace, ou uma pasta relativa que sai do workspace por um link, fica indisponível até você escolhê-la com **Trocar pasta**. O arquivo precisa ser o que a aba listou: quando ele mudou depois de escolhido, a importação é recusada e você o escolhe de novo.

## Anotações de projeto

Com **Configurações → Anotações de projeto** definida (salva como `project_notes_path`; veja [Configurações](settings.md)), cada projeto ganha uma pasta de anotações fora do repositório, por padrão `<pasta de anotações>/<nome da pasta do projeto>/`. Quando outro projeto registrado já usa esse nome (dois projetos em lugares diferentes com o mesmo nome de pasta), ou a pasta de anotações dele contém esse nome ou fica dentro dele, o novo ganha `<nome da pasta do projeto>-2`, `-3`… A pasta fica salva no registro do contexto (`notes` em `ai_contexts`, relativa à pasta de anotações), então não muda sozinha:

```text
<pasta de anotações>/<projeto>/
├── PROJECT.md      # as regras do projeto, no lugar do .instructions/PROJECT.md
├── notes/          # anotações e análises
├── plans/          # planos de implementação
└── references/     # material de referência
```

**Pasta de anotações**, em **Aplicar contexto**, escolhe outra pasta para um projeto: um caminho completo em qualquer profundidade dentro da pasta de anotações, como `<pasta de anotações>/clientes/<projeto>`. Ela pode ainda não existir: **Aplicar** a cria. Não pode ser a própria pasta de anotações, a pasta de anotações de outro projeto (nem conter ou ficar dentro dela), nem ser, conter ou ficar dentro da pasta de um projeto registrado. Quando um projeto que já tem anotações recebe outra pasta, **Aplicar** move a pasta atual para lá se a nova não existir ou estiver vazia; se ela já tiver arquivos, nada é movido: o projeto passa a usar a nova e a antiga fica onde está (a confirmação e o log avisam). Os **detalhes** (o **+** de **Contextos aplicados**) mostram a pasta de anotações de cada projeto.

A pasta é criada ao **Aplicar** ou **Atualizar**. O `AGENTS.md` ganha uma seção "Project Notes", e o `CLAUDE.md`, o `GEMINI.md` e o `opencode.json` carregam o `PROJECT.md` das anotações. As regras do projeto passam para lá:

- As regras do `.instructions/PROJECT.md` entram no `PROJECT.md` das anotações (sob um título "Moved from …" quando ele já existe), e o arquivo antigo é renomeado para `.instructions/PROJECT.md.perci-bak`; um modelo intocado é apagado.
- Regras escritas à mão no `AGENTS.md` também passam para lá.

Sem a configuração, nada muda: cada projeto mantém as regras no `.instructions/PROJECT.md`, e regras escritas à mão no `AGENTS.md` passam para ele. Depois de mudar a pasta de anotações, use **Atualizar** em **Contextos aplicados**.

## Acessos dos agentes

Um contexto deixa cada agente marcado acessar a pasta de anotações do projeto, ou a pasta do seu [grupo de projetos](#gerenciar-grupos) (leitura e escrita), e rodar sem perguntar o comando do app do [PHP Perci82](#php-perci82). Cada acesso vai para as configurações por projeto do agente:

| Agente | Arquivo | Pasta de anotações | Comando do app |
|---|---|---|---|
| Claude Code | `.claude/settings.json` | `permissions.additionalDirectories` e uma regra `Edit(…)` | `Bash(<app> *)` em `permissions.allow` |
| Gemini | `.gemini/settings.json` | `context.includeDirectories` | `run_shell_command(<app>)` em `tools.allowed` |
| ChatGPT CLI (Codex) | `.codex/config.toml`, `.codex/rules/perci.rules` | `writable_roots` de `[sandbox_workspace_write]` | Uma `prefix_rule` com `decision="allow"` |
| OpenCode | `opencode.json` | Permissões `external_directory` e `edit` | Uma permissão `shell` |

O Antigravity não tem configuração por projeto para isso. Entradas escritas por você ficam; no `opencode.json`, as permissões do Perci vão para o início da lista, porque o OpenCode aplica a última regra que casa: um `deny` ou `ask` seu depois delas continua valendo; as do Perci que não valem mais são retiradas. Um arquivo de configurações que não é JSON válido fica como está, com um aviso. Os arquivos de `.codex/` são do próprio Perci: um sem a primeira linha `# Generated by Perci82 Dev` não é alterado.

## Regras de comandos

O `AGENTS.md` deixa os agentes lerem este repositório e qualquer outro usado como referência, compará-lo com o remoto, baixar referências e acompanhar pushes, execuções de workflows e releases — mas nunca alterar o histórico local nem publicar. Cada agente marcado recebe esses limites também nas suas configurações por projeto:

| Comandos | Regra |
|---|---|
| Git só de leitura (`git status`, `diff`, `log`, `show`, `blame`, `ls-remote`, `rev-parse`…), `git fetch`, `git clone`; `gh` só de leitura (`gh run list/view/watch`, `gh release list/view/download`, `gh pr list/view/checks/diff`, `gh issue list/view`, `gh repo view`, `gh workflow list/view`, `gh attestation verify`, `gh api`) | Rodam sem perguntar |
| `git branch`, `git tag`, `git config`; `git … push` escrito de outra forma; `gh api` com outro método, campos ou corpo, e `gh api graphql` | Perguntam antes |
| `git add`, `commit`, `stash`, `checkout`, `switch`, `restore`, `merge`, `pull`, `rebase`, `reset`, `clean`… e `git push`; comandos `gh` que criam, editam, apagam, fazem merge, comentam, enviam, disparam ou cancelam (`gh release create`, `gh pr merge`, `gh workflow run`, `gh secret`…) | Nunca rodam |

| Agente | Onde | Observações |
|---|---|---|
| Claude Code | `permissions.allow`, `ask` e `deny` do `.claude/settings.json` | Uma regra `deny` vence uma `allow`, inclusive as suas |
| Gemini | `tools.allowed` e `tools.exclude` do `.gemini/settings.json` | Sem regra de perguntar por projeto e sem `gh api`: o Gemini pergunta por eles como por qualquer outro comando |
| ChatGPT CLI (Codex) | Linhas `prefix_rule` em `.codex/rules/perci.rules` (`allow`, `prompt`, `forbidden`) | Carregadas só em projeto confiável; sem `gh api` |
| OpenCode | Permissões `shell` no `opencode.json` | Também pergunta antes de editar `opencode.json`, `opencode.jsonc` e `.opencode/` |

O Antigravity não tem configuração por projeto: segue só o `AGENTS.md`. As regras comparam o começo do comando, então não são uma barreira de segurança — o `AGENTS.md` manda os agentes nunca contorná-las.

O `AGENTS.md` também deixa um agente ajustar as próprias configurações, as do projeto e as do usuário, só depois que você aprovar a mudança. Claude Code e Codex já perguntam antes de editar as próprias configurações.

## PHP Perci82

O padrão **PHP Perci82** (nos tipos Plugin Moodle e Sistema PHP + Slim) grava o `.instructions/PHP-PERCI82.md` a partir das configurações do app do [Docker](docker.md) que contém o projeto, como raiz do projeto ou como pasta de desenvolvimento montada (apps Node não contam). Ele descreve:

- O app: tipo, versões, URL e as pastas no host e no contêiner.
- O comando do app (por exemplo `loja composer install`) e as ferramentas ativas: Composer, PHPUnit, PHP_CodeSniffer, npm nos apps PHP + Node, e o padrão `moodle` e os scripts de CLI nos apps Moodle.
- Nos apps Moodle, os testes: como inicializar e rodar o PHPUnit e, quando o [site de testes do Behat](docker.md#behat) do app está ligado, o endereço do site do Behat, as linhas do `config.php` que ele exige e os comandos que o inicializam e rodam os cenários. Sem o contêiner Selenium, os comandos deixam de fora os cenários `@javascript`; com o Behat desligado, o arquivo orienta o agente a pedir que você o ligue.
- O banco: host, porta, banco e usuário, quando o app tem acesso ao banco. A senha nunca é gravada: o arquivo diz que ela só está no ambiente do app (`DB_PASS`).
- As pastas de desenvolvimento montadas, os logs e os reinícios.

A primeira linha do arquivo traz uma assinatura SHA-256 do restante. Uma cópia assinada, gravada para configurações anteriores do app (inclusive ao ligar ou desligar o site de testes do Behat e ao criar ou remover o contêiner Selenium), aparece como **desatualizado**, e **Atualizar** a regrava; uma cópia alterada à mão não confere com a assinatura e aparece como **editado**. Quando nenhum app do Docker contém a pasta, o padrão é pulado (a confirmação mostra "não gerado (nenhum app do Docker usa esta pasta)").
