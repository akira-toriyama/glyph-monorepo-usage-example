# CLAUDE.md — glyph-monorepo-usage-example

This repository builds kondate, the program its README describes, as several
Go modules. It is also a worked example of adopting
[glyph](https://github.com/akira-toriyama/glyph) in a repository that releases
each module with versions of its own: people and agents study its commits,
pull requests and releases. glyph computes each version and each release note
from the sigils in the commit subjects, so a wrong sigil makes a wrong
release. For how glyph works, read its README at the tag that the workflows in
`.github/workflows/` pin.

`glyph.toml` declares each Go module as a `[[packages]]` entry, and each entry
is a line: a series of versions with tags of its own, such as `recipe/vX.Y.Z`
for the module in `recipe`. A commit with a version sigil, which is `~`, `^`,
`!` or `%`, moves every line whose files it touches: the sigil decides how far
the line's next version goes up. A file outside every module is a shared file
and belongs to no line: the README, `glyph.toml` and the workflows are shared
files.

## What glyph checks

glyph checks each rule on this list. When a check refuses, read the refusal:
it says what to do. Add nothing to this file for a rule on this list.

- The commit grammar is `glyph.toml`. Before every push, run
  `glyph lint --range origin/main..HEAD`: the pre-push hook blocks only a push
  to `main`, and changes reach `main` here through pull requests.
- Run `glyph hook install` once in each clone. The commit-msg hook then lints
  each message as you write it.
- When a pull request holds two or more commits besides merge commits, the
  squash lands its title as the subject on `main`, and the lint job judges the
  title against the grammar.
- The lint refuses a commit with a version sigil that touches only shared
  files, unless its scope names a line: `:memo:(recipe)~ …`. It also refuses a
  commit whose scope names one line while its files belong to another.
- The lint refuses three subjects that git writes for a revert: a
  `Revert "…"` of a `^` commit, a `Revert "…"` whose quoted text does not
  begin with a subject that the grammar accepts, and the placeholder that
  `git revert --reference` writes. A revert you word yourself is an ordinary
  commit.
- The lint refuses `fixup!`, `squash!` and `amend!` commits; the commit-msg
  hook only warns about them. Run `git rebase --autosquash origin/main` before
  you push.
- `GITHUB_TOKEN="$(gh auth token)" glyph doctor` checks the repository's merge
  settings and the permissions and inputs of each workflow that calls glyph.
  It also checks that every `uses:` of glyph pins a release tag, that the
  directory of every `[[packages]]` entry exists, and whether the hooks are
  current and fire.
- The release run refuses to draft a version of a line when that version is
  not above every published release of the line.

## What glyph cannot check

No tool checks these, so each is yours to get right. Add to this list when you
meet a judgment it lacks.

- **Choose the sigil as a user of the line sees the change.** A user of a
  library module sees its exported API, and a user of `recipe` also sees the
  recipe file format. A user of `cmd/kondate` sees the commands, their flags
  and their output. `~` fixes something they use, `^` adds something, `!`
  changes or removes something they rely on, and `=` changes none of these:
  documentation, tests and workflows are `=`. Take the gemoji code from
  `glyph emoji`.
- **One sigil counts for every line the commit moves.** A `(recipe)~` commit
  that also touches a file of `cmd/kondate` moves both lines, each by a patch.
  When
  a change is a fix for one line and something else for another, make one
  commit for each line.
- **glyph does not follow the dependencies between the modules.** A change to
  one module reaches the users of another only through the commit that moves
  the requirement in the other module's `go.mod` to the newer version. Choose
  that commit's sigil as a user of the requiring module sees it: `~` when it
  brings them a fix, `=` when they see no change.
- **A commit that touches only shared files is `=`.** No shared file reaches a
  user of any module. The lint accepts a version sigil on such a commit when
  its scope names a line, and does not check that the line changes.
- **A fix to what the same pull request added is `=`.** `~` is for a bug that
  a published release has.
- **The title of a pull request with two or more commits takes the highest
  sigil among them**, in the order `=`, `~`, `^`, `!`, `%`. Its scope names
  the line when the pull request moves one line, and it has no scope when the
  pull request moves two or more lines. The lint checks the title's grammar,
  not its sigil or its scope.
- **A pull request that adds a line holds only `=` commits.** One commit adds
  the module's directory and its `[[packages]]` entry. The first commit that
  moves the line goes in a later pull request: the merge preview reads
  `glyph.toml` from the base branch, where the line is not declared yet, and
  refuses a version sigil on the line's files.
- **Reverting a `^` commit is `!` when a published release of the line offers
  the feature and someone could use it, and `^` otherwise.** The lint's
  refusal says how to list the releases that offer it.
- **When a change and its revert are commits of one pull request, drop both**
  before merging: glyph counts every commit of a pull request.
- **When one release holds a change and its revert, say so in the draft**,
  because the notes list both. Write that remark above the draft's marker
  comment,
  `<!-- glyph: notes written ABOVE this line survive every push; glyph rewrites everything BELOW it -->`.
- **Use `%` only to declare a line stable at 1.0.0.** Below 1.0, a `!` steps
  the minor version and never reaches 1.0.0.
- **A bot's dependency update does not change the version.**
  `exclude_authors` keeps its commit out of the lint and the version, and the
  next release of the line it touches lists it under Dependencies. When users
  need the update in a release, write a commit with a version sigil for it.
- **Merge only when the lint job is green and the merge-preview comment shows,
  for each line, the version change you meant.** `main` has no required
  checks, so nothing stops a merge on red. A version you did not mean comes
  from a wrong sigil, or from a commit that touches a file of a line you did
  not mean to move.
- **Follow CI's verdict over the `glyph` on your machine**, which can be
  another version than the one the workflows pin.

## Rules of this repository

- Commit only changes that belong in kondate. Probes, test runs of glyph and
  throwaway releases go to
  [glyph-monorepo-livefire](https://github.com/akira-toriyama/glyph-monorepo-livefire).
- Never rewrite or delete `main`'s history, a tag or a published release.
  They are the example, and the Go module proxy and checksum database keep
  every version they have fetched.
- Every change is a pull request, merged by squash.
- A commit subject is English, in the imperative mood, starts with a lowercase
  letter, ends without a period and stays within about 72 characters: it
  becomes one entry of the release notes. Reasons go in the body. The lint
  does not check the length.
- Put `Co-authored-by:` trailers together at the very end of the message. The
  release notes credit their names after `with`.
- A pull request's description says in a few lines what the change does and
  why. It has no `SetStatus-task:` footer, which the owner's other
  repositories put at the end of a description: here the footer would link to
  a private repository, and no workflow reads it.
- Pull requests that move the glyph pin or a dependency come from automation:
  merge them as they are, and never move a pin by hand.
- When the lint refuses a commit and you reword it, leave one comment on the
  pull request with the refusal and the fix: the reworded commit replaces the
  refused one in the pull request's commit list.
- Declare every Go module as a `[[packages]]` entry, and declare no root
  package: with a root package, the files of a module that nobody declared
  would move the root line.
- A module requires another module of this repository at a published version:
  run `go get <module>@<version>` in the requiring module. Never commit a
  `replace` directive or a `go.work` file. `go install <package>@<version>`
  refuses a module whose `go.mod` holds a `replace`, and under a `go.work` a
  build passes against a version that no release holds.
- A change that uses a new API of another module waits until the release with
  that API is published. The commit that moves the requirement to that release
  and the change then go in one pull request.
- Create a tag only by publishing a release. A line with no tag needs no
  baseline tag, even when the release run's warning offers one: glyph reads
  the line's whole history, and the line's first published release gives it a
  tag.
- Publish a release only when you are asked to, and only the line you are
  asked for. Each line has a draft of its own, with a tag such as
  `recipe/v0.1.1`.
  1. Run `gh release view <tag> --json tagName,isDraft,targetCommitish,body`,
     and check that the target is the head of `main`.
  2. Run `gh release edit <tag> --draft=false`.
  3. Run `git fetch --tags`, and check that the tag exists.
- In a draft, write only above the marker comment. Leave the tag and
  everything below the marker as glyph wrote them.
- When the README links to this example's history, it links only to what does
  not change: merged pull requests, published tags and commits. It never
  states the current version, a draft or a count.
