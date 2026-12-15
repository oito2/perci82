🌐 [English](../../en/system/diagnostics.md) | **Português** | 🏠 [Índice](../index.md)

---

# Diagnóstico

Verifica o sistema sem alterar nada e diz o que fazer em cada problema. As verificações rodam quando a tela abre; **Verificar de novo** as roda outra vez. O card **Diagnóstico** da [Visão Geral](overview.md) mostra quantos problemas foram encontrados.

![Diagnóstico](../../img/system-diagnostics.png)

## Verificações

| Verificação | Olha | Quando há problema |
|---|---|---|
| **Gerenciador de pacotes** | Se o `apt` ou o `dnf` está instalado | O Atualizar, a Pós-instalação e as fontes por pacote não funcionam neste sistema |
| **Pacotes quebrados** | `dpkg --audit` (só nos sistemas com `apt`) | Há pacotes instalados pela metade: rode `sudo dpkg --configure -a` num terminal |
| **Espaço em disco** | O espaço livre de `/` e de um `/home` separado | Menos de 10% ou menos de 5 GiB livres: **Abrir Limpeza** |
| **Reinício** | Se o sistema pede reinício para concluir atualizações | Reinicie quando puder |
| **Janela de senha (PolicyKit)** | Se há um agente de autenticação do PolicyKit rodando | As ações que pedem senha podem falhar logo no início: instale e inicie o agente do seu ambiente gráfico (por exemplo, `polkit-gnome` ou `lxpolkit`) |
| **Flatpak e Flathub** | Se o Flatpak está instalado e o Flathub configurado | **Abrir Flatpaks**: instalar um aplicativo lá instala o Flatpak e adiciona o Flathub |
| **Pós-instalação** | Se este sistema tem um perfil de [pós-instalação](post-install.md) | A Pós-instalação não tem itens aqui; as outras telas funcionam |

Cada verificação mostra um card verde, amarelo ou vermelho. Um problema que outra tela resolve tem um botão que a abre. Uma verificação que não pôde rodar mostra **Não verificado** e o motivo.
