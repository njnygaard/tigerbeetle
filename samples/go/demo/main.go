// Command demo runs a narrated end-to-end exercise of a live TigerBeetle cluster:
// connect, create a handful of named accounts, execute a single transfer, execute a
// linked atomic transfer with a platform fee, burst a batch of transfers to measure
// throughput, then read balances back and verify the double-entry invariant.
//
// Inputs are two environment variables — same values tofu emits as outputs:
//
//	TB_CLUSTER_ID  = $(tofu output -raw cluster_id)      # decimal 128-bit
//	TB_ADDRESSES   = $(tofu output -raw droplet_ipv4):3000
//
// Each run uses freshly-generated ULID account IDs so it is safely re-runnable
// against the same cluster without conflicts.
package main

import (
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"
	"time"

	tb "github.com/tigerbeetle/tigerbeetle-go"
)

// ANSI styling.
const (
	reset = "\033[0m"
	bold  = "\033[1m"
	dim   = "\033[2m"
	green = "\033[32m"
	cyan  = "\033[36m"
	red   = "\033[31m"
)

const rule = "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

// Demo schema.
const (
	ledger uint32 = 700
	code   uint16 = 10

	// TigerBeetle's per-request batch cap is (message_body_size_max / 128).
	// The published cap is "up to 8,190 transfers per batch" against the default
	// 1 MiB message, but the 0.17.1 official Linux binary running as a single
	// --development replica caps `message_body_size_max` much lower — empirically
	// 100 events per CreateTransfers request succeed on our droplet while 256 fails.
	// 100 is the conservative default; override with TB_BATCH_SIZE once you know
	// the target cluster's actual message_size_max (production builds allow ~8,190).
	defaultBatchSize = 100
	centsPerUSD      = 100
)

var accountNames = []string{"Alice", "Bob", "Carol", "Dave", "Platform"}

type account struct {
	name string
	id   tb.Uint128
}

func main() {
	clusterStr := mustEnv("TB_CLUSTER_ID")
	addresses := mustEnv("TB_ADDRESSES")

	clusterID, err := parseClusterID(clusterStr)
	if err != nil {
		log.Fatalf("invalid TB_CLUSTER_ID: %v", err)
	}

	banner("TigerBeetle — LucraSystems Viability Demo")
	kv("cluster", clusterStr)
	kv("endpoint", addresses)
	kv("client", "tigerbeetle-go v0.17.1")

	step("Connecting")
	t0 := time.Now()
	client, err := tb.NewClient(clusterID, strings.Split(addresses, ","))
	if err != nil {
		log.Fatalf("NewClient: %v", err)
	}
	defer client.Close()
	done(t0)

	accts := createAccounts(client)
	simpleTransfer(client, accts)
	linkedAtomicTransfer(client, accts)
	throughputBurst(client, accts, 10_000)
	finalBalances(client, accts)
}

// ---- Steps ----

func createAccounts(client tb.Client) map[string]account {
	step(fmt.Sprintf("Step 1/4  Creating %d accounts", len(accountNames)))
	t0 := time.Now()

	accts := make(map[string]account, len(accountNames))
	batch := make([]tb.Account, 0, len(accountNames))
	for _, name := range accountNames {
		id := tb.ID()
		accts[name] = account{name: name, id: id}
		batch = append(batch, tb.Account{
			ID:     id,
			Ledger: ledger,
			Code:   code,
		})
	}

	results, err := client.CreateAccounts(batch)
	if err != nil {
		log.Fatalf("CreateAccounts: %v", err)
	}
	for i, r := range results {
		if r.Status != tb.AccountCreated {
			log.Fatalf("account %d (%s) failed: %s", i, accountNames[i], r.Status)
		}
	}

	for _, name := range accountNames {
		fmt.Printf("  %s✓%s %-10s  %s%s%s\n", green, reset, name, dim, abbreviate(accts[name].id.String()), reset)
	}
	done(t0)
	return accts
}

func simpleTransfer(client tb.Client, accts map[string]account) {
	amount := uint64(100 * centsPerUSD)
	step(fmt.Sprintf("Step 2/4  Simple transfer   Alice → Bob  %s", money(amount)))
	t0 := time.Now()

	tx := tb.Transfer{
		ID:              tb.ID(),
		DebitAccountID:  accts["Alice"].id,
		CreditAccountID: accts["Bob"].id,
		Amount:          tb.ToUint128(amount),
		Ledger:          ledger,
		Code:            code,
	}
	results, err := client.CreateTransfers([]tb.Transfer{tx})
	if err != nil {
		log.Fatalf("CreateTransfers: %v", err)
	}
	for i, r := range results {
		if r.Status != tb.TransferCreated {
			log.Fatalf("transfer %d failed: %s", i, r.Status)
		}
	}
	fmt.Printf("  %sposted%s\n", green, reset)
	done(t0)
}

