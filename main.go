package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const maxTerms = 10000

var errHelp = errors.New("help requested")

type options struct {
	count int
	limit *big.Int
	serve string
}

func parseArgs(args []string) (options, error) {
	opts := options{count: 10}
	var positional []string
	var limitText string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			return opts, errHelp
		case arg == "--limit" || arg == "-limit":
			if i+1 >= len(args) {
				return opts, errors.New("missing value for --limit")
			}
			i++
			limitText = args[i]
		case strings.HasPrefix(arg, "--limit="):
			limitText = strings.TrimPrefix(arg, "--limit=")
		case strings.HasPrefix(arg, "-limit="):
			limitText = strings.TrimPrefix(arg, "-limit=")
		case arg == "--serve" || arg == "-serve":
			if i+1 >= len(args) {
				return opts, errors.New("missing value for --serve")
			}
			i++
			opts.serve = args[i]
		case strings.HasPrefix(arg, "--serve="):
			opts.serve = strings.TrimPrefix(arg, "--serve=")
		case strings.HasPrefix(arg, "-serve="):
			opts.serve = strings.TrimPrefix(arg, "-serve=")
		case strings.HasPrefix(arg, "-"):
			return opts, fmt.Errorf("unknown flag %q", arg)
		default:
			positional = append(positional, arg)
		}
	}
	if len(positional) > 1 {
		return opts, errors.New("expected at most one count argument")
	}
	if len(positional) == 1 {
		n, err := strconv.Atoi(positional[0])
		if err != nil {
			return opts, fmt.Errorf("invalid count %q", positional[0])
		}
		opts.count = n
	}
	if opts.count < 0 || opts.count > maxTerms {
		return opts, fmt.Errorf("count must be between 0 and %d", maxTerms)
	}
	if limitText != "" {
		lim, ok := new(big.Int).SetString(limitText, 10)
		if !ok || lim.Sign() < 0 {
			return opts, fmt.Errorf("invalid limit %q", limitText)
		}
		opts.limit = lim
	}
	return opts, nil
}

func fibonacciRange(count int, limit *big.Int) []*big.Int {
	if count <= 0 {
		return nil
	}
	values := make([]*big.Int, 0, count)
	a := big.NewInt(0)
	b := big.NewInt(1)
	for len(values) < count {
		if limit != nil && a.Cmp(limit) > 0 {
			break
		}
		values = append(values, new(big.Int).Set(a))
		next := new(big.Int).Add(a, b)
		a = b
		b = next
	}
	return values
}

type fibResponse struct {
	Values []string `json:"values"`
	Count  int      `json:"count"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func handleFib(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
		return
	}
	count := 10
	if raw := r.URL.Query().Get("n"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 || n > maxTerms {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "n must be between 0 and 10000"})
			return
		}
		count = n
	}
	var limit *big.Int
	if raw := r.URL.Query().Get("limit"); raw != "" {
		lim, ok := new(big.Int).SetString(raw, 10)
		if !ok || lim.Sign() < 0 {
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: "limit must be a non-negative integer"})
			return
		}
		limit = lim
	}
	values := fibonacciRange(count, limit)
	out := fibResponse{Values: make([]string, len(values)), Count: len(values)}
	for i, v := range values {
		out.Values[i] = v.String()
	}
	writeJSON(w, http.StatusOK, out)
}

func newMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/fib", handleFib)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Error: "method not allowed"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	return mux
}

const usage = `usage: fib [count] [--limit N] [--serve ADDR]

Print Fibonacci numbers up to count terms or a maximum value.
`

func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseArgs(args)
	if errors.Is(err, errHelp) {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if err != nil {
		fmt.Fprintln(stderr, err)
		fmt.Fprint(stderr, usage)
		return 2
	}
	if opts.serve != "" {
		srv := &http.Server{Addr: opts.serve, Handler: newMux(), ReadHeaderTimeout: 5 * time.Second}
		fmt.Fprintln(stderr, "serving on", opts.serve)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}
	for _, v := range fibonacciRange(opts.count, opts.limit) {
		fmt.Fprintln(stdout, v)
	}
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
