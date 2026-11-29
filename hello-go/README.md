# hello-go

Lab 2 — Go installed and first module running. Prints a greeting and today's date.

## Setup

1. Install the latest stable Go from https://go.dev/dl.
   On Linux:
   ```bash
   sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf go1.25.4.linux-amd64.tar.gz
   echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.profile
   source ~/.profile
   ```
2. Check it in a new terminal:
   ```bash
   go version              # go version go1.25.4 linux/amd64
   go env GOROOT GOPATH    # /usr/local/go and ~/go
   ```
3. Install VS Code with the **Go** extension (Go Team at Google), then run
   **Go: Install/Update Tools** from the Command Palette and select all tools (gopls, dlv, ...).

## Create, run and build

```bash
mkdir hello-go && cd hello-go
go mod init github.com/lokeshchauhan2801/hello-go
go run .          # run without keeping a binary
go vet ./...      # static checks (prints nothing when clean)
go build          # produces ./hello-go
./hello-go
```

Sample output:

```
Hello, I'm Lokesh Chauhan!
Today is Sunday, 29 November 2026.
```
