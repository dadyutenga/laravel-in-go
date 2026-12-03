@AGENTS.md

## Running Checks on This Machine

These notes apply to Claude on this workstation; agents elsewhere can skip them.

- Static checks (`gofmt`, `go vet`, `npm run types:check`, `npm run check`) run on the host.
- `go test` runs only in `testvm`. Follow `~/.claude/testvm.md` to start, reset, and shut it down, and ask the user before resetting a VM that is already running.
- The `laravel-go-ready` snapshot (made 2026-12-03) already has Go 1.27.4 and PostgreSQL set up as below. If the VM is free, revert to it rather than `clean`. To rebuild it, for example when the host's `go version` moves on (Debian's own Go is too old), run this from `clean`:

  ```sh
  ssh testvm 'sudo apt-get update && sudo apt-get install -y curl ca-certificates postgresql'
  ssh testvm 'curl -fsSL https://go.dev/dl/go1.27.4.linux-amd64.tar.gz | sudo tar -C /usr/local -xz'
  ssh testvm "sudo -u postgres psql -c \"ALTER USER postgres PASSWORD 'postgres'\" && sudo -u postgres createdb laravel"
  ```

  Then shut the VM down and save a `laravel-go-ready` snapshot so later runs skip this.
- Copy the source without `node_modules`, the built `app` binary, or the real `.env`. Tests generate their own `APP_KEY`, so the VM needs no secrets:

  ```sh
  tar --exclude=./node_modules --exclude=./app --exclude=./.env -czf - . | ssh testvm 'rm -rf ~/backend2 && mkdir ~/backend2 && tar -xzf - -C ~/backend2'
  ssh testvm 'cd ~/backend2 && PATH=/usr/local/go/bin:$PATH DATABASE_URL=postgres://postgres:postgres@127.0.0.1/laravel go test ./...'
  ```
