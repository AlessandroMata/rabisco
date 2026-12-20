#!/usr/bin/env bash
# Compila o Rabisco em ./app e registra no menu de aplicativos e na inicialização da sessão.
set -euo pipefail
cd "$(dirname "$0")"
ROOT="$PWD"
mkdir -p app/samples ~/.local/share/applications ~/.config/autostart
(cd desktop && go build -trimpath -ldflags "-s -w" -o "$ROOT/app/rabisco" .)
cp desktop/packaging/icons/nomo/source/nomo-app-light-256.png app/rabisco.png
cp desktop/packaging/samples/sample.md app/samples/
entry() { # $1 = linha Exec, $2 = extras
cat <<EOT
[Desktop Entry]
Type=Application
Name=Rabisco
Comment=Notas de texto e Markdown com abas persistentes
Exec=$1
Icon=$ROOT/app/rabisco.png
Terminal=false
Categories=Utility;TextEditor;
MimeType=text/plain;text/markdown;
StartupWMClass=rabisco
$2
EOT
}
entry "$ROOT/app/rabisco %F" "StartupNotify=true" > ~/.local/share/applications/rabisco.desktop
entry "$ROOT/app/rabisco" $'StartupNotify=false\nX-GNOME-Autostart-enabled=true\nX-GNOME-Autostart-Delay=5' > ~/.config/autostart/rabisco.desktop
# Nome antigo (Bloco de Notas): remove atalhos e executável.
rm -f ~/.local/share/applications/bloco-de-notas.desktop ~/.config/autostart/bloco-de-notas.desktop app/bloco-de-notas app/bloco-de-notas.png
update-desktop-database ~/.local/share/applications 2>/dev/null || true
echo "Rabisco instalado: $ROOT/app/rabisco (menu + inicialização da sessão)"
