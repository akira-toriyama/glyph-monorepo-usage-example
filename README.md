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
| [calendar](calendar) | the library for writing planned dinners as a calendar file |
| [cmd/kondate](cmd/kondate) | the `kondate` command-line tool |

## The glyph example

[`glyph.toml`](glyph.toml) declares each module as a line: a series of
versions with tags of its own, such as `recipe/v1.0.0`. A commit moves every
line whose files it touches, and a file outside every module, such as this
README, belongs to no line. The pull requests below were merged by squash.
Each has a merge-preview comment that says, for each line, what merging it
does to the version. Each release below was a draft that glyph rewrote on
every push to `main` until the draft was published.

### Adoption

- [`glyph.toml`](glyph.toml) holds the commit grammar, written by
  `glyph init --gemoji`, and one `[[packages]]` entry for each module. It
  declares no root package.
- Three workflows call glyph:
  [`commit-lint.yml`](.github/workflows/commit-lint.yml) lints the commit
  messages, [`version-preview.yml`](.github/workflows/version-preview.yml)
  posts the merge-preview comment and writes the sigil of the pull request's
  title, and [`release.yml`](.github/workflows/release.yml) writes a draft
  release for each line. Each pins a release tag of glyph.
- The repository settings allow only squash merges, as `glyph doctor`
  recommends.
- [295118f] scaffolds `recipe` and `cmd/kondate`, [5c32d6e] adds
  `glyph.toml`, and [842adf6] adds the three workflows. These commits were
  pushed straight to `main`, each with the sigil `=`, so no release was
  drafted.
- No line needed a baseline tag. With no tag on a line, glyph reads the whole
  history when it drafts the line's release. The release run warned about
  each line without a tag, and for `planner` it offered a baseline tag,
  which nobody cut.
