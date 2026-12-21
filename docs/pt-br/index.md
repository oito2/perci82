# Documentação do Perci82

🌐 [English](../en/index.md) | **Português** | 🏠 [Voltar ao Leiame](leiame.md)

O Perci82 são dois aplicativos desktop para Linux: o **Perci82 System** administra o sistema operacional — pós-instalação, atualização do sistema e dos aplicativos, saúde do sistema, limpeza e diagnóstico, fontes, templates de arquivos, aplicativos Flatpak e modelagem 3D — e o **Perci82 Dev** prepara o ambiente de desenvolvimento. Os dois leem e gravam a mesma pasta `~/.perci`. Estas páginas tratam dos dois aplicativos.

## 🚀 Primeiros passos

- [Instalar o Perci82 System](system/installation.md) — requisitos, script de instalação, instalação manual, compilação a partir do código-fonte e atualizações.
- [Desinstalar o Perci82 System](system/uninstallation.md) — o que a instalação coloca no sistema e como remover.
- [Instalar o Perci82 Dev](dev/installation.md) — requisitos, script de instalação, instalação manual, compilação a partir do código-fonte e atualizações.
- [Desinstalar o Perci82 Dev](dev/uninstallation.md) — o que a instalação e as telas do aplicativo deixam no sistema, os backups e como remover.

## 🖥️ Telas do Perci82 System

- [Visão Geral](system/overview.md) — o sistema detectado, a saúde do sistema, a versão, as atualizações e a desinstalação.
- [Pós-instalação](system/post-install.md) — configuração recomendada para um sistema recém-instalado, por distribuição suportada, item por item ou todos os pendentes de uma vez.
- [Atualizar SO & Apps](system/update.md) — o que será atualizado e, depois, pacotes, Snap, Flatpak e, se quiser, o firmware atualizados de uma vez, com um snapshot do Timeshift antes (opcional).
- [Gerenciar Fontes](system/fonts.md) — fontes JetBrains Mono, Carlito, Caladea e Noto.
- [Gerenciar Templates de Arquivos](system/templates.md) — arquivos vazios para o menu Novo Documento do gerenciador de arquivos.
- [Apps](system/flatpaks.md) — aplicativos desktop sugeridos, a busca no Flathub e os aplicativos instalados.
- [Modelagem 3D](system/modeling.md) — Blender, CrealityPrint e agentes de IA com MCPs e skills para impressão 3D.
- [Limpeza](system/cleanup.md) — pacotes baixados, logs do journal, runtimes Flatpak sem uso, miniaturas e a lixeira.
- [Diagnóstico](system/diagnostics.md) — verificações do gerenciador de pacotes, pacotes, disco, reinício, PolicyKit, Flathub e pós-instalação.
- [Configurações](system/settings.md) — idioma, tema, bandeja do sistema, escopo do Flatpak e onde ficam salvos.
- [Sobre](system/about.md) — a versão, a licença, os links do projeto e os créditos de terceiros.

## 🧰 Telas do Perci82 Dev

- [Visão Geral](dev/overview.md) — a janela, o resumo do Docker e dos repositórios, as atualizações, a desinstalação e a bandeja do sistema.
- [Ambiente](dev/environment.md) — pré-requisitos, linguagens e SDKs, aplicativos de IA, terminais, IDEs, Android Studio e Antigravity IDE.
- [Docker](dev/docker.md) — o stack com Nginx e MariaDB, os contêineres de apps, o comando de cada app, as pastas de desenvolvimento e exportar/importar.
- [Repositórios](dev/repositories.md) — contas Git com chave SSH, identidade e token próprios, e os repositórios delas.
- [Contextos de IA](dev/ai-contexts.md) — regras para os agentes de programação em cada projeto, anotações de projeto e o padrão PHP Perci82.
- [Skills & MCPs](dev/skills-mcps.md) — skills e servidores MCP para os agentes de programação, incluindo o Build82 e o Sync82.
- [Configurações](dev/settings.md) — idioma, tema, workspace, anotações de projeto, normalização de permissões, bandeja do sistema e onde ficam salvos.
- [Sobre](dev/about.md) — a versão, a licença, os links do projeto e os créditos de terceiros.

## 🛠️ Solução de problemas

- [Perci82 System](system/troubleshooting.md) — bibliotecas ausentes, mensagens do instalador, autenticação, verificação de atualizações, Timeshift, firmware e a bandeja.
- [Perci82 Dev](dev/troubleshooting.md) — bibliotecas ausentes, a instância em execução, o ícone da bandeja, o acesso ao Docker e o chaveiro.
