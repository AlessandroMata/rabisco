# Rabisco

Bloco de notas de **texto e Markdown** para desktop (Go + [MyGo](https://github.com/egoist/mygo)), com interface **somente em português do Brasil** e comportamento inspirado no Notepad++: as abas nunca se perdem.

Fork de [ZeroDevi1/nomo-mygo](https://github.com/ZeroDevi1/nomo-mygo) (que reescreve o [Nomo](https://github.com/nomo-md/nomo) original). Código aberto sob a licença **AGPL-3.0-or-later**, a mesma do projeto original (ver [LICENSE](./LICENSE) e [THIRD_PARTY_NOTICES.md](./THIRD_PARTY_NOTICES.md)).

![Rabisco no tema Escuro carbono](docs/prints/escuro-carbono.png)

| Terminal verde | Claro |
| --- | --- |
| ![Tema Terminal verde com números de linha](docs/prints/terminal-verde.png) | ![Tema claro](docs/prints/claro.png) |

| Localizar e substituir com regex |
| --- |
| ![Barra de busca com expressão regular](docs/prints/localizar-regex.png) |

Os prints são gerados pelo próprio app (renderização headless, com notas de exemplo):

```bash
cd desktop && RABISCO_SCREENSHOTS=$PWD/../docs/prints go test ./ui/shell -run TestReadmeScreenshots
```

## Recursos

- **Sessão persistente em SQLite** (`workspace.db` na pasta de dados do app): abas, títulos, cores, textos não salvos e janelas voltam ao reiniciar. Sair não pergunta se quer salvar. A gravação ocorre ~1 s após a última edição, com `fsync` (`synchronous=FULL`), então nem uma pane da máquina perde o que foi gravado.
- **Abas:** renomear (só o rótulo, sem salvar; duplo clique na aba), cor da aba, exportar uma ou todas as abas para arquivo sem salvá-las, barra de abas com rolagem e lista de todas as abas.
- **Estilo Notepad++:** quebra automática de linha e números de linha; fim de linha (CR LF / LF / CR) e codificação (UTF-8, ANSI/Windows-1252, UTF-16) clicáveis na barra de status; busca com expressão regular e substituição em todas as abas.
- Barra lateral do explorador e estrutura do documento com botão de fechar, como opções do menu Exibir (Ctrl+Shift+E / Ctrl+Shift+D).
- Botão **Nova aba** (também no menu da aba, no duplo clique na área vazia da barra e em Ctrl+N); fechar aba alterada pergunta se quer salvar.
- Ctrl+clique (ou botão direito → *Abrir link*) abre links e URLs soltas no navegador.
- Temas: segue o sistema; *Escuro carbono* (grafite, não preto), *Terminal verde* (letras verdes), cor da fonte e do fundo personalizáveis.
- Editor Markdown visual, modo código-fonte e modo dividido.
- O espaço acadêmico do original (LaTeX/Typst com prévia em PDF, leitor de PDF, Zotero, exportação PDF/Word) fica desligado; ver `academicFeatures` em `desktop/ui/shell/scholar.go`.

## Compilar e instalar (Linux)

Requer Go 1.27+.

```bash
./instalar.sh
```

Compila `app/rabisco`, cria o atalho no menu de aplicativos e registra a abertura automática ao iniciar a sessão (`~/.config/autostart`).

Só compilar:

```bash
cd desktop
go build -o rabisco .
./rabisco
```

Testes: `go test ./...` dentro de `desktop/`.

## Licença

AGPL-3.0-or-later. Créditos aos autores do [Nomo](https://github.com/nomo-md/nomo) (LIXianSenQwQ), do [nomo-mygo](https://github.com/ZeroDevi1/nomo-mygo) (ZeroDevi1) e do [MyGo](https://github.com/egoist/mygo) (EGOIST).
