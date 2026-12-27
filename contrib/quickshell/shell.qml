//@ pragma UseQApplication
pragma ComponentBehavior: Bound
import Quickshell
import Quickshell.Io
import Quickshell.Wayland
import QtQuick
import QtQuick.Layouts

// Painel do rastro. Abre com `qs -c rastro` e fecha com Esc ou clicando fora.
ShellRoot {
    id: root

    readonly property string bin: Quickshell.env("HOME") + "/go/bin/rastro"
    readonly property color fundo: "#101014"
    readonly property color trilho: "#1c1c22"
    readonly property color texto: "#efefef"
    readonly property color apagado: "#9c9c9c"

    property var dados: null
    property string erro: ""
    property bool semana: false
    readonly property var atual: dados ? (semana ? dados.semana : dados.hoje) : null

    function dur(s: int): string {
        const h = Math.floor(s / 3600), m = Math.floor(s % 3600 / 60);
        if (h > 0)
            return h + "h" + String(m).padStart(2, "0");
        return m > 0 ? m + "min" : s + "s";
    }
    function hora(s: int): string {
        return String(Math.floor(s / 3600)).padStart(2, "0") + ":" + String(Math.floor(s % 3600 / 60)).padStart(2, "0");
    }

    Process {
        id: leitura
        running: true
        command: [root.bin, "json"]
        stdout: StdioCollector {
            onStreamFinished: {
                try {
                    root.dados = JSON.parse(text);
                    root.erro = "";
                } catch (e) {
                    root.erro = "não consegui ler os dados do rastro";
                }
            }
        }
    }
    Timer {
        interval: 5000
        running: true
        repeat: true
        onTriggered: leitura.running = true
    }

    component Texto: Text {
        color: root.texto
        font.family: "JetBrainsMono Nerd Font"
        font.pixelSize: 14
        textFormat: Text.PlainText
        elide: Text.ElideRight
    }

    component Botao: Rectangle {
        id: botao
        property alias rotulo: rot.text
        property bool ativo: false
        signal clicado
        implicitWidth: rot.implicitWidth + 28
        implicitHeight: 32
        radius: 8
        color: ativo ? "#2e2e38" : area.containsMouse ? "#24242c" : root.trilho
        Texto {
            id: rot
            anchors.centerIn: parent
            color: botao.ativo ? root.texto : root.apagado
        }
        MouseArea {
            id: area
            anchors.fill: parent
            hoverEnabled: true
            cursorShape: Qt.PointingHandCursor
            onClicked: botao.clicado()
        }
    }

    component Numero: Column {
        property alias valor: v.text
        property alias rotulo: r.text
        Texto {
            id: v
            font.pixelSize: 26
            font.bold: true
        }
        Texto {
            id: r
            color: root.apagado
            font.pixelSize: 12
        }
    }

    // um dia de 24h na horizontal
    component Faixa: Item {
        id: faixa
        required property var dia
        property var alvo: null
        property real mouseX: 0

        onDiaChanged: tela.requestPaint()
        onWidthChanged: tela.requestPaint()
        onHeightChanged: tela.requestPaint()

        Rectangle {
            anchors.fill: parent
            radius: 4
            color: root.trilho
        }
        Canvas {
            id: tela
            anchors.fill: parent
            onPaint: {
                const c = getContext("2d");
                c.clearRect(0, 0, width, height);
                for (const t of faixa.dia.trechos) {
                    c.fillStyle = t.cor;
                    c.fillRect(t.ini / 86400 * width, 0, (t.fim - t.ini) / 86400 * width, height);
                }
            }
        }
        MouseArea {
            anchors.fill: parent
            hoverEnabled: true
            onPositionChanged: m => {
                // margem de 2px, senão sessão curta é impossível de acertar
                const s = m.x / width * 86400, folga = 2 / width * 86400;
                faixa.mouseX = m.x;
                faixa.alvo = faixa.dia.trechos.find(t => s >= t.ini && s < t.fim)
                    ?? faixa.dia.trechos.find(t => s >= t.ini - folga && s < t.fim + folga) ?? null;
            }
            onExited: faixa.alvo = null
        }
        Rectangle {
            visible: faixa.alvo !== null
            z: 10
            x: Math.max(0, Math.min(faixa.width - width, faixa.mouseX - width / 2))
            y: -height - 6
            width: dica.implicitWidth + 20
            height: 28
            radius: 6
            color: "#2e2e38"
            Texto {
                id: dica
                anchors.centerIn: parent
                font.pixelSize: 12
                text: faixa.alvo ? faixa.alvo.app + "  " + root.hora(faixa.alvo.ini) + " às " + root.hora(faixa.alvo.fim) + "  (" + root.dur(faixa.alvo.fim - faixa.alvo.ini) + ")" : ""
            }
        }
    }

    PanelWindow {
        id: janela
        anchors {
            top: true
            bottom: true
            left: true
            right: true
        }
        color: "#99000000"
        exclusionMode: ExclusionMode.Ignore
        WlrLayershell.namespace: "rastro"
        WlrLayershell.layer: WlrLayer.Overlay
        WlrLayershell.keyboardFocus: WlrKeyboardFocus.Exclusive

        MouseArea {
            anchors.fill: parent
            onClicked: Qt.quit()
        }

        Rectangle {
            id: cartao
            anchors.centerIn: parent
            width: Math.min(900, janela.width - 40)
            height: coluna.implicitHeight + 56
            radius: 16
            color: root.fundo
            border.color: "#2e2e38"
            focus: true
            Keys.onEscapePressed: Qt.quit()
            Keys.onTabPressed: root.semana = !root.semana

            MouseArea {
                anchors.fill: parent
            }

            ColumnLayout {
                id: coluna
                anchors {
                    left: parent.left
                    right: parent.right
                    top: parent.top
                    margins: 28
                }
                spacing: 22

                RowLayout {
                    Layout.fillWidth: true
                    spacing: 8
                    Texto {
                        text: "rastro"
                        font.pixelSize: 26
                        font.bold: true
                        Layout.fillWidth: true
                    }
                    Botao {
                        rotulo: "hoje"
                        ativo: !root.semana
                        onClicado: root.semana = false
                    }
                    Botao {
                        rotulo: "7 dias"
                        ativo: root.semana
                        onClicado: root.semana = true
                    }
                    Item {
                        implicitWidth: 8
                    }
                    Botao {
                        rotulo: "abrir pôster"
                        onClicado: {
                            Quickshell.execDetached(["sh", "-c", 'cd "${XDG_DATA_HOME:-$HOME/.local/share}/rastro" && f=$("$1" poster) && xdg-open "$f"', "sh", root.bin]);
                            Qt.quit();
                        }
                    }
                }

                Texto {
                    visible: root.erro !== "" || (root.atual !== null && root.atual.sessoes === 0)
                    color: root.apagado
                    text: root.erro !== "" ? root.erro : "nada gravado ainda"
                }

                RowLayout {
                    visible: root.atual !== null
                    spacing: 48
                    Numero {
                        valor: root.atual ? root.dur(root.atual.total) : ""
                        rotulo: "em foco"
                    }
                    Numero {
                        valor: root.atual ? root.atual.sessoes : ""
                        rotulo: "sessões"
                    }
                    Numero {
                        valor: root.atual ? String(root.atual.pico).padStart(2, "0") + "h" : ""
                        rotulo: "hora com mais foco"
                    }
                }

                // linha do tempo
                ColumnLayout {
                    visible: root.dados !== null
                    Layout.fillWidth: true
                    spacing: 6
                    Repeater {
                        model: root.dados ? (root.semana ? root.dados.dias : root.dados.dias.slice(-1)) : []
                        RowLayout {
                            id: linha
                            required property var modelData
                            Layout.fillWidth: true
                            spacing: 12
                            Texto {
                                visible: root.semana
                                text: linha.modelData.nome
                                color: root.apagado
                                font.pixelSize: 12
                                Layout.preferredWidth: 28
                            }
                            Faixa {
                                dia: linha.modelData
                                Layout.fillWidth: true
                                implicitHeight: root.semana ? 18 : 44
                            }
                            Texto {
                                visible: root.semana
                                text: linha.modelData.total > 0 ? root.dur(linha.modelData.total) : "-"
                                color: root.apagado
                                font.pixelSize: 12
                                horizontalAlignment: Text.AlignRight
                                Layout.preferredWidth: 48
                            }
                        }
                    }
                    Item {
                        id: eixo
                        Layout.fillWidth: true
                        Layout.leftMargin: root.semana ? 40 : 0
                        Layout.rightMargin: root.semana ? 60 : 0
                        implicitHeight: 16
                        Repeater {
                            model: 9
                            Texto {
                                required property int index
                                text: String(index * 3).padStart(2, "0")
                                color: root.apagado
                                font.pixelSize: 11
                                x: Math.max(0, Math.min(eixo.width - width, index / 8 * eixo.width - width / 2))
                            }
                        }
                    }
                }

                RowLayout {
                    visible: root.atual !== null
                    Layout.fillWidth: true
                    spacing: 40

                    // por app
                    ColumnLayout {
                        Layout.fillWidth: true
                        Layout.preferredWidth: 1
                        Layout.alignment: Qt.AlignTop
                        spacing: 10
                        Texto {
                            text: "apps"
                            color: root.apagado
                            font.pixelSize: 12
                        }
                        Repeater {
                            model: root.atual ? root.atual.apps : []
                            RowLayout {
                                id: app
                                required property var modelData
                                Layout.fillWidth: true
                                spacing: 10
                                Texto {
                                    text: app.modelData.nome
                                    Layout.preferredWidth: 110
                                }
                                Item {
                                    Layout.fillWidth: true
                                    implicitHeight: 12
                                    Rectangle {
                                        height: parent.height
                                        radius: 3
                                        color: app.modelData.cor
                                        width: Math.max(2, parent.width * app.modelData.tempo / Math.max(...root.atual.apps.map(a => a.tempo), 1))
                                    }
                                }
                                Texto {
                                    text: root.dur(app.modelData.tempo)
                                    color: root.apagado
                                    horizontalAlignment: Text.AlignRight
                                    Layout.preferredWidth: 52
                                }
                            }
                        }
                    }

                    // por título
                    ColumnLayout {
                        Layout.fillWidth: true
                        Layout.preferredWidth: 1
                        Layout.alignment: Qt.AlignTop
                        spacing: 10
                        Texto {
                            text: "onde o tempo foi"
                            color: root.apagado
                            font.pixelSize: 12
                        }
                        Repeater {
                            model: root.atual ? root.atual.titulos : []
                            RowLayout {
                                id: titulo
                                required property var modelData
                                Layout.fillWidth: true
                                spacing: 10
                                Rectangle {
                                    implicitWidth: 8
                                    implicitHeight: 8
                                    radius: 4
                                    color: titulo.modelData.cor
                                }
                                Texto {
                                    text: titulo.modelData.nome || "sem título"
                                    Layout.fillWidth: true
                                }
                                Texto {
                                    text: root.dur(titulo.modelData.tempo)
                                    color: root.apagado
                                }
                            }
                        }
                    }
                }

                Texto {
                    text: "tab troca o período, esc fecha"
                    color: root.apagado
                    font.pixelSize: 11
                }
            }
        }
    }
}
