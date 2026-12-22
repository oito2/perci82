🌐 [English](../../en/system/modeling.md) | **Português** | 🏠 [Índice](../index.md)

---

# Modelagem 3D

Prepara o trabalho com impressão 3D: o **Blender** para modelar, o **CrealityPrint** para fatiar e agentes de IA (Claude Code ou Gemini CLI) que modelam no Blender por servidores MCP e skills. A tela tem duas abas antes de **Execução**:

- **Programas** — Blender e CrealityPrint.
- **Agentes de IA** — os agentes, o MCP do Blender, o MCP do AI-Toolkit e as skills.

Tudo é instalado só para o seu usuário, na sua pasta pessoal; só a biblioteca FUSE 2 do CrealityPrint pede a sua senha.

![Modelagem 3D → Programas](../../img/system-modeling.png)

## Programas

Cada programa mostra a versão instalada e **Instalar**, ou **Atualizar** e **Desinstalar**, que pergunta antes.

| Programa | De onde vem | Instalado em |
|---|---|---|
| Blender | A última versão estável em [blender.org](https://www.blender.org/download/), conferida pelo SHA-256 publicado | `~/.local/share/perci82/blender`, comando `blender`, atalho no menu |
| CrealityPrint | O último AppImage estável do [CrealityPrint](https://github.com/CrealityOfficial/CrealityPrint/releases), conferido pelo SHA-256 | `~/.local/share/perci82/crealityprint`, comando `crealityprint`, atalho no menu |

- Os dois instalam e atualizam para a versão estável mais nova assim que ela sai, sem a espera de 14 dias que o Perci82 aplica aos outros downloads; versões de teste são ignoradas.
- O Blender vem com duas extensões oficiais ligadas: **3D Print Toolbox** (checagens da malha para impressão) e **formato 3MF** (importar e exportar `.3mf`). Atualizar para uma nova série do Blender copia as suas preferências e add-ons da anterior quando a nova ainda não tem.
- O CrealityPrint precisa da biblioteca FUSE 2 para rodar: `libfuse2t64` no Debian, Ubuntu e Mint, `fuse-libs` no Fedora. Instalar adiciona a biblioteca quando falta.
- **Desinstalar** remove o programa, o comando e o atalho. O Blender mantém `~/.config/blender`; o CrealityPrint mantém as configurações e a biblioteca FUSE 2.

## Agentes de IA

![Modelagem 3D → Agentes de IA](../../img/system-modeling-agents.png)

### Agentes

**Claude Code** (instalador oficial) e **Gemini CLI** (npm; o Node.js vem antes pelo nvm quando falta) com **Instalar** e **Desinstalar**. O Claude Code se atualiza sozinho. Os MCPs e as skills abaixo são configurados nos agentes instalados, para o seu usuário (em qualquer pasta).

### MCP do Blender

Deixa o agente comandar o Blender aberto: ler a cena, criar e alterar objetos, rodar Python. Escolha um e clique em **Aplicar**; só um pode ficar ativo, porque os dois usam a mesma porta:

| Opção | O que é |
|---|---|
| **Nenhum** | Desliga os dois add-ons e tira o servidor dos agentes. |
| **MCP for Blender (comunitário)** | O [mcp-for-blender](https://github.com/ahujasid/mcp-for-blender), para o Blender 3.0 ou mais recente. O Perci instala o add-on dele no Blender e desliga a telemetria. |
| **MCP do Blender Lab (oficial)** | O [servidor MCP da Blender Foundation](https://projects.blender.org/lab/blender_mcp), para o Blender 5.1 ou mais recente. O Perci adiciona o repositório de extensões **Blender Lab** ao Blender, instala o add-on dele e liga o **Permitir acesso online** do Blender (**Editar → Preferências → Sistema**), sem o qual o add-on não inicia. |

Aplicar instala o add-on, desliga o outro e registra o servidor como `blender` nos agentes. Os servidores rodam com o [uv](https://docs.astral.sh/uv/), instalado em `~/.local/bin` na primeira vez. Abra o Blender antes do agente: o add-on inicia o servidor quando o Blender abre.

### MCP do AI-Toolkit

**Ativar** registra o servidor CAD do [AI-Toolkit](https://github.com/sanchousf/ai-toolkit) como `ai-toolkit-cad` nos agentes: CAD, operações booleanas e checagens de impressão sem o Blender. **Desativar** remove.

### Skills

Cada conjunto tem **Instalar** ou **Remover**:

| Conjunto | Skills |
|---|---|
| **oito2: 3D printing** | A skill própria do Perci, `oito2-3d-printing`: cena em milímetros, limpeza da malha, checagens com o 3D Print Toolbox, regras de projeto FDM, 3MF multicor e a entrega do arquivo ao CrealityPrint. Vem com o Perci82. |
| **AI-Toolkit** | Sete skills do [sanchousf/ai-toolkit](https://github.com/sanchousf/ai-toolkit): CAD, reparo de malha, checagens de fatiamento, inspeção visual, macros, rigging e vídeo. |
| **Pixel Print Kit** | O [pixel-print-kit](https://github.com/barissinall/pixel-print-kit): pixel art e logos em chaveiros, ímãs e placas multicor. |

- A skill própria do Perci vai para `~/.claude/skills` e `~/.gemini/skills`. Os conjuntos de terceiros vêm na versão mais nova pela CLI [skills](https://www.npmjs.com/package/skills), em `~/.agents/skills` (lida pelo Gemini CLI) com links em `~/.claude/skills`.
- As skills de terceiros rodam scripts Python: o agente instala o que elas precisam e pede a sua aprovação quando fizer isso.

O CrealityPrint no Linux não tem modo de linha de comando para checar ou fatiar um arquivo; por isso as skills fazem todas as checagens no Blender e depois abrem o arquivo no CrealityPrint (`crealityprint arquivo.3mf`).
