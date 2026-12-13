# mdserve

A small local web server that renders the Markdown files of a folder nicely.
Styles, scripts and Mermaid are embedded in the binary: just run it.

> [!IMPORTANT]
> **This project was written by an LLM** (large language model): the Go code, the
> JavaScript, the styles and the documentation (2026), at the request of Guillaume
> Delhumeau.

![mdserve showing a folder of notes: file list, rendered page and table of contents](docs/screenshot.png)

## Installation

Requires [Go](https://go.dev/) 1.25.3 or later.

```bash
git clone https://github.com/gdelhumeau/mdserve.git
cd mdserve
go build
```

## Usage

```bash
./mdserve                      # the current folder
./mdserve ~/notes              # another folder
./mdserve -port 9000 ~/notes   # another port
./mdserve -open=false          # do not open the browser
./mdserve -lang fr             # force the interface language (en, fr)
```

The server listens on `http://127.0.0.1:8765/`, or on the next free port if that one is taken.
Stop it with `Ctrl+C`.

The interface is in French if your locale is French, in English otherwise. The locale is read
from `LC_ALL`, `LC_MESSAGES` or `LANG`, or from the system settings on macOS if none is set.

## Features

- List of `.md` and `.markdown` files, subfolders included, with a filter (`/` shortcut)
- Table of contents for pages with three headings or more
- GitHub Flavored Markdown (tables, task lists…) and footnotes
- Obsidian / GitHub style callouts (`> [!info] Title`)
- [Mermaid](https://mermaid.js.org/) diagrams
- Automatic reload when a file changes
- Light or dark theme following the system, mobile-friendly layout

## Limits and security

- The server only listens on the local machine and has no authentication.
- HTML inside Markdown files is rendered as is, scripts included: only use it on files
  you trust.
- Hidden files and folders are not served. `node_modules` and `Library` folders are left
  out of the list.
- The scan stops at a limited subfolder depth and at 5,000 files.

## License

[MIT](LICENSE). `static/mermaid.min.js` is [Mermaid](https://github.com/mermaid-js/mermaid)
11.4.1, under its own [MIT license](THIRD_PARTY_LICENSES.md).