- [#1] is the first pull request. Its `^` commit drafted [recipe/v0.1.0],
  whose notes have no compare link because no earlier tag of `recipe`
  exists. [#4] did the same for `cmd/kondate`, with [cmd/kondate/v0.1.0].

### Lines

- [#7] adds the `planner` module and its `[[packages]]` entry, with `=`
  only. The merge preview of glyph v8.0.1, which the workflows pinned then,
  read `glyph.toml` from `main`, where `planner` was not declared yet. So the
  first commit that moves `planner` waited for the next pull request.
- [#8] moves two lines. Its merge-preview comment opens with one line for
  `recipe` and one for `planner`, and its merge drafted a release for each.
  Only [recipe/v0.2.0] was published then. The draft of `planner` stayed,
  [#9] added to it, and it was published as [planner/v0.1.0].
- [#19] adds the `calendar` module, its `[[packages]]` entry and its first `^`
  commit in one pull request. The merge preview of glyph v8.1.1, which the
  workflows pinned by then, read the `glyph.toml` that the merge leaves. So
  the merge-preview comment names the first version of the line,
  [calendar/v0.1.0].
- glyph does not follow the dependencies between the modules. [#5] fixes
  `recipe`, and [#6] brings the fix to `cmd/kondate` by moving the
  requirement in `cmd/kondate/go.mod` to [recipe/v0.1.1]: its `~` gave
  [cmd/kondate/v0.1.1]. [#13] moves the requirement to [recipe/v1.0.0]
  with `=`, because a user of the command sees no change.

### Pull requests

- [#8] holds five commits: a refactor (`=`) and a main line (`^`) for
  `recipe`, the planner library (`^`), a fix for a bug in recipe/v0.1.1 (`~`), and
  documentation (`=`). On `main`, the squash left one subject: the pull
  request's title, with `^` and no scope, as it moves two lines. The notes
  of [recipe/v0.2.0] still list the fix under Fixes, because glyph reads the
  commits inside each pull request.
- [#11] holds a `~` commit that brings the fix of recipe/v0.2.0 to
  `cmd/kondate` and a `^` commit that adds the plan command. The notes of
  [cmd/kondate/v0.2.0] list one under Fixes and the other under Features.
- The title of [#19] was written with `?` where its sigil goes. The
  merge-preview job replaced the `?` with `^`, the highest sigil among the
  three commits. The timeline of #19 shows the change of title, and the end of
  the merge-preview comment names the two sigils.
- The merge-preview comment of [#5] says that merging raises the patch
  version of `recipe`. The one of [#3] says that merging moves nothing.

### A refused commit

- [#9] adds `planner.PlanAfter`, and [#10] reverts it. GitHub wrote the
  revert commit as `Revert ":sparkles:(planner)^ add PlanAfter to plan days that follow a known d…"`,
  cutting the reverted subject short, and the lint job refused it: the
  message cannot say whether a published release offers the feature that
  the revert commit removes. The author's comment on #10 shows the refusal,
  the `git tag --contains` that listed planner/v0.1.0, and the reworded
  subject, `:rewind:(planner)! Revert "…"`.
- The `!` gave [planner/v0.2.0]: below 1.0.0, a `!` raises the minor
[calendar/v0.1.0]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/releases/tag/calendar/v0.1.0
  version. A program that calls `PlanAfter` builds against planner/v0.1.0
  and not against planner/v0.2.0.

### Releases

- [recipe/v0.1.1] and [cmd/kondate/v0.1.1] are patch releases, from the `~`
  of [#5] and [#6].
- [recipe/v0.2.0] and [cmd/kondate/v0.2.0] are minor releases.
- [planner/v0.2.0] comes from the `!` of [#10].
- [recipe/v1.0.0] comes from [#12]: a `!` that removes `ScaleAmount`, and a
  `%` that declares `recipe` stable.
- A `Co-authored-by:` trailer adds `with` and the co-author's name to the
  commit's line in the notes, as in [recipe/v0.1.1].

### What glyph does not need

- [`CLAUDE.md`](CLAUDE.md) tells Claude Code how to write commits, pull
  requests and releases here: what glyph checks, and the judgments that it
  cannot check, such as which line a commit should move. glyph does not read
  it. [#2] added it.
- [`test.yml`](.github/workflows/test.yml) runs the tests of every module,
  and [`dependabot.yml`](.github/dependabot.yml) asks Dependabot for weekly
  updates of the dependencies of `recipe`. [#3] added both.
- The `CodeQL` and `Analyze (actions)` checks on pull requests come from
  GitHub code scanning.
- Automation opens two kinds of pull request. Dependabot's pull requests
  update the dependencies of `recipe`. Their commits carry no sigil:
  `exclude_authors` in `glyph.toml` keeps them out of the lint and the
  version, and the next release of `recipe` lists them under Dependencies.
  Pull requests titled `:arrow_up:(ci)= pin glyph vX.Y.Z (…)` change the
  release tag of glyph that the three workflows pin.

[295118f]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/commit/295118f08594aad426c874b7f5ac6ce7b033c1b7
[5c32d6e]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/commit/5c32d6e5e01622542bf90abccde4012883645fed
[842adf6]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/commit/842adf685401e35b0bb4fcc2060465375d6d7982
[#1]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/pull/1
[#2]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/pull/2
[#3]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/pull/3
[#4]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/pull/4
[#5]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/pull/5
[#6]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/pull/6
[#7]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/pull/7
[#8]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/pull/8
[#9]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/pull/9
[#10]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/pull/10
[#11]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/pull/11
[#12]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/pull/12
[#13]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/pull/13
[#19]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/pull/19
[recipe/v0.1.0]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/releases/tag/recipe/v0.1.0
[recipe/v0.1.1]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/releases/tag/recipe/v0.1.1
[recipe/v0.2.0]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/releases/tag/recipe/v0.2.0
[recipe/v1.0.0]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/releases/tag/recipe/v1.0.0
[planner/v0.1.0]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/releases/tag/planner/v0.1.0
[planner/v0.2.0]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/releases/tag/planner/v0.2.0
[cmd/kondate/v0.1.0]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/releases/tag/cmd/kondate/v0.1.0
[cmd/kondate/v0.1.1]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/releases/tag/cmd/kondate/v0.1.1
[cmd/kondate/v0.2.0]: https://github.com/akira-toriyama/glyph-monorepo-usage-example/releases/tag/cmd/kondate/v0.2.0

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

## The calendar library

```sh
go get github.com/akira-toriyama/glyph-monorepo-usage-example/calendar@latest
```

```go
now := time.Now()
file, err := calendar.Format([]string{"Oyakodon", "Nikujaga"}, now, now)
```

`Format` returns the text of an iCalendar file ([RFC 5545]), the format in which
calendar programs exchange events. The file holds an all-day event for each
dinner: the first is on the date of the second argument, and each later one is
on the day after the one before it. The last argument is the time that the file
records as the time its events were written.

- An event does not mark its day as busy.
- The UID of an event depends on its date alone, so two files give the event of
  the same date the same UID.
- `Format` takes the names of the dinners, so the calendar module requires
  neither the recipe module nor the planner module.

[RFC 5545]: https://www.rfc-editor.org/rfc/rfc5545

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
