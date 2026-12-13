# kondate

kondate is a command-line tool and Go library for planning a week of dinners
from a folder of recipe files. It is under construction: so far, it reads a
recipe file and scales the recipe to another number of servings.

This repository is a worked example of adopting
[glyph](https://github.com/akira-toriyama/glyph): its commits, pull requests and
releases are the example. It holds several Go modules, and each module is
released with versions of its own.

## Modules

Each directory below is one Go module.

| Directory | What it is |
|---|---|
| [recipe](recipe) | the library for reading, writing and scaling recipe files |
| [planner](planner) | the library for planning the dinners of consecutive days |
| [cmd/kondate](cmd/kondate) | the `kondate` command-line tool |

## Install

```sh
go install github.com/akira-toriyama/glyph-monorepo-usage-example/cmd/kondate@latest
```

## Recipe files

A recipe file holds one recipe:

```text
# Oyakodon
serves: 2

- chicken thigh: 200 g
- egg: 3
- soy sauce: 2 tbsp
- salt
```

- The first line is `#` and the recipe's name.
- `serves:` gives the number of servings that the amounts are for.
- Each `- ingredient: amount` line is one ingredient. The amount may be left
  out, as for the salt above.

Blank lines are skipped. Any line not described above is an error.

The [recipes](recipes) folder holds three recipe files to try the commands on.

## Commands

### kondate scale

```sh
kondate scale -serves 4 recipes/oyakodon.txt
```

This command prints the recipe in `recipes/oyakodon.txt` for 4 servings, in
the recipe file format. To scale the recipe, the command uses the recipe
library at the version that [cmd/kondate/go.mod](cmd/kondate/go.mod) requires.
The section [The recipe library](#the-recipe-library) says how an amount is
scaled.

## The recipe library

```sh
go get github.com/akira-toriyama/glyph-monorepo-usage-example/recipe@latest
```

```go
r, err := recipe.Load("oyakodon.txt")
if err != nil {
	log.Fatal(err)
}
fmt.Print(r.Scale(4))
```

`Load` reads a recipe file. `Scale` returns the recipe for another number of
servings, and printing a recipe writes it in the recipe file format. The first
number in each amount is multiplied, and the text around it is kept: `200 g`
for 2 servings is `400 g` for 4. A number is a whole number (`3`), a decimal
(`1.5`) or a fraction (`1/2`), in ASCII or full-width characters. The result
of the multiplication is a decimal rounded to two decimal places. It is
written in ASCII digits: `２００ｇ` for 2 servings is `400ｇ` for 4. An amount
with no number, such as `a pinch`, is kept as written.

## License

[MIT](LICENSE)
