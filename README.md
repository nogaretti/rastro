# rastro

Um daemon em Go que registra quais janelas ficam focadas no Hyprland, e por quanto tempo. A ideia é transformar isso num pôster generativo por semana, tipo um "Wrapped" do desktop.

Ainda em desenvolvimento, mas já grava os dados, mostra as estatísticas e desenha o pôster.

## Como funciona

O Hyprland publica eventos num socket unix (o `.socket2.sock`). O rastro escuta esse socket, junta os eventos de foco em sessões (janela, títulos, início e fim) e salva num SQLite em `~/.local/share/rastro/rastro.db`.

Sessões com menos de 1 segundo são descartadas, normalmente é só alt-tab passando.

Depois de 2 minutos sem teclado nem mouse, a sessão é fechada na hora da última atividade, e volta a contar quando você volta. Vídeo não conta como parado, desde que o player peça pra tela não apagar (o rastro usa o `ext-idle-notify` do Wayland, que respeita isso).

Os títulos das janelas também são gravados. Fica tudo na sua máquina, nada é enviado pra fora.

## Instalando

Precisa do Go 1.27+ e do Hyprland rodando.

```sh
git clone https://github.com/nogaretti/rastro.git
cd rastro
go install .
```

Pra rodar junto com a sessão gráfica, pelo systemd:

```sh
mkdir -p ~/.config/systemd/user
cp contrib/rastro.service ~/.config/systemd/user/
systemctl --user daemon-reload
systemctl --user enable --now rastro
```

O service espera o binário em `~/go/bin`.

## Uso

```sh
rastro daemon   # grava as sessões de foco no banco
rastro stats    # tempo por app, título e hora de hoje (ou: rastro stats semana)
rastro poster   # desenha a semana num svg na pasta atual (ou: rastro poster passada)
rastro debug    # mostra os eventos do hyprland ao vivo
```

### Painel no Quickshell

Um painel com o dia e os últimos 7 dias, separado do shell que você usa:

```sh
mkdir -p ~/.config/quickshell/rastro
cp contrib/quickshell/shell.qml ~/.config/quickshell/rastro/
```

E um atalho no `hyprland.conf`, que abre e fecha:

```
bind = SUPER, G, exec, qs -c rastro kill || qs -c rastro
```

## Próximos passos

- [x] ler os eventos e gravar as sessões
- [x] `rastro stats`, com o tempo por app
- [x] não contar o tempo com a tela bloqueada ou o pc parado
- [x] pôster semanal em SVG
- [x] painel pro Quickshell

## Testes

```sh
go test ./...
```
