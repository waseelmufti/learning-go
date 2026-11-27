Because Go has a tiny syntax footprint, you can skip long theory books and start building on day one. Install the current stable release (**Go 1.27**) from `go.dev`, add the official Go extension to your editor, and follow this five-project progression. Each project introduces one core Go concept before moving to the next.

**Build a CLI Number Guessing Game:** Days 1-2.

- **What you build:** A terminal game that generates a random number, reads user guesses, and prints higher/lower hints until you win.
- **Go concepts:** `package main`, variables (`:=`), `for` loops (Go has no `while` keyword), `if/else`, and standard library input/output (`fmt`, `math/rand/v2`, `bufio`).
- **Stretch goal:** Track the number of attempts and add difficulty levels using command-line flags (`flag` package).

**Build a JSON Expense Tracker CLI:** Days 3-5.

- **What you build:** A command-line tool to add expenses (`add --amount 15 --cat food`), list them, and persist data to a local `expenses.json` file.
- **Go concepts:** **Structs** (Go's replacement for classes), **slices** (dynamic arrays), **maps**, `encoding/json` marshaling/unmarshaling, and **explicit error handling** (`if err != nil`).
- **Stretch goal:** Filter expenses by category or month and print a formatted summary table using `text/tabwriter`.

**Build a Concurrent Website Uptime Checker:** Days 6-9.

- **What you build:** A script that reads a list of 20+ URLs and checks their HTTP status codes and response times simultaneously rather than one by one.
- **Go concepts:** **Goroutines** (`go checkURL(...)`), **channels** for safely passing results back to `main`, `sync.WaitGroup`, and `net/http` client timeouts.
- **Stretch goal:** Run the check on a ticker every 30 seconds and log alerts when a site returns a non-200 status.

**Build a RESTful Task API with SQLite:** Days 10-14.

- **What you build:** A backend HTTP service supporting `GET`, `POST`, `PUT`, and `DELETE` endpoints for managing tasks, backed by a lightweight SQLite database.
- **Go concepts:** **Interfaces** (specifically `http.Handler`), Go's built-in method-based routing (`http.NewServeMux`), middleware patterns, `context.Context` for request cancellation, and `database/sql`.
- **Stretch goal:** Add request logging middleware and structured JSON logging with the standard library's `log/slog` package.

**Build a Worker-Pool Image or File Processor:** Days 15-21.

- **What you build:** A service or CLI that watches a folder (or accepts uploads) and processes files—such as resizing images or parsing text logs—using a fixed pool of background workers.
- **Go concepts:** Buffered channels as job queues, worker pool concurrency patterns, graceful shutdown on OS signals (`os/signal`), and writing unit tests (`_test.go` with `go test`).
- **Stretch goal:** Package the app into a single static binary and run it inside a minimal Docker container.

---

### Two Rules That Make Learning Go Faster

1. **Stick to the standard library first.** Unlike ecosystems where you immediately install frameworks, Go's built-in `net/http`, `encoding/json`, `flag`, and `testing` packages cover almost everything you need for the first four projects.
2. **Use `go fmt` and `go vet` constantly.** Go enforces one official code formatting style automatically, and running `go vet ./...` catches subtle concurrency and struct-tag mistakes before you even run your code.
