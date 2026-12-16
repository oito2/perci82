🌐 [English](../../en/system/settings.md) | **Português** | 🏠 [Índice](../index.md)

---

# Configurações

As preferências do próprio Perci82 System. Toda mudança é salva e aplicada na hora; não há botão Salvar.

![Configurações](../../img/system-settings.png)

## Geral

**Idioma** escolhe o idioma do aplicativo inteiro, inclusive das mensagens de progresso das ações:

- **Definido pelo sistema** — português quando o idioma do sistema (`LC_ALL`, `LC_MESSAGES` ou `LANG`) é português; inglês nos demais casos.
- **Português (Brasil)**.
- **English**.

A troca vale na hora, sem reiniciar. Detalhes técnicos de erros aparecem em inglês. O Perci82 Dev tem a sua própria configuração de idioma.

## Tema

- **Definido pelo sistema** segue a preferência de claro ou escuro, a cor de destaque e o alto contraste do ambiente gráfico, e muda junto com eles enquanto o aplicativo está aberto.
- Os 13 presets do OITO2: Everforest Light, Everforest Dark, Rosé Pine, Rosé Pine Moon, Rosé Pine Dawn, Nord Dark, Nord Light, Dracula, Alucard, Catppuccin Latte, Catppuccin Frappé, Catppuccin Macchiato e Catppuccin Mocha.

O Perci82 System guarda o tema separado do tema do Perci82 Dev.

## Bandeja do sistema

**Mostrar o Perci82 System na bandeja e avisar de atualizações**, desligada por padrão. Quando ligada:

- o Perci82 System inicia oculto na bandeja junto com a sessão (uma entrada de abertura automática em `~/.config/autostart/io.github.oito2.perci82.system.desktop`);
- fechar a janela a esconde na bandeja; **Sair** no menu do ícone encerra o aplicativo;
- ele verifica as atualizações 2 minutos depois de iniciar e depois a cada 6 horas, e mostra uma notificação do ambiente gráfico quando há novas. As mesmas atualizações são avisadas uma vez só;
- o menu do ícone tem **Abrir Aplicativo**, **Verificar atualizações** (que sempre responde, com uma notificação) e **Sair**.

O ícone requer suporte a StatusNotifierItem: funciona em KDE, XFCE, Cinnamon, Budgie e COSMIC; no GNOME, só com a extensão AppIndicator. Sem esse suporte, a opção não liga e diz o motivo, e fechar a janela encerra o app em vez de escondê-lo. O Perci82 Dev tem a própria configuração de bandeja.

## Flatpak

**Escopo de instalação** é onde os [Flatpaks](flatpaks.md) e os itens de Flatpak da [Pós-instalação](post-install.md) instalam os aplicativos:

- **Sistema (todos os usuários)** — o padrão; pede a sua senha.
- **Usuário (só você)** — instala na sua pasta pessoal, sem senha.

## Onde as configurações ficam salvas

No `~/.perci/config.yaml`, compartilhado com o Perci82 Dev. Cada aplicativo grava só as próprias chaves e mantém as outras como estão. Um `config.yaml` que é um link simbólico (de um gerenciador de dotfiles) continua sendo link: o alvo dele é gravado.

| Chave | Guarda |
|---|---|
| `system_language` | O idioma: `system`, `pt-BR` ou `en` |
| `system_gui_theme` | O tema |
| `flatpak_scope` | `system` ou `user` |
| `system_tray_enabled` | Se a bandeja do sistema está ligada |
| `postinstall_applied` | Os itens da pós-instalação que rodaram com sucesso, por perfil |
| `postinstall_machine_id` | O `/etc/machine-id` a que esses registros pertencem |
