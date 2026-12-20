The user-facing website: https://akatsuki.gg

## Development

```bash
# Install dependencies (first time only)
go mod download
cd web && npm install && cd ..

# Run development server (builds frontend, Go binary, and starts server)
./run-server.sh
```

## Manual Build

```bash
# Build frontend assets
cd web && gulp && cd ..

# Build Go binary
go build -o hanayo .

# Run server
./hanayo
```

## Translations

The website is in all languages of `locale.Languages` ([internal/locale/languages.go](internal/locale/languages.go)), and English is the language of the source code. Mark every text that people see, written out in full:

| Where | How |
| --- | --- |
| Templates | `{{ .T "%s online" $count }}`, and `TitleBar=` at the top of the file |
| Go | `lu.T(c, "That user could not be found.")` |
| JavaScript | `T("Peak rank: #{{ rank }}", { rank: 5 })` |

Then run this. It has Claude translate what's new and removes what nothing uses anymore, and needs [Claude Code](https://claude.com/claude-code), logged in:

```bash
go run ./scripts/translations
```

The translations are in [internal/locale/translations](internal/locale/translations). Correct them there by hand: the script doesn't touch texts that already have a translation, and when an English text changes, Claude gets the old translation to work from. To have one translated again, delete it there first.

To see where texts don't fit in other languages, start the website and run `uv run scripts/layout.py http://127.0.0.1:46221` ([uv](https://docs.astral.sh/uv/) and Chrome needed). Do it after changing the design, or with many new texts.

To add a language, add it to `locale.Languages`, with a font if Rubik doesn't have its letters, put its `jquery.timeago.*.js` into `web/static/timeago-locale`, and run the script.

Medals come from the database, and [scripts/translations/medals.json](scripts/translations/medals.json) lists their texts. Add new ones there too.

The documents at `/doc` are in [website-docs](https://github.com/osuAkatsuki/website-docs), which has a script of its own.

`go test ./...` fails if a marked text has no translation, or if the HTML of a template has a text that isn't marked. It doesn't notice unmarked texts in Go and JavaScript.

## Docker

```bash
make build    # Build Docker image (includes npm/gulp build)
make run      # Run container on port 46221
```
