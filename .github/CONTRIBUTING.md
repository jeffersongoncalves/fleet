# Contributing

Contributions are welcome and accepted via pull requests on GitHub.

## Guidelines

- Format with `gofmt -w .` before committing.
- Keep `go vet ./...` clean.
- Add tests for any new behaviour and make sure the suite passes: `go test ./internal/...`.
- Frontend: `pnpm --dir frontend exec svelte-check` must report no errors or warnings.
- One feature/fix per pull request, with a clear description.
- Use [Conventional Commits](https://www.conventionalcommits.org/) for commit
  messages (`feat:`, `fix:`, `docs:`, `test:`, `chore:`, `refactor:`).

**Happy coding!**
