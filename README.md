# LEAGUE

LEAGUE is a small web service for square matrices. You upload a CSV file and choose one of five operations: echo, invert, flatten, sum or multiply. A page in the browser does the same.

It is also a small example of a Go service on two frameworks: [KYCKR](https://github.com/d31ma/KYCKR) runs the server and [KWYCKR](https://github.com/d31ma/KWYCKR) builds the page. The page uses [DuVay](https://github.com/d31ma/DUVAY) components.

It began as a programming exercise, the "League Backend Challenge". The first version, one Go file with only the standard library, and the text of the exercise are in the git history: `git show 3af9f4c:main.go` and `git show 3af9f4c:README.md`.

## Install

You need:

- [Go](https://go.dev/) 1.27 or newer
- [Bun](https://bun.sh/) 1.4 or newer, and Node.js
- Three programs, built from the `develop` branch of their projects, because there is no release with these features yet:
  - `yckr`, the launcher, from [YCKR](https://github.com/d31ma/YCKR): `cargo build --release --locked -p yckr --bin yckr`
  - `kwyckr` from [KWYCKR](https://github.com/d31ma/KWYCKR): `cargo build --release --locked -p kwyckr-cli`
  - `kyckr` from [KYCKR](https://github.com/d31ma/KYCKR): `cargo build --release --locked -p kyckr-cli --bin kyckr --features shipped`

Put `yckr` on your `PATH`. Tell the scripts of this project where the other two files are:

```bash
export KWYCKR_PATH=/path/to/kwyckr KYCKR_PATH=/path/to/kyckr
```

```bash
bun install
```

## Run

```bash
bun run start
```

Open <http://localhost:8080>. Choose `matrix.csv`, choose an operation, then press **Calculate**.

## Use the service

Send the file in the form field `file`:

```bash
curl -F 'file=@matrix.csv' "localhost:8080/echo"
```

The answer is plain text. For the sample file `matrix.csv`:

| Route | What it does | Answer |
| --- | --- | --- |
| `POST /echo` | returns the matrix | `1,2,3`<br>`4,5,6`<br>`7,8,9` |
| `POST /invert` | swaps rows and columns | `1,4,7`<br>`2,5,8`<br>`3,6,9` |
| `POST /flatten` | returns all values on one line | `1,2,3,4,5,6,7,8,9` |
| `POST /sum` | adds all values | `45` |
| `POST /multiply` | multiplies all values | `362880` |

"Invert" swaps rows and columns. It is not the inverse matrix of mathematics.

A program can also send the text of the file as JSON. Then the answer is JSON too: a string, or an object with a `message` when something is wrong. The page uses this way.

```bash
curl -H 'content-type: application/json' -d '{"content":"1,2\n3,4"}' "localhost:8080/sum"
```

Rules for the file:

- The matrix is square: it has as many rows as columns. There is no header row.
- Every value is a whole number that fits in 64 bits. Spaces around a value are fine.
- The upload has at most 64 KiB.

A file that breaks a rule gets the status `400` and one line that says what is wrong, for example `invalid matrix: invalid integer at position [1,0]: a`. An upload that is too large gets `413`.

The results of `sum` and `multiply` are exact, also when they do not fit in 64 bits. The service never opens a file on the server: it reads only the content that you send.

## Test

```bash
bun run test
```

This runs the Go tests of the matrix code and the unit tests of the page and the server. Then it starts the app and calls every route.

The matrix code is plain Go. You can test it without the other tools:

```bash
cd server/packages && go test ./...
```

The browser test needs Chromium once:

```bash
bunx playwright install chromium
```

```bash
bun run test:browser
```

## Project layout

| Path | Content |
| --- | --- |
| `server/packages/matrix/` | the matrix code and the reading of the upload, plain Go |
| `server/controllers/`, `server/services/` | the five routes on KYCKR |
| `server/application.json` | the address, the port and the size limit |
| `client/` | the page, its components and its service |
| `tests/` | tests that use the running app |
| `vendor/duvay/`, `ui/` | the DuVay source and the copied `w-alert` component |
| `scripts/yckr.ts` | calls `yckr` with your local builds |
| `scripts/duvay.mjs` | builds the DuVay files in `client/shared/assets/duvay` (`bun run duvay`) |

## State

This is a finished example, not a product. All five routes and the page work, and the tests above pass on macOS. It has no sign-in and no data store, and nothing deploys it. Linux and Windows are not tested. The tools it needs have no release yet, so you build them from source.

## Contribute

See [CONTRIBUTING.md](CONTRIBUTING.md), [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) and [SECURITY.md](SECURITY.md).

## Licence

[MIT](LICENSE). The start code of the exercise (the first web server with the `/echo` request, the task text and `matrix.csv`) came with the League Backend Challenge. DuVay has its own MIT licence in `vendor/duvay/LICENSE`.
