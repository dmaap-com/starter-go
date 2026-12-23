# Go starter for Dmaap

A web server in [Go](https://go.dev) with only the standard library, compiled to one small program: a page, a JSON route and a health check. Ready to run on [Dmaap](https://dmaap.com).

[![Deploy on Dmaap](https://app.dmaap.com/button.svg)](https://app.dmaap.com/new?repo=https://github.com/dmaap-com/starter-go)

## Deploy it

**With the button above.** It deploys this repository into your own Dmaap account. Sign in (or sign up) with your e-mail address, check what will be created, and click *Deploy*. Your app gets an address like `https://web-starter-go.dmaap.app`.

**From your AI coding tool.** Clone this repository, open the folder in Claude Code, Codex, Cursor or VS Code, and paste:

```text
Read https://app.dmaap.com/docs/deploy-with-ai.md and deploy this project on dmaap.com
```

It asks for your e-mail address and the code Dmaap mails you, and puts the app online without leaving the chat. Nothing to install.

**As your own copy.** Click *Use this template* on GitHub to make a repository of your own, change it, and deploy that. Or deploy the folder with the `dmaap` command:

```sh
curl -fsSL https://app.dmaap.com/install.sh | sh     # Windows: powershell -c "irm https://app.dmaap.com/install.ps1 | iex"
dmaap login
dmaap up -p mysite -s web
```

## Run it on your computer

Needs Go 1.22 or newer.

```sh
go run .
```

Then open http://localhost:8080. Set `PORT` to use another port.

## What is in it

| File | What it does |
|---|---|
| `main.go` | The server: `/` (a page), `/api/hello` (JSON) and `/health`. It stops cleanly when a new version replaces it |
| `go.mod` | The module. There are no dependencies, so there is no `go.sum` |
| `platform.json` | Tells Dmaap to use `/health` as the health check |

Dmaap finds `go.mod`, compiles the program and starts it. The server listens on all addresses (`0.0.0.0`) and on the port in `PORT`, which Dmaap sets. Before it sends visitors to a new version, Dmaap waits until `/health` answers.

When you add a module with `go get`, commit both `go.mod` and `go.sum`: the build does not download modules that are not written down there.

## Next steps

- **A database:** create Postgres with `dmaap db create -p mysite --kind postgres db` (or *New database* in the dashboard), attach it with `dmaap db attach -p mysite db -s web`, and read `DATABASE_URL` in your code, for example with [pgx](https://github.com/jackc/pgx). See [Databases](https://app.dmaap.com/docs/databases).
- **Your own domain:** [Custom domains](https://app.dmaap.com/docs/custom-domains).
- **Deploy on every push:** connect your repository, see [Deploy from GitHub](https://app.dmaap.com/docs/deploy-github).

## License

MIT.
