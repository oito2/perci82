🌐 [English](../../en/dev/overview.md) | **Português** | 🏠 [Índice](../index.md)

---

# Visão Geral

A primeira tela do Perci82 Dev: um resumo dos contêineres Docker, do diagnóstico e dos repositórios, a versão, as atualizações e a desinstalação.

![Visão Geral](../../img/dev-overview.png)

## A janela

As seções do Perci82 Dev são abas no alto da janela: **Visão Geral**, **Ambiente**, **Docker**, **Repositórios**, **Contextos de IA**, **Skills & MCPs**, **Configurações** e **Sobre**. Cada seção tem uma lista lateral com as telas dela; em **Repositórios**, as contas Git ficam agrupadas em **Contas**, um item por conta. As telas que executam ações têm as próprias abas e mais **Execução**, que mostra a ação em andamento: a barra de progresso e a saída dos comandos. As ações que só baixam podem ser interrompidas com **Cancelar**, ao lado do título: clonar e verificar repositórios, e os downloads e builds de **Atualizar imagem**. Uma ação que altera o sistema ou a configuração não pode ser cancelada.

Só uma ação roda por vez, e a janela não fecha enquanto uma está rodando. Ações que precisam de permissão de administrador nunca rodam no Perci82 Dev e no Perci82 System ao mesmo tempo: enquanto um aplicativo executa uma delas, o outro recusa com uma mensagem que diz qual aplicativo está ocupado.

O Perci82 Dev roda uma vez por sessão: abri-lo de novo traz para a frente a janela que já está aberta.

## Cards

| Card | Mostra |
|---|---|
| **Contêineres Docker** | Quantos dos contêineres registrados estão rodando (ex.: "2 de 3 rodando"); **Nenhum** sem contêineres, **Docker inacessível** quando não é possível consultar o Docker |
| **Diagnóstico** | Quantos problemas o [Docker → Diagnóstico](docker.md#diagnóstico) encontra, ou **Nenhum problema**; clique para abrir essa tela |
| **Repositórios** | O número de contas Git e de repositórios encontrados nas pastas delas; **Nenhuma conta** sem contas |
| **Versão** | A versão do Perci82 Dev, com o selo **em dia** ou **nova versão** depois de cada verificação |

Os cards Contêineres Docker, Diagnóstico e Repositórios são lidos quando a Visão Geral abre; abrir de novo em menos de um minuto mantém os valores mostrados, a não ser que uma ação, ou um iniciar, parar ou reiniciar de contêiner, tenha terminado nesse meio-tempo.

## Atualização

O aplicativo procura uma versão mais nova quando a tela abre (de novo, no máximo a cada 10 minutos); **Verificar** procura na hora. Ele lê a versão mais recente do Perci82 Dev no site do repositório de pacotes (`https://oito2.github.io/perci82/latest/dev.json`) e, quando isso falha, nas releases do Perci82 Dev no GitHub (tags `dev-vX.Y.Z`).

Quando existe uma versão mais nova e o aplicativo foi instalado pelo pacote, a tela mostra o comando que a instala, com **Copiar**. Rode-o num terminal:

```bash
sudo apt update && sudo apt install --only-upgrade perci82-dev   # apt
sudo dnf upgrade --refresh perci82-dev                             # dnf
```

O `apt upgrade` e o `dnf upgrade` também o atualizam junto com o resto do sistema. O aplicativo nunca substitui os próprios arquivos. Uma compilação a partir do código-fonte informa a versão `dev` e não mostra comando.

## Desinstalar

**Desinstalar Perci82 Dev** abre uma janela de confirmação com os backups do Docker, dos repositórios e dos contextos de IA, e as opções de remover os contêineres Docker e as configurações do Perci82 Dev. Ao terminar, uma janela mostra o comando que remove o pacote. Veja [Desinstalar](uninstallation.md).

## Bandeja do sistema

Com **Mostrar o Perci82 Dev na bandeja do sistema** ligado ([Configurações](settings.md#bandeja-do-sistema)), o Perci82 Dev coloca um ícone na bandeja do sistema, desenhado na cor do texto do próprio painel. Um clique com o botão direito abre o menu (no GNOME, também um clique simples com o esquerdo); um clique com o botão esquerdo mostra a janela principal (no GNOME, um clique duplo). O menu tem:

- **Abrir Aplicativo** — mostra a janela principal.
- **Contêineres** — abre uma janela compacta só com **Docker → Gerenciar Contêineres** e um botão **Abrir Aplicativo**.
- **Sair** — encerra o Perci82 Dev (recusado enquanto uma ação está rodando).

Fechar a janela principal passa a escondê-la na bandeja em vez de encerrar o aplicativo, e o Perci82 Dev abre oculto na bandeja quando você entra na sessão.
