# Green Stage Checklist

- Format all changed Go files.
- Check the diff for whitespace errors.
- Ensure all new comments are in English.
- Run `go vet ./...`.
- Regenerate documentation.
- Regenerate the site output.
- Run the full test suite.
- Commit and push only after every gate is green.
