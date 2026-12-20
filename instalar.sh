#!/usr/bin/env bash
# Compila o Bloco de Notas em ./app e registra no menu de aplicativos e na inicialização da sessão.
set -euo pipefail
cd "$(dirname "$0")"
ROOT="$PWD"
mkdir -p app/samples ~/.local/share/applications ~/.config/autostart
(cd desktop && go build -trimpath -ldflags "-s -w" -o "$ROOT/app/bloco-de-notas" .)
cp desktop/packaging/icons/nomo/source/nomo-app-light-256.png app/bloco-de-notas.png
cp desktop/packaging/samples/sample.md app/samples/
entry() { # $1 = linha Exec, $2 = extras
cat <<EOT
[Desktop Entry]
Type=Application
Name=Bloco de Notas
Comment=Notas de texto e Markdown com abas persistentes
Exec=$1
Icon=$ROOT/app/bloco-de-notas.png
Terminal=false
Categories=Utility;TextEditor;
MimeType=text/plain;text/markdown;
StartupWMClass=bloco-de-notas
$2
EOT
}
entry "$ROOT/app/bloco-de-notas %F" "StartupNotify=true" > ~/.local/share/applications/bloco-de-notas.desktop
entry "$ROOT/app/bloco-de-notas" $'StartupNotify=false\nX-GNOME-Autostart-enabled=true\nX-GNOME-Autostart-Delay=5' > ~/.config/autostart/bloco-de-notas.desktop
update-desktop-database ~/.local/share/applications 2>/dev/null || true
echo "Instalado: $ROOT/app/bloco-de-notas (menu + inicialização da sessão)"
