# kondate

kondate is a command-line tool and Go library for planning a week of dinners
from a folder of recipe files. It also scales a recipe to another number of
servings.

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
main: chicken

- chicken thigh: 200 g
- egg: 3
- soy sauce: 2 tbsp
- salt
```

- The first line is `#` and the recipe's name.
- `serves:` gives the number of servings that the amounts are for.
- `main:` names the main ingredient. A file may leave the line out, but
  `kondate plan` needs it in every recipe it reads.
- Each `- ingredient: amount` line is one ingredient. The amount may be left
  out, as for the salt above.

Blank lines are skipped. Any line not described above is an error.

The [recipes](recipes) folder holds sample recipe files to try the commands
on.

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

### kondate plan

```sh
kondate plan recipes/*.txt
```

This command prints a dinner for each day of a week, and no two days in a
row share a main ingredient:

```text
day 1: Oyakodon (chicken)
day 2: Saba misoni (mackerel)
day 3: Nikujaga (beef)
day 4: Teriyaki chicken (chicken)
day 5: Saba misoni (mackerel)
day 6: Oyakodon (chicken)
day 7: Nikujaga (beef)
```

- `-days N` plans N days instead of 7, from 1 to 366.
- `-seed N` can give another plan. Without it, the seed is 1.
- The same recipes, `-days` and `-seed` always give the same plan, whatever
  the paths of the files and their order on the command line.

The command plans with the planner library at the version that
[cmd/kondate/go.mod](cmd/kondate/go.mod) requires. The section
[The planner library](#the-planner-library) says which recipe each day takes.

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
(`1.5`) or a fraction (`1/2`), in ASCII or full-width characters. A decimal
may begin with its point (`.5`) when the point is the first character of the
amount or follows white space; after any other character, the point stays
text (`approx.5 g`). The result of the multiplication is a decimal rounded to
two decimal places. It is written in ASCII digits: `２００ｇ` for 2 servings
is `400ｇ` for 4. An amount with no number, such as `a pinch`, is kept as
written.

A recipe's `Main` field holds the ingredient that its `main:` line names, and
is empty when the file has no `main:` line.

## The planner library

```sh
go get github.com/akira-toriyama/glyph-monorepo-usage-example/planner@latest
```

```go
type dish struct{ recipe.Recipe }

func (d dish) MainIngredient() string { return d.Main }

plan, err := planner.Plan(dishes, 7, 1) // dishes is a []dish
```

`Plan` returns a dish for each of the given number of days, and no two days
in a row share a main ingredient. It takes any type with a `MainIngredient`
method, so the planner module does not require the recipe module.

- Each day takes one of the dishes that the plan has used least so far,
  among those that do not share the main ingredient of the day before.
- The last argument is a seed. Another seed can give another plan, and the
  same dishes in the same order, the same days and the same seed always give
  the same plan.
- Two dishes share a main ingredient when `MainIngredient` returns the same
  text. A plan of two or more days needs at least two main ingredients among
  its dishes.

## Versions

Each module has versions of its own, with tags such as `recipe/v1.0.0`, and
each version says what a user of that module can expect:

- Below 1.0.0, a minor version may change or remove what an earlier version
  offered.
- From 1.0.0 on, only a new major version changes or removes what a user of
  the module relies on: for `recipe`, its exported names and the recipe file
  format. A minor version adds to them, and a patch version fixes them.
- Each major version from 2 on has a module path of its own, ending in `/v2`
  and so on, as Go modules require.

## License

[MIT](LICENSE)