func linkedAtomicTransfer(client tb.Client, accts map[string]account) {
	payment := uint64(50 * centsPerUSD)
	fee := uint64(2 * centsPerUSD)
	step(fmt.Sprintf("Step 3/4  Linked atomic   Carol → Dave %s, Dave → Platform %s (fee)",
		money(payment), money(fee)))
	t0 := time.Now()

	tx1 := tb.Transfer{
		ID:              tb.ID(),
		DebitAccountID:  accts["Carol"].id,
		CreditAccountID: accts["Dave"].id,
		Amount:          tb.ToUint128(payment),
		Ledger:          ledger,
		Code:            code,
		Flags:           tb.TransferFlags{Linked: true}.ToUint16(),
	}
	tx2 := tb.Transfer{
		ID:              tb.ID(),
		DebitAccountID:  accts["Dave"].id,
		CreditAccountID: accts["Platform"].id,
		Amount:          tb.ToUint128(fee),
		Ledger:          ledger,
		Code:            code,
	}
	results, err := client.CreateTransfers([]tb.Transfer{tx1, tx2})
	if err != nil {
		log.Fatalf("CreateTransfers: %v", err)
	}
	for i, r := range results {
		if r.Status != tb.TransferCreated {
			log.Fatalf("linked transfer %d failed (both rolled back): %s", i, r.Status)
		}
	}
	fmt.Printf("  %sboth committed atomically%s\n", green, reset)
	done(t0)
}

func throughputBurst(client tb.Client, accts map[string]account, n int) {
	step(fmt.Sprintf("Step 4/4  Throughput burst   %s transfers (Carol → Dave, $0.01 each, batches of %d)",
		humanInt(n), batchSize()))
	t0 := time.Now()

	var submitted int
	var batchCount int
	var totalBatchLatency time.Duration
	var maxBatchLatency time.Duration
	for submitted < n {
		size := batchSize()
		if remaining := n - submitted; remaining < size {
			size = remaining
		}
		batch := make([]tb.Transfer, size)
		for i := range batch {
			batch[i] = tb.Transfer{
				ID:              tb.ID(),
				DebitAccountID:  accts["Carol"].id,
				CreditAccountID: accts["Dave"].id,
				Amount:          tb.ToUint128(1),
				Ledger:          ledger,
				Code:            code,
			}
		}
		bt := time.Now()
		results, err := client.CreateTransfers(batch)
		if err != nil {
			log.Fatalf("batch CreateTransfers: %v", err)
		}
		for i, r := range results {
			if r.Status != tb.TransferCreated {
				log.Fatalf("batch transfer %d failed: %s", i, r.Status)
			}
		}
		lat := time.Since(bt)
		totalBatchLatency += lat
		if lat > maxBatchLatency {
			maxBatchLatency = lat
		}
		submitted += size
		batchCount++
		drawProgress(submitted, n)
	}
	fmt.Println()
	elapsed := time.Since(t0)
	tps := float64(n) / elapsed.Seconds()
	avgLatency := totalBatchLatency / time.Duration(batchCount)

	fmt.Printf("  elapsed:     %s%s%s\n", bold, elapsed.Truncate(time.Millisecond), reset)
	fmt.Printf("  throughput:  %s%s tx/s%s\n", cyan, humanFloat(tps), reset)
	fmt.Printf("  batch count: %d\n", batchCount)
	fmt.Printf("  batch avg:   %s\n", avgLatency.Truncate(time.Microsecond))
	fmt.Printf("  batch max:   %s\n", maxBatchLatency.Truncate(time.Microsecond))
	done(t0)
}

func finalBalances(client tb.Client, accts map[string]account) {
	fmt.Println()
	fmt.Println(rule)
	fmt.Printf("%s  Final balances%s\n", bold, reset)
	fmt.Println(rule)
	fmt.Println()

	ids := make([]tb.Uint128, 0, len(accts))
	for _, name := range accountNames {
		ids = append(ids, accts[name].id)
	}
	got, err := client.LookupAccounts(ids)
	if err != nil {
		log.Fatalf("LookupAccounts: %v", err)
	}
	byID := make(map[string]tb.Account, len(got))
	for _, a := range got {
		byID[a.ID.String()] = a
	}

	fmt.Printf("  %s%-10s  %14s  %14s%s\n", bold, "Account", "Debits", "Credits", reset)
	fmt.Printf("  %-10s  %14s  %14s\n",
		strings.Repeat("─", 10),
		strings.Repeat("─", 14),
		strings.Repeat("─", 14))

	totalDebits := big.NewInt(0)
	totalCredits := big.NewInt(0)
	for _, name := range accountNames {
		a, ok := byID[accts[name].id.String()]
		if !ok {
			fmt.Printf("  %s%-10s%s  %14s  %14s\n", red, name, reset, "(missing)", "(missing)")
			continue
		}
		d := a.DebitsPosted.BigInt()
		c := a.CreditsPosted.BigInt()
		fmt.Printf("  %-10s  %14s  %14s\n", name, moneyBig(d), moneyBig(c))
		totalDebits.Add(totalDebits, d)
		totalCredits.Add(totalCredits, c)
	}

	fmt.Println()
	fmt.Printf("  %sdouble-entry invariant%s\n", dim, reset)
	fmt.Printf("    total debits   %s\n", moneyBig(totalDebits))
	fmt.Printf("    total credits  %s\n", moneyBig(totalCredits))
	if totalDebits.Cmp(totalCredits) == 0 {
		fmt.Printf("  %s✓ balanced%s — every dollar debited has a matching dollar credited\n", green, reset)
	} else {
		fmt.Printf("  %s✗ unbalanced%s — this should never happen with TigerBeetle\n", red, reset)
	}
	fmt.Println()
	fmt.Printf("%s✓ demo complete%s\n\n", green, reset)
}

