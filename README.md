# kondate

kondate is a command-line tool and Go library for planning a week of dinners
from a folder of recipe files. It is under construction: so far, the command
scales a recipe to another number of servings, and the planner library plans
the dinners of consecutive days.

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
- `main:` names the main ingredient, as in `main: chicken`. The line may be
  left out. The recipe library reads it; the `kondate` command does not read
  it yet.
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
- `PlanAfter` takes one more argument, the main ingredient of the dinner
  before day 1, and day 1 does not share it. To plan a week that follows
  another, pass the main ingredient of the other week's last day.
- Two dishes share a main ingredient when `MainIngredient` returns the same
  text. A plan of two or more days needs at least two main ingredients among
  its dishes.

## License

[MIT](LICENSE)
