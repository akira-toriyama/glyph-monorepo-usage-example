# kondate

kondate is a command-line tool and Go library for planning a week of dinners
from a folder of recipe files. It is under construction: neither the library
nor the command-line tool does anything yet.

This repository is a worked example of adopting
[glyph](https://github.com/akira-toriyama/glyph): its commits, pull requests and
releases are the example. It holds several Go modules, and each module is
released with versions of its own.

## Modules

Each directory below is one Go module.

| Directory | What it is |
|---|---|
| [recipe](recipe) | the library for reading, writing and scaling recipe files |
| [cmd/kondate](cmd/kondate) | the `kondate` command-line tool |

## License

[MIT](LICENSE)
