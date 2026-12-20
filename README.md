# Notepad Gold

Bloco de notas de **texto e Markdown** para desktop (Go + [MyGo](https://github.com/egoist/mygo)), com interface **somente em português do Brasil** e comportamento inspirado no Notepad++: as abas nunca se perdem.

Fork de [ZeroDevi1/nomo-mygo](https://github.com/ZeroDevi1/nomo-mygo) (que reescreve o [Nomo](https://github.com/nomo-md/nomo) original). Código aberto sob a licença **AGPL-3.0-or-later**, a mesma do projeto original (ver [LICENSE](./LICENSE) e [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md)).

## Recursos

- **Sessão persistente em SQLite** (`workspace.db` na pasta de dados do app): abas, títulos, cores, textos não salvos e janelas voltam ao reiniciar. Sair não pergunta se quer salvar. A gravação ocorre ~1 s após a última edição, com `fsync` (`synchronous=FULL`), então nem uma pane da máquina perde o que foi gravado.
- **Abas:** renomear (só o rótulo, sem salvar; duplo clique na aba), cor da aba, exportar uma ou todas as abas para arquivo sem salvá-las, barra de abas com rolagem e lista de todas as abas.
- **Estilo Notepad++:** quebra automática de linha e números de linha; fim de linha (CR LF / LF / CR) e codificação (UTF-8, ANSI/Windows-1252, UTF-16) clicáveis na barra de status; busca com expressão regular e substituição em todas as abas.
- **Tema e cores:** modo claro/escuro, esquemas de cores e importação de temas JSON (ícone de paleta na barra de status).
- Barra lateral do explorador com botão de fechar (atalho Ctrl+Shift+E).
- Editor Markdown visual, modo código-fonte e modo dividido.
- O espaço acadêmico do original (LaTeX/Typst com prévia em PDF, leitor de PDF, Zotero, exportação PDF/Word) fica desligado; ver `academicFeatures` em `desktop/ui/shell/scholar.go`.

## Compilar e instalar (Linux)

Requer Go 1.27+.

```bash
./instalar.sh
```

Compila `app/bloco-de-notas`, cria o atalho no menu de aplicativos e registra a abertura automática ao iniciar a sessão (`~/.config/autostart`).

Só compilar:

```bash
cd desktop
go build -o notepad-gold .
./notepad-gold
```

Testes: `go test ./...` dentro de `desktop/`.

## Licença

AGPL-3.0-or-later. Créditos aos autores do [Nomo](https://github.com/nomo-md/nomo) (LIXianSenQwQ), do [nomo-mygo](https://github.com/ZeroDevi1/nomo-mygo) (ZeroDevi1) e do [MyGo](https://github.com/egoist/mygo) (EGOIST).
