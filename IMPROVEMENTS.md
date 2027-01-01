# goexifgps: audit and roadmap

You implement everything in this file by hand. Each item says **what** is wrong, **why** it
matters, a **hint**, and **how to know you're done**. None of them gives the solution. If a hint
isn't enough, ask Claude for the next hint level (see `CLAUDE.md`).

Work roughly top to bottom. Phase 0 gets you a working toolchain. Phase 1 fixes real bugs. Phase 2
builds the test-data pipeline that will find the bugs nobody has spotted yet.

---

## Phase 0: make it build in 2026

- [ ] **0.1 Add a `go.mod`.** The repo comes from before Go modules, so `go get` no longer installs
  it the way the README says.
  *Hint:* `go help mod init`. Use the import path that `tool/cmdtool.go` already uses.
  *Done when:* `go build ./...` and `go vet ./...` both run cleanly from the repo root.

- [ ] **0.2 Move the CLI to the conventional layout.** Go projects usually put binaries in
  `cmd/<name>/main.go`. *Why:* with that layout, `go install github.com/kurtcoke/goexifgps/cmd/...`
  just works, and you don't need the `sudo cp` step from `tool/README.md`.

- [ ] **0.3 Run `gofmt -l .`.** It will list `format.go` (lines 40–43 are mis-indented, and some
  lines have trailing spaces). Also install `staticcheck` (honnef.co/go/tools) and read every
  warning it gives. Understand each one before you fix it.

---

## Phase 1: correctness bugs (ordered by severity)

- [ ] **1.1 🔴 Southern and western coordinates come out positive.** `parse.go:64` and
  `parse.go:72` use `tag.String()`. In goexif, `String()` is a *display* helper built on
  `MarshalJSON`. For an ASCII tag it returns the value **wrapped in double quotes** (`"W"`, not `W`).
  So the `switch` in `format.go:28` never matches `"S"` or `"W"`. Every photo taken in the Americas
  or the southern hemisphere gets the wrong sign. The commit "Could be that StringVal() was replaced
  with String()" is where this crept in: in 2015 `StringVal()` changed its signature, and
  `String()` looked like the replacement.
  *Hint:* read `func (t *Tag) StringVal()` and `func (t *Tag) String()` in
  `tiff/tag.go` of rwcarlsen/goexif. Compare what each one returns.
  *Learn:* write the failing test **first**. Assert the exact expected coordinate of an image from
  the western hemisphere, watch the test fail, then fix the code. That's test-driven bug fixing.
  *Done when:* a test asserts a negative longitude and passes.

- [ ] **1.2 🔴 The CLI panics on bad input instead of reporting it.** In `tool/cmdtool.go`:
  - Line 19–23: if `os.Open` fails, the code prints a message and carries on with a nil reader.
    Then `exif.Decode` panics.
  - Lines 30–40 only ever compare `err` with `io.EOF`. Any other error (no EXIF, no GPS tag,
    corrupt file) falls through. Then `DecodeGPS(nil)` panics, or an empty line gets printed as if it
    were a location.
  - The exit code is always 0, so scripts can't tell success from failure.
  *Questions to answer yourself:* what does `exif.Decode` return for a PNG? For a JPEG without
  EXIF? Check it, don't guess.
  *Learn:* the idiom is `if err != nil { ...; return/exit }`. Comparing to one specific error value
  is the exception. Look up `os.Exit` and why `main` should return non-zero on failure.

- [ ] **1.3 🟠 `FormatGPS` ignores errors and can produce `NaN`/`+Inf`.** `format.go:14` discards
  the error from `Rat2`. If a tag isn't rational, you divide `0/0`. Many cameras write seconds as
  `0/0` when they have no fix, which also gives `NaN`. Float division by zero doesn't panic in Go: it
  quietly gives you `NaN`, and you print `NaN,NaN` as a "location". If a tag has fewer than 3
  values, `Rat2(i)` indexes out of range and **panics**.
  *Hint:* check `t.Count` before the loop. Return `(float64, error)`. Decide what a zero
  denominator should mean (error? treat as 0?) and write that decision down in a comment.

