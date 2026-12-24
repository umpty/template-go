<img src=".github/logo.svg" width="72" height="72" alt="">

# template-go

Starting point for umpty Go projects.

The template itself is not published on Homebrew.

## Install and update

Linux and macOS:

```sh
curl -fsSL https://raw.githubusercontent.com/umpty/install/main/install.sh | sh -s -- template-go
```

Windows:

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/umpty/install/main/install.ps1))) -Name template-go
```

Run the same command again to update. With Homebrew: `brew install umpty/tap/template-go` and `brew upgrade`.

## Usage

```sh
template-go
```

## Development

```sh
make check
```

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

[MIT](LICENSE)
