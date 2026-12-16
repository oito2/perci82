🌐 [English](../../en/system/flatpaks.md) | **Português** | 🏠 [Índice](../index.md)

---

# Flatpaks

Instala e remove aplicativos desktop do [Flathub](https://flathub.org). A tela tem três abas antes de **Execução**:

- **Aplicativos sugeridos** — a lista abaixo.
- **Buscar no Flathub** — qualquer outro aplicativo.
- **Aplicativos instalados** — todos os aplicativos Flatpak instalados, para removê-los.

![Flatpaks → Aplicativos sugeridos](../../img/system-flatpaks.png)

## Aplicativos sugeridos

Cada caixa de seleção mostra se o aplicativo está instalado: marque os que quer, desmarque os que quer remover e clique em **Executar**. Um aplicativo instalado com atualização esperando ganha o selo **atualização disponível**; o [Atualizar SO & Apps](update.md) a instala.

| Aplicativo | ID do Flatpak |
|---|---|
| Loupe — Visualizador de Fotos | `org.gnome.Loupe` |
| Celluloid — Visualizador de Vídeo | `io.github.celluloid_player.Celluloid` |
| VLC — Visualizador de Vídeo | `org.videolan.VLC` |
| Vinyl — Player de Música | `page.codeberg.M23Snezhok.Vinyl` |
| Calculator — Calculadora | `org.gnome.Calculator` |
| Gradia — Captura de Tela | `be.alexandervanhee.gradia` |
| Apostrophe — Markdown | `org.gnome.gitlab.somas.Apostrophe` |
| Eyedropper — Conta Gotas | `com.github.finefindus.eyedropper` |
| Gear Lever — AppImages | `it.mijorus.gearlever` |
| AppImage Pool | `io.github.prateekmedia.appimagepool` |
| Web Apps | `net.codelogistics.webapps` |
| Flatseal — Gerenciar Flatpak | `com.github.tchx84.Flatseal` |
| Bazaar | `io.github.kolunmi.Bazaar` |
| Zen Browser | `app.zen_browser.zen` |
| Firefox | `org.mozilla.firefox` |
| Chromium | `org.chromium.Chromium` |
| FileZilla | `org.filezillaproject.Filezilla` |
| Inkscape | `org.inkscape.Inkscape` |
| Krita | `org.kde.krita` |
| Penpot | `com.authormore.penpotdesktop` |
| LibreOffice | `org.libreoffice.LibreOffice` |
| OnlyOffice | `org.onlyoffice.desktopeditors` |
| AnyDesk | `com.anydesk.Anydesk` |
| DBeaver Community | `io.dbeaver.DBeaverCommunity` (instalado com acesso à rede liberado) |
| Beekeeper Studio | `io.beekeeperstudio.Studio` |
| Meld — Comparar Arquivos | `org.gnome.meld` |
| Tomatillo — Pomodoro | `io.github.diegopvlk.Tomatillo` |
| Extension Manager (GNOME) | `com.mattjakeman.ExtensionManager` |

## Buscar no Flathub

![Flatpaks → Buscar no Flathub](../../img/system-flatpaks-search.png)

Digite pelo menos 2 letras do nome do aplicativo e clique em **Buscar**: a tela lista até 50 aplicativos do Flathub, com o resumo e o ID. **Instalar** instala um deles; um aplicativo já instalado mostra **Instalado**. A busca lê o catálogo do Flathub que o Flatpak guarda no disco; uma busca que não encontra nada baixa o catálogo de novo (até que isso dê certo uma vez, esperando no máximo 2 minutos) e busca mais uma vez.

## Aplicativos instalados

![Flatpaks → Aplicativos instalados](../../img/system-flatpaks-installed.png)

Lista todos os aplicativos Flatpak instalados no sistema ou para você, em ordem de nome, cada um com **atualização disponível** quando há atualização esperando e **Remover**, que pede confirmação antes. Remover tira o aplicativo de todos os escopos em que ele está instalado e mantém os dados dele na sua pasta pessoal.

## Escopo

Quando faltam o Flatpak ou o repositório Flathub, a execução instala e adiciona os dois antes. Os aplicativos são instalados no escopo escolhido em [Configurações](settings.md): **Sistema (todos os usuários)**, o padrão, pede a sua senha; **Usuário (só você)** não pede. Um aplicativo que falha não interrompe os outros: a execução termina listando os que falharam, inclusive um a remover que já não está instalado.
