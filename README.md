# xml-tui

`xml-tui` is a terminal UI for browsing Microsoft Project XML (MSPDI) files as tables.

It opens an MSPDI `.xml` file, splits it into tables (Project, Tasks, Resources,
Assignments, Calendars, PredecessorLinks, Baselines, …) and lets you scroll
through rows and columns in a dataframe-style view.

## Install

From this repo:

```bash
go install ./cmd/xmlv
```

This installs the binary as:

```bash
~/go/bin/xmlv
```

## Run

```bash
xmlv /path/to/file.xml
```

You can also run it without installing:

```bash
go run ./cmd/xmlv /path/to/file.xml
```

## Controls

- `tab` / `shift+tab`: switch tables
- `j` / `k`: move up and down
- `h` / `l`: scroll left and right
- `H` / `L`: jump horizontally
- `pgup` / `pgdn`: page up and down
- `g` / `G`: jump to top or bottom
- `/`: search rows in the current table (`n` / `N` for next/prev match)
- `t`: filter the table list
- `u`: check for an `xmlv` update
- `?`: toggle help
- `q`: quit

## Notes

- The MSPDI parser is local to this repo and does not import Syncify.
- The viewer reads MSPDI elements directly: `<Project>`, `<Tasks>/<Task>`,
  `<Resources>/<Resource>`, `<Assignments>/<Assignment>`, `<Calendars>/<Calendar>`,
  plus nested `<PredecessorLink>` and `<Baseline>` entries which are flattened
  with their parent's key columns.
- Unknown elements are silently dropped, so partial or schema-extended MSPDI
  files still open cleanly.
