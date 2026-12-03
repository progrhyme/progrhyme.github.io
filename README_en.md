# progrhyme's site

[日本語](README.md)

Source of <https://progrhy.me>, the personal website of progrhyme.

## Layout

- `data/`: Content of the page (YAML)
- `src/`: Template, CSS, JavaScript, images and icons
- `cmd/sitegen/`: Go program that generates the site from `data/` and `src/`
- `site/`: Output directory (not tracked by Git)

## Development

You need [Go](https://go.dev/) and GNU Make. See `go.mod` for the Go version.

```sh
make build   # Recreate site/ and generate the site
make test    # Run go vet and go test
make clean   # Remove site/
```

Open the generated `site/index.html` in a browser to check it.

To change the content, edit the YAML files in `data/`. In descriptions, `**...**` is shown as emphasized text.

## Publishing

The site is deployed to GitHub Pages by a GitHub Actions workflow (`.github/workflows/deploy.yml`).

## Credits

- The design is based on [Grayscale](https://startbootstrap.com/theme/grayscale), a theme by [Start Bootstrap](https://startbootstrap.com/) (MIT License).
- Icons are from [Font Awesome Free](https://fontawesome.com/) ([CC BY 4.0](https://fontawesome.com/license/free)).

## Copyright

Copyright &copy; progrhyme 2018-2026
