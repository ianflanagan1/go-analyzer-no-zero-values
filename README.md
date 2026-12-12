# go-analyzer-no-zero-values

A Go analyzer that reports code that makes the zero value of a type the module declares, except as a result returned beside a failure.

## What it reports

A project type is a named type declared in the module being analyzed. Built-in, standard-library and other modules' types, pointers and struct types with no fields (which have only one value) are exempt. No type is exempt for having a meaningful zero: a value of it that equals zero comes from the type's factory function, like any other value. A type *holds* a project zero when it is a project type; a type parameter that a type holding one may instantiate; an unnamed pointer to either, through any number of pointers (`*Server`, `**Server`, `*T`), whose zero is `nil`; an array of one or more of them; or an unnamed struct with a field that holds one. Pointers to built-in, standard-library and other modules' types, and to struct types with no fields, hold none.

A type parameter may be instantiated with a project type unless its constraint's type set rules every one out. `any`, `comparable`, a constraint of methods alone, and any constraint with a `~` term (`~int`, `cmp.Ordered`) allow one, since `~int` admits `Port`. `int | string`, `int | thirdparty.Port` and `interface{ ~int | ~string; int }` don't, since only the types they list, which hold no project zero, can instantiate them. Generic code doesn't know what instantiates it, so `var zero T`, `make([]T, n)`, `new(T)`, `T(0)` and `m[k]` of a `map[K]T` are reported as they would be for `Server`, with the same exceptions.

It reports:

- **An expression that is the zero value of a project type**: an empty struct or array literal, `T{}` or `&T{}`; a literal zero converted to the type, `Port(0)`, `LogLevel("")`, an untyped `0` passed to a `Port` parameter, `var p Port = 0`; and `nil` given to a named interface, func, slice, map or pointer type, or to a pointer to a project type, as an assignment, argument, conversion `(*Server)(nil)`, literal element or field, channel send or return.
- **A literal that leaves out a field or array element that holds a project zero**: `Server{Host: h}` leaves out `Port`; `[3]Port{1}` leaves out two elements.
- **`var x T`, `new(T)` and a named result**, where `T` holds a project zero.
- **`make([]T, n)`** where `T` holds a project zero and `n` isn't the constant `0`.
- **A map index read without comma-ok**, `m[k]`, `m[k].Field` or `m[k]++`, where the map's values hold a project zero.
- **A package-level error variable that may be nil**: one whose initial value isn't proved non-nil (below), `var errUnset error` and `var errMade = check()` among them, or that code assigns to. Returning a sentinel beside a zero value is allowed only because a sentinel is never nil.

So a nil `*Server` is reported wherever it is made: `var p *Server`, `return nil` and `return nil, nil`, `Holder{Name: n}` leaving out a `*Server` field, `make([]*Server, n)`, `[2]*Server{}`, a named `*Server` result and `m[k]` of a `map[string]*Server`. To report that something is absent, return `(T, bool)`, never a nil pointer. `new(T)` and `&T{}` make pointers that aren't nil.

These pass:

- An empty literal, literal zero, `nil` or map index that is a result operand of a `return`, other than the last, beside an `error` proved non-nil (below) or a literal `false` ok: `return Server{}, errors.New("…")`, `return nil, err` inside `if err != nil` or after `if err == nil { return … }`, `return (Server{}), false`, and `return nil, false` for a `*Server`. A local `var zero T` used only that way passes too. `return Server{}, nil` and `return Port(0), true` are reported. So is `return Server{}, err` where nothing proves `err` non-nil, such as `err := doThing(); return Server{}, err`: a nil `err` there would hand the caller a zero value as a success, which go-analyzer-no-result-read-on-failure lets the caller read. Its message says how to prove the error non-nil: `zero model.Server beside err, an error not known to be non-nil here: test err != nil before this return, and return the zero value only where it holds, or return a new error from errors.New or fmt.Errorf, …`.
- A declared constant, where it is declared and where it is used, so an enum whose first variant is `0` (`LevelDebug Level = iota`) passes.
- An empty slice or map literal, `Names{}`, which isn't the zero value, `nil`.
- Comparing with a zero constant or `nil`, `p == 0`, `h != nil`, `case 0:`.
- A value given to the blank identifier in a declaration, `var _ Store = memStore{}`.
- Comma-ok reads, `v, ok := m[k]`, and stores, `m[k] = v`.

### Errors proved non-nil

An error operand is proved non-nil when it is:

