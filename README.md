# incident-copilot

A Go CLI that helps answer questions about production incidents (runbooks, postmortems, logs).
It is a learning project built in passes; see `CLAUDE.md` for the rules and roadmap.

```sh
make check                      # gofmt check, go vet, go test -race
cp .env.example .env            # then fill in ANTHROPIC_API_KEY (never commit .env)
set -a; . ./.env; set +a        # export it; the app reads the environment only
go run ./cmd/copilot ask "what broke?"
```

Workflow: `main` changes only through pull requests. One branch per change
(`<type>/<short-topic>`), small commits, `make check` green before opening a PR.
