# How to contribute

Thank you for helping. You do not need to write code.

## Ways to help

- **Test another tablet or system version.** This is what the project needs most. Read [Before you start](docs/setup/1-before-you-start.md), follow the [device tests](docs/technical/device-tests.md) and [report the result](docs/technical/testing.md#report-a-test).
- **Tell us where a guide confused you.** If you got lost, the guide is wrong, not you.
- **Fix or improve the code.** Read below.

## Never share private information

Issues and pull requests are public. Do not include notebooks, document names, passwords, the web app URL or `config.json`.

## Changing the code

1. For anything larger than a small fix, open an issue first to agree on the idea.
2. Read [Development](docs/technical/development.md) for the standards and how to build.
3. Make sure these pass:

   ```sh
   gofmt -l .
   go vet ./...
   go test -race ./...
   (cd receiver && npm test)
   ./scripts/test.sh
   ```

4. Add a test for what you change.
5. Use a [Conventional Commits](https://www.conventionalcommits.org) message, such as `fix: keep empty folders`.
6. Say in the pull request what you tested on a real tablet, with its model and system version, and what you did not.

A change must not let the program write to the notes, delete a backup or ask Google for more access. If you think one of these is necessary, open an issue to discuss it first.

By contributing, you agree that your work is published under the [MIT license](LICENSE).