- a value of a type that isn't an interface, such as `&NotFoundError{}`: an `error` holding it never equals `nil`, even when it is a nil pointer;
- a call to `errors.New` or `fmt.Errorf`;
- a call to a function of the package whose one result is an `error` that every one of its returns proves non-nil, such as `func wrongType(p string) error { return fmt.Errorf(…) }`;
- a sentinel: a package-level error variable of the package whose initial value is proved non-nil and that no code assigns to, or a package-level variable of another package (one in the module is checked by this analyzer where it is declared; one in another module, such as `io.EOF`, is trusted);
- a local variable whose declaration and every assignment give it a value proved non-nil, such as `err := errors.New("…")` followed only by `err = fmt.Errorf(…)`. A declaration with no value (`var err error`), a parameter, an assignment of one of several results (`_, err := f()`), a range clause, a function literal assigning to it or its address being taken leaves it unproved. This takes every definition, not only those that reach the `return`, so it never needs a flow analysis and never trusts one it can't see;
- a local variable that a check, in the same function, proves non-nil where the `return` is:
  - the body of `if err != nil`, or the `else` of `if err == nil`;
  - a case of a switch with no tag whose one expression proves it, `case err != nil:`;
  - in a switch on the variable, `switch err`, a case that lists only errors proved non-nil (`case ErrNotFound, ErrGone:`), or the `default` when another case lists `nil`;
  - after an earlier `if` in a block around the `return` whose condition is false only when the variable is non-nil and whose body always leaves: its last statement is a `return`, `break`, `continue` or a call to `panic`. So `if err == nil { return s, nil }` and `if err == nil { continue }` prove `err` non-nil for the rest of the block.

  The check may be `err != nil`, `errors.As(err, &t)` or `errors.Is(err, sentinel)`, combined with `&&`, `||` and `!` as logic allows: `ok && err != nil` proves it, `ok || err != nil` doesn't, and `if ok || err == nil { return … }` proves it after. The branch, or the rest of the block after an early `if`, must not assign to the variable, and nothing out of sight may: no function literal assigns to it and its address isn't taken. A case entered by `fallthrough` from the one before proves nothing, and no early `if` counts in a function with a `goto`, which could jump past it;
- `errors.Join` of an argument proved non-nil wherever it is, or of local variables that a check proves one of non-nil, such as `errors.Join(a, b)` inside `if a != nil || b != nil`.

A call to any other function that returns `error`, a field (`s.err`) and `errors.Join` of nothing proved aren't proved. `errors.Join` returns nil when every argument is nil, so it is proved only through an argument.

A package-level sentinel is proved by what this analyzer sees rather than by its name: in its own package, its initial value must be proved non-nil and no code may assign to it, and anything else is reported where it is declared, so a sentinel of another package in the module was checked there. Requiring an `Err` prefix would add nothing that check doesn't, and would refuse `io.EOF`. [go-analyzer-no-cross-package-global-assignment](https://github.com/ianflanagan1/go-analyzer-no-cross-package-global-assignment) stops another package assigning to it. A variable of another module, such as `io.EOF`, is trusted, since no analyzer here reads its code.

[go-facts-proven-failures](https://github.com/ianflanagan1/go-facts-proven-failures) proves all of this, for this analyzer and for [go-analyzer-no-value-construction-outside-parse-function](https://github.com/ianflanagan1/go-analyzer-no-value-construction-outside-parse-function), which allows a zero value beside a failure under exactly these conditions. Its README lists the known gaps in what it proves.

It reports in test files too, and doesn't report a result beside a failure being read: [go-analyzer-no-result-read-on-failure](https://github.com/ianflanagan1/go-analyzer-no-result-read-on-failure) does.


## Running

```sh
go get -tool github.com/ianflanagan1/go-analyzer-no-zero-values/cmd/go-analyzer-no-zero-values
go tool go-analyzer-no-zero-values ./...
```

- **The pattern `./...`** reads the module's own packages. Its dependencies' types aren't the project's, so `all` would only check them against their own module.
- **Test files** are read too; their zero values are reported like any other. Add `-test=false` to leave them out.

It reads one build: the platform and build tags it runs with. Run it once for each build the program has.

It exits with status 3 when it reports anything.

## Developing

Run `devbox run -- task setup` once after cloning: it turns on the git
pre-commit hook in `.githooks/`. Before each commit the hook runs `task
pre-commit`, which applies the fixers (formatting, imports, `go mod tidy`),
then runs vet, golangci-lint, the custom analyzers and the unit tests, as
[go-preset-ianf-strict-2](https://github.com/ianflanagan1/go-preset-ianf-strict-2)
gives them, and adds the fixers' changes to the commit. Stage everything
first (`git add -A`): the hook refuses a commit that leaves changes unstaged
or files untracked. `devbox run -- task check` is CI's version: it changes
nothing, and fails where a fixer would change a file. `devbox run --
task --list` lists the rest.

To run parallel Claude Code sessions, each in its own worktree, start each with
`task agent:start` from the repository root. That needs the agent-worktrees
repository checked out at `~/projects/agent-worktrees`; the other tasks work
without it.