- [ ] **1.4 🟠 Unknown hemisphere refs are silently accepted.** `RefFormat` treats `""`, `"n"`,
  `"X"` and `"\"W\""` (see 1.1) the same as `"N"`. If it had returned an error for anything that
  isn't N/S/E/W, bug 1.1 would have shown up immediately.
  *Lesson:* fail loudly on input you didn't expect.

- [ ] **1.5 🟡 `float32` loses precision.** `float32` has about 7 significant digits. At
  longitude 121.99… that leaves about 5 decimals, roughly 1 m, and each intermediate division
  rounds again. Use `float64`. Your `TODO.md` already wonders about this. Now you'll be able to
  *measure* it against exiftool (Phase 2).

- [ ] **1.6 🟡 `%v` formatting can produce scientific notation.** `format.go:46`: a value close to
  0, such as `1e-05` near the equator or the prime meridian, prints as `1e-05`, which map tools
  reject. *Hint:* `strconv.FormatFloat` with the `'f'` format, or a fixed `%.<n>f`. Pick `n`
  deliberately (how many decimals do GPS units really give you?).

---

## Phase 1b: idiomatic Go and API design

- [ ] **1.7 Delete dead code.** `parse.go:11-16` declares `Exif` and `FieldName` types that
  nothing uses, and they shadow names from the goexif package, which is confusing.
  (`TODO.md` also mentions `Hasgps.go`, which no longer exists.)

