🌐 [English](../../en/system/update.md) | **Português** | 🏠 [Índice](../index.md)

---

# Atualizar SO & Apps

Atualiza o sistema operacional e os aplicativos de uma vez, pedindo a senha uma só vez. Antes de executar, mostra o que será atualizado.

![Atualizar SO & Apps](../../img/system-update.png)

## O que será atualizado

Quando a tela abre, ela lista o que está esperando, sem senha, agrupado em **Pacotes do sistema** (`apt list --upgradable` ou `dnf list --upgrades`), **Snaps** (`snap refresh --list`), **Flatpaks do sistema** e **Flatpaks do usuário** (`flatpak remote-ls --updates`). Cada grupo abre para mostrar os pacotes e as versões; um grupo que não pôde ser lido avisa isso.

Nos sistemas com `apt`, a lista vem da última atualização da lista de pacotes, e a tela mostra a data dela: a atualização renova a lista antes, então pode haver mais pacotes. A verificação é reaproveitada por 10 minutos pela Visão Geral, por esta tela e pela [bandeja do sistema](settings.md#bandeja-do-sistema); **Verificar** verifica de novo na hora, e toda atualização executada a descarta.

## Etapas

**Executar atualização** roda, em ordem, as etapas que se aplicam à máquina:

| Etapa | Sistemas com `apt` | Sistemas com `dnf` |
|---|---|---|
| Pacotes | `apt-get update`, `apt-get full-upgrade`, `apt-get autoclean` | `dnf upgrade --refresh` |
| Pacotes Snap (quando o `snap` está instalado) | `snap refresh` | `snap refresh` |
| Flatpaks do sistema (quando o Flatpak está instalado) | `flatpak update --system` | `flatpak update --system` |
| Flatpaks do usuário (quando o Flatpak está instalado) | `flatpak update --user` | `flatpak update --user` |

Todas as etapas com privilégio rodam num só lote, então a senha é pedida uma vez. Uma etapa que falha não interrompe as outras: a execução termina com um aviso dizendo o que falhou.

## Opções

Todas vêm desmarcadas:

- **Limpar logs do journal com mais de 7 dias** — `journalctl --vacuum-time=7d`.
- **Remover pacotes órfãos (autoremove) e runtimes Flatpak sem uso** — `apt-get autoremove` ou `dnf autoremove`, e `flatpak uninstall --unused` do sistema e do usuário.
- **Criar um snapshot do Timeshift antes** — antes de tudo, `timeshift --create --scripted --comments "Perci82 System"`. Pode levar alguns minutos. Se o snapshot falhar, nada é atualizado. A opção fica desativada, com o motivo ao lado, quando o Timeshift não está instalado ou ainda não tem um disco de snapshots configurado (configure-o no Timeshift antes).
- **Atualizar o firmware (fwupd)** — depois dos pacotes, `fwupdmgr refresh` e `fwupdmgr update` para os dispositivos que aceitam. A opção fica desativada quando o `fwupd` não está instalado. Uma etapa de firmware que falha não interrompe a execução; algumas atualizações de firmware só são instaladas no próximo reinício, e a execução avisa isso.

## Depois da atualização

Quando o sistema precisa reiniciar para concluir a atualização, a execução termina com um aviso dizendo isso. A Visão Geral mostra o mesmo aviso até você reiniciar.

## Sistemas não suportados

Num sistema sem `apt` e sem `dnf`, a atualização para com "Distribuição não suportada. Gerenciador de pacotes não reconhecido."
