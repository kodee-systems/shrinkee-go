# Contributing

Issues and pull requests are welcome.

```bash
gofmt -l .
go vet ./...
go test ./...
```

`gofmt -l .` prints nothing when the tree is formatted. Every exported name has a doc comment, and lines are at most
120 characters.