- [ ] **1.8 Use lowercase local variable names.** `F`, `LatVal`, `ExifData`, `Rrr`, `TrueI`. In Go,
  capitalization means *exported*, so capitalized locals read as noise to Go developers. Short,
  lowercase names are the norm: `f`, `lat`, `x`. Read the
  ["Go Code Review Comments"](https://go.dev/wiki/CodeReviewComments) page from start to finish.
  You'll recognise half of this repo in it.

- [ ] **1.9 Name things after intent, not implementation.** `OpenClose` describes what the
  function does internally. Callers care that it *decodes EXIF from a file*. Use `defer f.Close()`
  right after the error check. That's the idiom, and it stays correct when you add early returns.

- [ ] **1.10 Wrap errors with context.** `return nil, err` at `parse.go:47` tells the caller
  "tag not present", but not *which* tag. Learn `fmt.Errorf("…: %w", err)`, `errors.Is`, and
  `errors.As`. goexif also has `exif.IsTagNotPresentError(err)` and `exif.IsCriticalError(err)`.
  Use them to tell "this photo has no GPS" (normal) apart from "this file is broken" (worth
  investigating).
  *Surprise to discover:* `exif.Decode` can return a **usable `*Exif` together with a non-nil
  error**. Read its doc comment. What does your code throw away because of that?

- [ ] **1.11 Return data, not a formatted string.** `DecodeGPS` returns `"lat,long"`. A library
  should return numbers, for example a `struct{ Lat, Long float64 }`, and let the caller format
  them. Formatting belongs in the CLI. *Why:* someone who wants to compute a distance shouldn't
  have to parse your string back into numbers.

- [ ] **1.12 Split the math from the parsing.** `FormatGPS` takes a `*tiff.Tag`, so you can't test
  the degrees/minutes/seconds math without a real image. Pull out a pure function, roughly
  `dmsToDecimal(d, m, s float64) float64`, plus the ref → sign logic. Then table-driven unit tests
  need no image files at all.

- [ ] **1.13 Doc comments.** Every exported identifier gets a comment that starts with its name
  (`// DecodeGPS returns …`). Remove the `// Author` lines (git already records that). Then read
  your own package at `go doc -all .` and see whether it makes sense to a stranger.

- [ ] **1.14 Know your dependency.** goexif already has `(*exif.Exif).LatLong()`. Read it
  (`exif/exif.go`). It does what this library does, and it uses `StringVal()` correctly. Don't
  delete your code: decide what *your* project adds on top. Good answers include the CLI, batch
  mode, precise errors, and output formats. Write that answer at the top of the README.
  `LatLong()` also makes a great **second oracle** for your tests.

- [ ] **1.15 Fix the tests that don't test anything.** In `goexifgps_test.go`:
  - Line 8 ignores `err`, so the test goes on with a nil `*Exif`.
  - `TestDecodeGPS` never calls `DecodeGPS`.
  - No test checks an actual coordinate value. That's why 1.1 slipped through.
  - The no-GPS image `WTgX4.jpg` is never tested (it's commented out).
  - Use `t.Fatalf` when continuing would only panic, and `t.Errorf` otherwise. Learn the difference.
  *Learn:* [table-driven tests](https://go.dev/wiki/TableDrivenTests) and `t.Run` subtests.

- [ ] **1.16 Update the README.** `go get` installs, `godoc.org` (now pkg.go.dev), `try.go` and
  `cmd.go` are all out of date.

---

## Phase 2: test at scale with real-world data

The plan: **collect a corpus, get the expected answers from an independent tool (an "oracle"),
diff your output against it, and sort every disagreement into a bucket.** Each bucket is either a
bug in your code or an odd file you have to handle.

### 2.1 Get a corpus (keep it out of git)

- [ ] Add `testdata/corpus/` to `.gitignore`. Corpora are large, and photos can contain private
  locations.
- [ ] Write your own `scripts/fetch-corpus.sh` that shallow-clones these into `testdata/corpus/`:

  | Source | Why it's useful |
  |---|---|
  | `github.com/ianare/exif-samples` | Curated JPEG/TIFF samples, including a `jpg/gps` folder and some deliberately odd files. Small, so start here. |
  | `github.com/rwcarlsen/goexif` → `exif/samples/` | The regression corpus for *the library you depend on*. These are files that broke goexif in the past. |
  | `github.com/exiftool/exiftool` → `t/images/` | Hundreds of tiny, weird files from many camera makers. Great for edge cases and crashes. |
  | `github.com/drewnoakes/metadata-extractor-images` | Thousands of real camera images, sorted by manufacturer. **Very large**: use `git clone --depth 1 --filter=blob:none --sparse` and `git sparse-checkout set` to fetch only a few makers. |
  | Your own phone photos | The most realistic data, and the most private. Copy them locally and never commit them. |

  *Learn:* `git clone --depth 1`, sparse checkout, and making the script idempotent (safe to run
  twice).

- [ ] **Check hemisphere coverage.** Bug 1.1 only shows up for S and W. Count how many corpus files
  are in each quadrant (exiftool can tell you). If one quadrant is empty, find files for it, for
  example from Wikimedia Commons' geotagged photo categories, or a photo you took on holiday.

### 2.2 Build the oracle

- [ ] Install exiftool (`apt install libimage-exiftool-perl` / `brew install exiftool`). It's the
  reference implementation for EXIF.
- [ ] Produce expected values once and save them next to the corpus (gitignored):
  `exiftool -r -n -json -ext jpg -ext jpeg -ext tif -Composite:GPSLatitude -Composite:GPSLongitude -EXIF:GPSLatitudeRef -EXIF:GPSLongitudeRef testdata/corpus > testdata/corpus/expected.json`
  *Check it yourself:* `-n` gives numbers instead of `37 deg 24' …`. Confirm, on one file you know
  is in the western hemisphere, that the *Composite* longitude is signed and the raw EXIF one isn't.
  Don't trust this command blindly.

### 2.3 Make the CLI batch-friendly

- [ ] Accept several paths and/or a directory (`filepath.WalkDir`), not just one file or stdin.
- [ ] Output **one JSON object per line** (JSON Lines) to stdout: `file`, `lat`, `long`, `status`,
  `error`. Use `encoding/json`, not `Sprintf`. *Why:* the output then becomes data you can process
  with `jq`, or load in a Go program, instead of text you have to scrape. It also gives you the
  filename, which `tool/loop` currently loses.
- [ ] One bad file must not kill the run. Handle errors per file. Also look up `recover()` and use
  it per file so a panic becomes a logged result instead of a crash. Then *fix* each panic it
  catches.

### 2.4 The comparison harness

- [ ] Write a Go test (or a small `cmd/compare` program) that reads `expected.json` and your JSON
  Lines output, and sorts every file into a bucket:
  `match` · `sign-mismatch` · `value-mismatch (>1e-6)` · `we-missed-gps` · `we-invented-gps` ·
  `both-no-gps` · `we-errored` · `we-panicked`.
  Print a count per bucket and a few example files for each.
  *Learn:* comparing floats with a tolerance (`math.Abs(a-b) < eps`), and why `==` on floats
  is a trap.
  *Before fixing:* write down how many `sign-mismatch` you expect, then run it. The prediction is
  part of the exercise.
- [ ] Make the harness skip cleanly (`t.Skip`) when the corpus isn't downloaded, so `go test ./...`
  still works on a fresh clone.

### 2.5 Fuzzing (Go 1.18+)

- [ ] Write a `FuzzDecodeGPS(f *testing.F)` that feeds random bytes to your decode path. Seed it
  with a few corpus images (`f.Add`). Run `go test -fuzz=FuzzDecodeGPS -fuzztime=60s`. Go saves
  every crasher under `testdata/fuzz/`. Turn each one into a regular test case, then fix it.
  Read the [Go fuzzing tutorial](https://go.dev/doc/tutorial/fuzz).

---

## Phase 3: logging that tells you *why* it failed

Right now `tool/loop` sends stderr to `/dev/null`, so every failure disappears. The messages that
do exist ("Error decoding file.") don't say which file, which step, or what value.

- [ ] **3.1 Keep data and diagnostics separate.** Results go to stdout, logs to stderr. You're
  already halfway there. Make it consistent, and remove the `2> /dev/null` in `tool/loop`
  (or replace `loop` entirely with the batch mode from 2.3).
- [ ] **3.2 Use `log/slog`** (stdlib, Go 1.21+) with *structured* fields instead of free-form
  messages: `file`, `stage` (`open` / `decode-exif` / `get-tag` / `parse-rational` / `ref` /
  `format`), `tag`, and the **raw value**. Add a `-v` flag that switches the level to Debug, and
  a `-log-format=json` flag that uses `slog.NewJSONHandler`. Then
  `jq -r .stage logs.jsonl | sort | uniq -c` tells you where most failures happen.
- [ ] **3.3 Log raw values with `%q`.** With `%q`, bug 1.1 would have been obvious on day one: the
  log would show `ref="\"W\""`. Log the rational numerator and denominator pairs before you do any
  math on them.
- [ ] **3.4 Print a summary at the end of a batch run**, with counts per status and per error
  `stage`. Set a non-zero exit code if anything unexpected happened (a crash or an internal error,
  as opposed to "no GPS in this photo").
- [ ] **3.5 Errors carry context, logs carry it out.** Item 1.10 (wrapped errors) and 3.2 work as a
  pair. The library returns rich errors and never logs; the CLI decides what to log. *Question:* why
  shouldn't a library write to stderr on its own?

---

## Reading list (in this order)

1. [A Tour of Go](https://go.dev/tour/) (skim the parts you know)
2. [Effective Go](https://go.dev/doc/effective_go)
3. [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
4. [Errors are values](https://go.dev/blog/errors-are-values) and
   [Working with errors in Go 1.13](https://go.dev/blog/go1.13-errors)
5. [Table-driven tests](https://go.dev/wiki/TableDrivenTests)
6. [Structured logging with slog](https://go.dev/blog/slog)
7. [Fuzzing tutorial](https://go.dev/doc/tutorial/fuzz)
8. The goexif source itself: `exif/exif.go` and `tiff/tag.go`. Reading your dependencies is a skill.