// ---- Helpers ----

func parseClusterID(s string) (tb.Uint128, error) {
	bi, ok := new(big.Int).SetString(s, 10)
	if !ok {
		return tb.Uint128{}, fmt.Errorf("not a decimal integer: %q", s)
	}
	if bi.Sign() < 0 {
		return tb.Uint128{}, fmt.Errorf("must be non-negative")
	}
	if bi.BitLen() > 128 {
		return tb.Uint128{}, fmt.Errorf("overflows 128 bits")
	}
	return tb.BigIntToUint128(bi), nil
}

func mustEnv(name string) string {
	v, ok := os.LookupEnv(name)
	if !ok || v == "" {
		log.Fatalf("environment variable %s is required", name)
	}
	return v
}

// batchSize returns the per-request batch size, overridable by TB_BATCH_SIZE.
func batchSize() int {
	if s, ok := os.LookupEnv("TB_BATCH_SIZE"); ok && s != "" {
		n := 0
		for _, c := range s {
			if c < '0' || c > '9' {
				log.Fatalf("TB_BATCH_SIZE must be a positive integer, got %q", s)
			}
			n = n*10 + int(c-'0')
		}
		if n <= 0 {
			log.Fatalf("TB_BATCH_SIZE must be positive")
		}
		return n
	}
	return defaultBatchSize
}

func banner(title string) {
	fmt.Println()
	fmt.Println(rule)
	fmt.Printf("%s  %s%s\n", bold, title, reset)
	fmt.Println(rule)
	fmt.Println()
}

func kv(k, v string) {
	fmt.Printf("  %s%-9s%s  %s\n", dim, k, reset, v)
}

func step(label string) {
	fmt.Println()
	fmt.Printf("%s▸%s %s%s%s\n", cyan, reset, bold, label, reset)
}

func done(t0 time.Time) {
	fmt.Printf("  %s└ %s%s\n", dim, time.Since(t0).Truncate(time.Microsecond), reset)
}

func money(cents uint64) string {
	return fmt.Sprintf("$%d.%02d", cents/100, cents%100)
}

func moneyBig(bi *big.Int) string {
	if bi == nil {
		return "$0.00"
	}
	hundred := big.NewInt(100)
	dollar, rem := new(big.Int).DivMod(bi, hundred, new(big.Int))
	return fmt.Sprintf("$%s.%02d", withCommas(dollar), rem.Int64())
}

func withCommas(bi *big.Int) string {
	s := bi.String()
	if len(s) <= 3 {
		return s
	}
	var out strings.Builder
	start := 0
	if s[0] == '-' {
		out.WriteByte('-')
		start = 1
	}
	digits := s[start:]
	first := len(digits) % 3
	if first > 0 {
		out.WriteString(digits[:first])
		if len(digits) > first {
			out.WriteByte(',')
		}
	}
	for i := first; i < len(digits); i += 3 {
		out.WriteString(digits[i : i+3])
		if i+3 < len(digits) {
			out.WriteByte(',')
		}
	}
	return out.String()
}

func humanInt(n int) string {
	return withCommas(big.NewInt(int64(n)))
}

func humanFloat(f float64) string {
	return withCommas(big.NewInt(int64(f)))
}

const barWidth = 30

func drawProgress(done, total int) {
	pct := float64(done) / float64(total)
	filled := int(pct * float64(barWidth))
	if filled > barWidth {
		filled = barWidth
	}
	bar := strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled)
	fmt.Printf("\r  [%s] %3.0f%%  (%s / %s)", bar, pct*100, humanInt(done), humanInt(total))
}

func abbreviate(id string) string {
	if len(id) <= 14 {
		return id
	}
	return id[:8] + "…" + id[len(id)-4:]
}
