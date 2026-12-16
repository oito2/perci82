🌐 [English](../../en/system/cleanup.md) | **Português** | 🏠 [Índice](../index.md)

---

# Limpeza

Libera espaço apagando caches e sobras que podem ser removidos com segurança. Cada item mostra quanto espaço ocupa; marque os que quer limpar e clique em **Limpar**.

![Limpeza](../../img/system-cleanup.png)

## Itens

| Item | O que apaga | Senha |
|---|---|---|
| **Pacotes baixados** | Os pacotes que o gerenciador de pacotes guardou depois de instalar: `apt-get clean` ou `dnf clean all` | Sim |
| **Logs do journal** | Os registros do sistema com mais de 7 dias: `journalctl --vacuum-time=7d` | Sim |
| **Runtimes Flatpak sem uso** | Runtimes que nenhum aplicativo instalado usa mais: `flatpak uninstall --unused`, do sistema e seus | Para os do sistema |
| **Miniaturas** | O cache de miniaturas de imagens e vídeos, `~/.cache/thumbnails` (nunca seguido quando é um link simbólico); o gerenciador de arquivos as cria de novo quando precisar | Não |
| **Lixeira** | Esvazia a lixeira com `gio trash --empty`; os arquivos nela são apagados de vez, então a tela pede confirmação antes | Não |

Vêm desmarcados. O tamanho dos runtimes Flatpak sem uso não é conhecido antes de removê-los (**tamanho desconhecido**). Um item que o sistema não consegue limpar (sem `apt` ou `dnf`, sem `journalctl`, sem Flatpak, sem `gio`) mostra **não disponível neste sistema** e não pode ser marcado.

Os itens que precisam de senha rodam num só lote, então a senha é pedida uma vez. Um item que falha não interrompe os outros: a execução termina com um aviso, e os tamanhos são medidos de novo.
