# gosort-lite starter

Write your code in **`gosort.go`** only. The other Go files are replaced with
these originals during grading.

| File | What it is |
|------|------------|
| `gosort.go` | The 7 functions you write, plus your name constants. |
| `given.go` | `SortChunk`: sorts one chunk. Do not edit. |
| `main.go` | Runs your functions and prints every step. Do not edit. |
| `public_test.go` | Sample tests, named by grade (`TestG4_...` to `TestG10_...`). |
| `numbers.txt` | Example input for `go run . numbers.txt`. |

```sh
go test -race .                # run all sample tests
go test -race -run TestG6 .    # only the grade-6 tests
go run . -r 20                 # sort 20 random numbers and show the steps
go run . numbers.txt           # sort the numbers in a file
gofmt -w gosort.go             # format your code (needed for grade 10)
```

Grading runs more tests than these, so follow the rules in the assignment, not just the samples.
