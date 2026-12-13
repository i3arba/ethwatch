# ethwatch build spec

This spec answers one question: what do I build for project 3, in what order, and how do I know each piece works? It covers go-ethereum's client, arithmetic with `big.Int`, a function that watches for new blocks using goroutines, channels and a context, and a command line with two watchers, one for new blocks and one for an address's balance. Sending transactions and reading contracts are out of scope (project 4 reads contracts), and so are storing what you see (project 5) and handling reorgs, when the chain swaps its newest blocks for different ones (project 7).

## Project layout

The layout keeps everything that can be tested in one package and leaves the network wiring to `main.go`.

```
ethwatch/
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
├── main.go
└── watch/
    ├── fees.go
    ├── fees_test.go
    ├── balance.go
    ├── balance_test.go
    ├── poll.go
    └── poll_test.go
```

The `watch` package holds the math, the formatting and the polling loop, and none of it needs a real node to test. `main.go` connects to the node, picks between polling and a live subscription, and prints. This time ethkit's `units` is used inside `watch`, because formatting a block or a balance change is part of what the tests check. The tradeoff is that `watch` now depends on ethkit, where ethquery's `rpc` package depended on nothing.

Variable names in this spec say what they hold (`testCase`, `header`, `lastSent`) rather than using the one or two letters common in Go code. Four short names stay, because every Go codebase and every go-ethereum example uses them: `err` for an error, `t` for the test handle in a test, `f` for the fuzz handle in a fuzz test, and `ctx` for a context (explained in task 1.4). The tradeoff is longer lines, and code you read elsewhere will mostly use the short style.

## Step 1: start the module and meet go-ethereum

This step creates the module, reuses your node from ethquery, and makes your first calls through go-ethereum.

### 1.1 Start the module

This task creates the module, the same way as in ethquery.

Run `go mod init github.com/i3arba/ethwatch` in the repo root, add a `main.go` with `package main` and an empty `func main() {}`, and run `go build`. Done when it produces an `ethwatch` binary that does nothing.

### 1.2 Set up the node URLs

This task puts your node URLs in a `.env` file, with the same setup as ethquery task 1.2.

`.env.example` already lists two variables. `ETH_RPC_URL` is the `https://` URL you used in ethquery. `ETH_WS_URL` is a `wss://` URL for the same node, which task 4.5 needs. Alchemy shows it next to the https one, with the same key, and `wss://ethereum-rpc.publicnode.com` works with no account. Create your `.env` and load it.

```bash
cp .env.example .env
set -a && source .env && set +a
```

Run `git check-ignore .env` and expect it to print `.env`.

### 1.3 Add go-ethereum

This task downloads go-ethereum, the Go library behind geth, the most used Ethereum node.

```bash
go get github.com/ethereum/go-ethereum@v1.17.11
```

The `@v1.17.11` pins the version this spec was checked against. go-ethereum is large and pulls in many other modules, so the first download takes a minute, and `go.sum` fills with dozens of lines. That size is the tradeoff of using a library instead of writing the requests yourself as in ethquery. You get every JSON-RPC method already written and tested, and you carry a big dependency for it.

### 1.4 Your first calls

This task replaces everything you wrote in ethquery's `rpc` package with a few lines, so you see what the library does for you.

Put this in `main`, with `"context"`, `"fmt"`, `"os"` and `"github.com/ethereum/go-ethereum/ethclient"` imported.

```go
client, err := ethclient.Dial(os.Getenv("ETH_RPC_URL"))
if err != nil {
	fmt.Println(err)
	return
}
blockNumber, err := client.BlockNumber(context.Background())
fmt.Println(blockNumber, err)
```

`ethclient.Dial` builds a client for the node, like your `NewClient` did. `BlockNumber` sends `eth_blockNumber`, checks the reply, parses the hex and returns a `uint64`, which is your tasks 2.5 to 4.2 of ethquery in one call. A block number fits in a `uint64` with room to spare, so the library uses a plain number here.

The new argument is a context, a value you pass to every call that might be slow, which carries a "stop now" signal. `context.Background()` is the empty context that never says stop. Step 3 uses one that does, so a call or a loop can be cancelled from outside, which is how Ctrl+C will stop ethwatch cleanly in step 4.

Run `go run .` and expect a block number followed by `<nil>`. Then add two more lines.

```go
header, err := client.HeaderByNumber(context.Background(), nil)
fmt.Println(header.Number, header.BaseFee, err)
```

A header is the summary at the top of a block (its number, time, base fee and more, without the transactions). Passing `nil` as the number asks for the latest block. `header.Number` and `header.BaseFee` are both `*big.Int`, a pointer to a number with no size limit, and step 2 is about working with them. Expect a block number, a base fee in wei, and `<nil>`. Leave these lines in place, since step 4 replaces `main` entirely.

## Step 2: big.Int math

This step builds the arithmetic and formatting in ten small tasks, and it starts with the one rule that makes `big.Int` safe to use.

In ethquery you only turned hex into a `big.Int` and back. Doing math with one looks different from Solidity. In Solidity you write `result = price * amount`. In Go you write `result.Mul(price, amount)`, which means "set `result` to `price` times `amount`", and it also returns `result`. You have to provide `result`, a box for the answer, and `new(big.Int)` makes a fresh one. So the usual way to multiply is `new(big.Int).Mul(price, amount)`.

The trap is writing `price.Mul(price, amount)`. It works and gives the right answer, but it overwrites `price`. Since `price` is a pointer, everything else that points to it sees the new value too. If `price` is a block's base fee, you have just changed the header's base fee for every other part of the program. Solidity has nothing like this, because `uint256` is copied on every assignment. The rule for this project is that every result goes into `new(big.Int)`, and never into one of the inputs. Tasks 2.3 and 2.10 have you break this rule on purpose and watch a test catch it.

### 2.1 Create the package

This task creates the folder, the first file and the one constant it needs.

Create `watch/fees.go` with `package watch` and this constant.

```go
const transferGas = 21000
```

21000 is the gas a plain ether transfer always uses, so the base fee times 21000 is the least anyone pays to send ether in that block. It leaves out the tip (the extra fee that goes to the block builder), which a wallet adds on top.

### 2.2 Transfer cost

This task writes the first `big.Int` multiplication.

```go
// TransferCost returns what a plain ether transfer pays in base fee, in wei.
func TransferCost(baseFee *big.Int) *big.Int {
	return new(big.Int).Mul(baseFee, big.NewInt(transferGas))
}
```

Add `"math/big"` to the imports. `big.NewInt` turns a normal Go number into a `*big.Int`, since `Mul` only takes `big.Int` values.

### 2.3 Test the transfer cost

This task checks the result and that the input comes out untouched.

Create `watch/fees_test.go` with `package watch` and a `TestTransferCost` table of two string fields, `fee, want string`. Strings make it easy to write numbers larger than a `uint64`.

| fee | want |
|---|---|
| `0` | `0` |
| `1` | `21000` |
| `1000000000` | `21000000000000` |
| `18446744073709551615` | `387381625547900583915000` |

The third row is a 1 gwei base fee. The last row is the largest `uint64`, and its answer is too big for a `uint64`, so this is a result only `big.Int` can hold. Name the loop variable `testCase` (`for _, testCase := range cases`), and inside each `t.Run`, build the input from the string the same way as in ethquery, but in base 10.

```go
fee, _ := new(big.Int).SetString(testCase.fee, 10)
got := TransferCost(fee)
```

Then make two checks. The first fails with `t.Errorf` when `got.String() != testCase.want`. The second fails when `fee.String() != testCase.fee`, with the message `"input changed to %s"`, and it checks the rule from the start of this step.

Run `go test -v ./watch`. Then break the rule: change the body of `TransferCost` to `return baseFee.Mul(baseFee, big.NewInt(transferGas))`. The answers are still right, so the first check passes, and the second fails with `input changed to 21000`. Put `new(big.Int)` back.

### 2.4 Describe a block

This task writes the line ethwatch prints for every new block.

Add ethkit to the module with `go get github.com/i3arba/ethkit`, then add this function to `fees.go`, importing `"fmt"`, `"github.com/ethereum/go-ethereum/core/types"` and `"github.com/i3arba/ethkit/units"`.

```go
// FormatHead describes one block in a single line.
func FormatHead(header *types.Header) (string, error)
```

Write it in three parts.

1. When `header.BaseFee == nil`, return `fmt.Sprintf("block %s", header.Number), nil`. Blocks before the London upgrade (August 2021, block 12965000) have no base fee, so the field is `nil`, and without this check those blocks would give an error instead of a line.
2. Convert the base fee with `baseFeeInGwei, err := units.Convert(header.BaseFee.String(), "wei", "gwei")`, and the transfer cost with `transferInEther, err := units.Convert(TransferCost(header.BaseFee).String(), "wei", "ether")`. Return `"", err` when either fails.
3. Return `fmt.Sprintf("block %s | base fee %s gwei | transfer %s ETH", header.Number, baseFeeInGwei, transferInEther), nil`.

`%s` works on `header.Number` even though it is not a string, because `big.Int` has a `String` method and `fmt` calls it for you.

### 2.5 Test the block line

This task checks the three shapes of block line.

Add `TestFormatHead` to `fees_test.go`, with four fields.

```go
cases := []struct {
	name    string
	number  int64
	baseFee *big.Int
	want    string
}{
	{"one gwei", 436, big.NewInt(1000000000), "block 436 | base fee 1 gwei | transfer 0.000021 ETH"},
	// add the other rows from the table below
}
```

| name | number | baseFee | want |
|---|---|---|---|
| one gwei | `436` | `big.NewInt(1000000000)` | `block 436 \| base fee 1 gwei \| transfer 0.000021 ETH` |
| low fee | `24000000` | `big.NewInt(412345678)` | `block 24000000 \| base fee 0.412345678 gwei \| transfer 0.000008659259238 ETH` |
| no base fee | `46147` | `nil` | `block 46147` |

The `\|` in this table is only how a `|` is written inside a Markdown table, so type a plain `|` in Go. In each row, build a header with only the two fields you need, and the rest stay empty.

```go
header := &types.Header{Number: big.NewInt(testCase.number), BaseFee: testCase.baseFee}
```

Then call `got, err := FormatHead(header)` and use the usual checks, `t.Fatalf` on an error and `t.Errorf` when `got != testCase.want`. Run `go test -v ./watch`. To see why part 1 of task 2.4 exists, comment out the `nil` check and run again. The "no base fee" row fails with `invalid amount: "<nil>"`, because a `nil` `big.Int` writes itself as the text `<nil>`, which your ethkit `Convert` rightly rejects. Put the check back.

### 2.6 The balance tracker

This task writes a small type that remembers the last balance it saw and reports how much it changed.

Create `watch/balance.go` with `package watch`.

```go
// Tracker remembers the last balance it saw.
type Tracker struct {
	last *big.Int
}

// NewTracker starts a Tracker at the given balance.
func NewTracker(start *big.Int) *Tracker {
	return &Tracker{last: start}
}

// Update records a new balance and returns how much it changed, and whether it changed at all.
func (tracker *Tracker) Update(balance *big.Int) (*big.Int, bool)
```

`Update` is the first method in this ladder that changes the value it is called on. It needs `(tracker *Tracker)` with a pointer, so the change to `tracker.last` stays after the call. Without the `*`, Go would hand the method a copy, and the update would vanish when it returned. The name before the type is yours to choose, and inside the method it means "the tracker this was called on", so `tracker` reads well. Many Go projects shorten it to `t`, which is easy to mix up with the `t` in tests. Write the body in three parts.

1. When `balance.Cmp(tracker.last) == 0`, return `nil, false`. `Cmp` compares two `big.Int` values and returns -1, 0 or 1, since `==` on two pointers only checks whether they are the same box, not the same number.
2. Compute `change := new(big.Int).Sub(balance, tracker.last)`, new minus old, so money coming in is positive.
3. Set `tracker.last = balance` and return `change, true`.

Part 3 keeps the caller's pointer instead of copying the number. The tradeoff is that the tracker trusts nobody changes that `big.Int` afterwards, which holds as long as every function follows the rule from the start of this step. Copying with `new(big.Int).Set(balance)` would remove that trust, at the cost of one more `big.Int` per update.

### 2.7 Test the tracker

This task checks a sequence of updates on one tracker, so each row depends on the row before.

Create `watch/balance_test.go`. This table is different from the earlier ones, because the rows run in order on the same tracker, so there is no `t.Run` per row.

```go
func TestTracker(t *testing.T) {
	tracker := NewTracker(big.NewInt(100))
	steps := []struct {
		balance int64
		want    string
		changed bool
	}{
		{100, "", false},
		// add the other rows from the table below
	}
	for _, step := range steps {
		change, changed := tracker.Update(big.NewInt(step.balance))
		// your checks go here
	}
}
```

| balance | want | changed | Why |
|---|---|---|---|
| `100` | | `false` | same as the start |
| `150` | `50` | `true` | 50 came in |
| `150` | | `false` | same as the last update, not the start |
| `120` | `-30` | `true` | 30 went out |
| `0` | `-120` | `true` | emptied |

Write two checks. When `changed != step.changed`, fail with `t.Fatalf`, since the rest of the steps would make no sense. When `changed` is true and `change.String() != step.want`, fail with `t.Errorf`. Run `go test -v ./watch`.

### 2.8 Signed ether

This task writes the function that shows a change such as `+0.5` or `-0.25`.

```go
// SignedEther writes an amount of wei, which may be negative, in ether with a sign in front.
func SignedEther(wei *big.Int) (string, error)
```

Your ethkit `Convert` only takes amounts with no sign, so convert the size of the number and add the sign yourself. Import `"github.com/i3arba/ethkit/units"` and write it in three parts.

1. `withoutSign := new(big.Int).Abs(wei)` gives the number without its sign.
2. Convert it with `inEther, err := units.Convert(withoutSign.String(), "wei", "ether")`, and return `"", err` if that fails.
3. Look at `wei.Sign()`, which is 1 for positive, -1 for negative and 0 for zero. Return `"+" + inEther` for 1, `"-" + inEther` for -1, and `inEther` alone for 0.

A `switch wei.Sign()` with `case 1:` and `case -1:` reads well here, with the zero case returned after the `switch`.

### 2.9 Test signed ether

This task checks the sign and the conversion together, with the same shape of test as `TestTransferCost` in task 2.3.

Each row holds an amount of wei and the text `SignedEther` should return for it. The wei is written as a string in the table, because `-1000000000000000000` is too long to type comfortably as a Go number. `SignedEther` takes a `*big.Int`, not a string, so each row first turns the string into a `big.Int` and then passes that in.

| wei | want | Why |
|---|---|---|
| `0` | `0` | zero gets no sign |
| `1000000000000000000` | `+1` | 1 ether in |
| `-1000000000000000000` | `-1` | 1 ether out |
| `500000000000000000` | `+0.5` | half an ether in |
| `-1` | `-0.000000000000000001` | the smallest possible loss, 1 wei |

Add this test to `watch/balance_test.go`.

```go
func TestSignedEther(t *testing.T) {
	cases := []struct {
		wei  string
		want string
	}{
		{"0", "0"},
		// add the other rows from the table above
	}
	for _, testCase := range cases {
		t.Run(testCase.wei, func(t *testing.T) {
			wei, _ := new(big.Int).SetString(testCase.wei, 10)
			got, err := SignedEther(wei)
			// your checks go here
		})
	}
}
```

Line by line, the row body does three things.

1. `new(big.Int).SetString(testCase.wei, 10)` reads the string in base 10 into a fresh `big.Int`, the same call as in task 2.3. It reads a leading minus sign too, so `"-1"` becomes the number -1. (This is the behaviour that made you keep `isHex` in ethquery task 2.5, and here it is what you want.) The `_` throws away the `ok` value, since every string in the table is a valid number.
2. `SignedEther(wei)` is the function under test, and `got` is the text it returns.
3. At the checks line, write the usual two: fail with `t.Fatalf("unexpected error: %v", err)` when `err != nil`, then fail with `t.Errorf("got %s, want %s", got, testCase.want)` when `got != testCase.want`.

Run `go test -v ./watch` and expect five passing rows under `TestSignedEther`.

### 2.10 Fuzz the tracker

This task adds a fuzz test for `Update`, and it first works out the property the test checks.

#### What a property is

This part recalls what a fuzz test checks, which ethquery task 2.7 explains in full.

A property is a statement that holds for every input, and a fuzz test checks it against thousands of inputs the fuzzer picks. Most properties have one of three shapes: a round trip (do something, undo it, get the start back), a second opinion (a trusted other way of getting the answer must agree), or never changes (some part of the input comes out untouched). This task uses two of them at once.

#### The property in this task

This part states the property for `Update` and argues why it has to be true.

The property is this: for any two balances, a starting one and a next one, a tracker started at the first and updated with the second reports a change exactly when the two differ, the start plus the change equals the next balance, and both balances still hold their original values afterwards.

The first part holds because "changed" means "different", by definition. The second is a round trip. `Update` subtracts the start from the next balance, so adding the start back must give the next balance. The third is a never-changes property, and it is the rule from the start of this step, written as a check. It holds because `Update` writes only into `new(big.Int)`.

The property catches three kinds of mistake. Subtracting the wrong way round (`tracker.last` minus `balance`) breaks the round trip. Writing the result into `tracker.last`, as in `tracker.last.Sub(balance, tracker.last)`, changes the starting balance. Writing it into `balance` changes the next one. The table in task 2.7 misses the second one, because it never looks at the start value again, and you will see that below.

It misses three things.

| Blind spot | Why the fuzzer never reaches it | Covered by |
|---|---|---|
| a second update in a row | each fuzz run makes one update | task 2.7 |
| balances above `uint64` | the fuzzer only generates `uint64` | nothing, and the code has no `uint64` that could break there |
| the caller changing a balance later | it happens outside `Update` | the rule at the start of this step |

#### Write it

This part turns the property into code.

```go
func FuzzTracker(f *testing.F) {
	f.Add(uint64(100), uint64(150))
	f.Fuzz(func(t *testing.T, startValue, nextValue uint64) {
		start := new(big.Int).SetUint64(startValue)
		next := new(big.Int).SetUint64(nextValue)
		tracker := NewTracker(start)

		change, changed := tracker.Update(next)
		// your checks go here
	})
}
```

The fuzzer now picks two numbers per run, `startValue` and `nextValue`, and `f.Add` gives it a starting pair. `start` and `next` are the same two numbers as `big.Int` boxes, made with `SetUint64`, which turns a `uint64` into a `big.Int`. Keeping the plain `uint64` copies is what lets the checks below notice when a box was changed. Write the property as three checks.

1. Fail with `t.Fatalf` when `changed != (startValue != nextValue)`.
2. When `changed` is true, compute `sum := new(big.Int).Add(new(big.Int).SetUint64(startValue), change)` and fail when `sum.Cmp(new(big.Int).SetUint64(nextValue)) != 0`. The expected value is rebuilt from `startValue`, not taken from `start`, because `start` is the box the property suspects.
3. Fail when `start` no longer equals `startValue` or `next` no longer equals `nextValue`, comparing each with `Cmp` against a fresh `SetUint64` of the original.

Run `go test -fuzz=FuzzTracker -fuzztime=30s ./watch`. Then break the rule: change part 2 of `Update` to `change := tracker.last.Sub(balance, tracker.last)`. Run `go test -run TestTracker ./watch` and see `TestTracker` still pass, since `-run` picks which tests to run by name. Then run plain `go test ./watch` and see it fail in `FuzzTracker/seed#0`. Plain `go test` never fuzzes, but it does run every fuzz test once on each pair you gave `f.Add`, and the pair 100 and 150 is already enough to catch this bug. Fuzzing again fails straight away too, for the same reason. Put `new(big.Int)` back. If a `watch/testdata` folder appeared (the fuzzer saves failing inputs it found itself there, but not failing seeds), delete it, since that bug was planted.

Done when `go test ./watch` passes and 30 seconds of fuzzing finds nothing.

## Step 3: watching for new blocks

This step builds `Poll` in eight small tasks, a function that asks the node for its latest block every few seconds and hands every new block to the rest of the program.

Four Go ideas arrive here: interfaces, channels, goroutines and cancellable contexts. Each is explained in the first task that uses it. Ethereum makes a block about every 12 seconds, and `Poll` is the way to follow them with an ordinary `https://` URL. Task 4.5 adds the other way, a subscription, where the node pushes blocks to you.

### 3.1 An interface for the node

This task describes the one thing `Poll` needs from a node, so a test can provide it without one.

Create `watch/poll.go` with `package watch`.

```go
// HeaderSource is anything that can fetch a block header by number, with nil meaning the latest block.
type HeaderSource interface {
	HeaderByNumber(ctx context.Context, number *big.Int) (*types.Header, error)
}
```

An interface is a list of methods, like a Solidity interface. The difference is that no type ever declares "I implement this". Any type that has these methods fits automatically. `*ethclient.Client` has exactly this `HeaderByNumber`, the one you called in task 1.4, so `main.go` can pass the real client. In task 3.6 the test writes its own small type with the same method and passes that.

In ethquery, tests used a fake HTTP server instead. That would be painful here, because a header in JSON has about twenty required fields. The tradeoff is that these tests no longer check what goes over the network, which is go-ethereum's job, and its own tests cover it.

### 3.2 The Poll shell

This task writes the signature, which introduces channels.

```go
// Poll asks source for the latest block every interval and sends every new header on newHeaders,
// in order, until ctx is cancelled.
func Poll(ctx context.Context, source HeaderSource, interval time.Duration, newHeaders chan<- *types.Header) error {
	return nil
}
```

A channel is a pipe that carries values from one part of the program to another while both are running. `chan<- *types.Header` is a channel `Poll` may only send headers into, and the arrow shows the direction. Sending with `newHeaders <- header` waits until someone on the other end receives, so the two sides stay in step. Run `go build ./...` and expect no output.

### 3.3 The loop

This task writes the loop that runs until the context says stop.

Replace the body with this, which fetches the latest header once per round and then waits.

```go
ticker := time.NewTicker(interval)
defer ticker.Stop()

isFirstRound := true
var lastSent uint64
for {
	latest, err := source.HeaderByNumber(ctx, nil)
	if err != nil {
		return fmt.Errorf("fetching latest block: %w", err)
	}
	// task 3.5 goes here

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-ticker.C:
	}
}
```

`for { }` with no condition loops forever, and the `return` statements are the only ways out. A ticker is a clock that runs in the background and sends the current time on its channel `ticker.C` once per interval, and `defer ticker.Stop()` switches that clock off when `Poll` returns, so it stops ticking for a loop that no longer exists. `select` waits on several channels at once and runs the first case that is ready. `ctx.Done()` is a channel that closes when the context is cancelled, so this `select` means "wait for the next tick, unless someone says stop first". `ctx.Err()` then says why, usually `context.Canceled`. `isFirstRound` and `lastSent` (the number of the last block sent) are used in task 3.5, so the build complains until then.

When fetching fails, `Poll` returns, and the whole watch stops. The tradeoff is that a single network hiccup ends a long watch. Retrying is out of scope for this project.

### 3.4 Send without getting stuck

This task writes a helper that sends a header but gives up when the context is cancelled.

```go
func send(ctx context.Context, newHeaders chan<- *types.Header, header *types.Header) error {
	select {
	case newHeaders <- header:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
```

A plain `newHeaders <- header` waits until someone receives. If the receiver has stopped listening, it waits forever, and `Poll` never ends. Putting the send in a `select` next to `ctx.Done()` means a cancel always gets through.

### 3.5 Send each new block once

This task fills in the gap left in task 3.3, which decides what to send each round.

Write it in two parts, in this order.

1. When `isFirstRound` is true, send `latest` with `send(ctx, newHeaders, latest)`, set `lastSent = latest.Number.Uint64()`, and set `isFirstRound = false`. ethwatch starts at the newest block and never goes back further.
2. Then, while `lastSent < latest.Number.Uint64()`, fetch the next block with `header, err := source.HeaderByNumber(ctx, new(big.Int).SetUint64(lastSent+1))`, send it with `send(ctx, newHeaders, header)`, and add 1 with `lastSent++`. When fetching fails, return `fmt.Errorf("fetching block %d: %w", lastSent+1, err)`.

Return the error from `send` straight away whenever it is not `nil`, in both parts. `Uint64()` turns a `big.Int` back into a plain number, which is safe for block numbers.

Part 2 does two jobs. When the node is still on the same block, `lastSent` equals the latest number and nothing is sent, so a block is never sent twice. When the node moved more than one block since the last round, the loop fetches each block in between, so none is skipped. The tradeoff is extra requests. The newest block is fetched twice each round (once as "latest", once by number), and after a long gap there is one request per missed block.

### 3.6 A fake node for tests

This task writes a type that fits `HeaderSource`, so tests can choose what the "node" says.

Create `watch/poll_test.go` with this type.

```go
// fakeSource plays a node. Each call for the latest block returns the next number in latest,
// and the last one repeats once the list runs out. A call with a number returns that block.
type fakeSource struct {
	latest []uint64
	calls  int
	err    error
}

func (fake *fakeSource) HeaderByNumber(ctx context.Context, number *big.Int) (*types.Header, error) {
	if fake.err != nil {
		return nil, fake.err
	}
	if number != nil {
		return &types.Header{Number: new(big.Int).Set(number)}, nil
	}
	index := min(fake.calls, len(fake.latest)-1)
	fake.calls++
	return &types.Header{Number: new(big.Int).SetUint64(fake.latest[index])}, nil
}
```

With `latest: []uint64{5, 5, 6}`, the first three polls see 5, 5 and 6, and every poll after that sees 6. The method has a pointer receiver for the same reason as `Update`, so `fake.calls++` sticks. `min` is built into Go and returns the smaller value, which keeps `index` inside the list. `new(big.Int).Set(number)` copies the number instead of keeping the caller's pointer, following the rule from step 2.

### 3.7 Test the blocks Poll sends

This task runs `Poll` in the background and checks which blocks come out of the channel.

```go
func TestPoll(t *testing.T) {
	cases := []struct {
		name   string
		latest []uint64
		want   []uint64
	}{
		{"one at a time", []uint64{5, 6, 7}, []uint64{5, 6, 7}},
		// add the other rows from the table below
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			newHeaders := make(chan *types.Header)
			go Poll(ctx, &fakeSource{latest: testCase.latest}, time.Millisecond, newHeaders)

			for _, wantNumber := range testCase.want {
				select {
				case header := <-newHeaders:
					if header.Number.Uint64() != wantNumber {
						t.Fatalf("got block %d, want %d", header.Number, wantNumber)
					}
				case <-time.After(time.Second):
					t.Fatalf("no block %d after one second", wantNumber)
				}
			}
			// task 3.7 extra check goes here
		})
	}
}
```

| name | latest | want | What it checks |
|---|---|---|---|
| one at a time | `5, 6, 7` | `5, 6, 7` | the normal case |
| no new block | `5, 5, 6` | `5, 6` | block 5 is not sent twice |
| missed blocks | `5, 8` | `5, 6, 7, 8` | blocks 6 and 7 are fetched, not skipped |

Four new pieces appear here. `go Poll(...)` starts `Poll` in a goroutine, a function that runs at the same time as the rest of the test, so the test can receive while `Poll` sends. `make(chan *types.Header)` creates the channel they share, and `header := <-newHeaders` receives from it. `context.WithCancel` gives a context plus a `cancel` function, and `defer cancel()` stops `Poll` when the row ends, so it does not keep running in the background. `time.After(time.Second)` is a channel that fires once after a second, so a broken `Poll` fails the test instead of hanging it. An interval of one millisecond keeps the whole test fast.

At the extra-check line, make sure nothing more arrives. Write a second `select` with two cases: `header := <-newHeaders` fails with `t.Fatalf("got extra block %d", header.Number)`, and `<-time.After(50 * time.Millisecond)` does nothing.

Run `go test -v ./watch`. Then prove the test can fail: delete the `lastSent++` line in part 2 of task 3.5, run again, and see every row fail, two with `got block 6, want 7` and one with `got extra block 6`, because `Poll` now sends block 6 over and over. Put the line back.

### 3.8 Stopping and failing

This task checks the two ways out of `Poll`, a cancel and a node error.

```go
func TestPollStops(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	newHeaders := make(chan *types.Header)
	pollResult := make(chan error)
	go func() { pollResult <- Poll(ctx, &fakeSource{latest: []uint64{5}}, time.Millisecond, newHeaders) }()

	<-newHeaders
	cancel()
	select {
	case err := <-pollResult:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("got %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Poll did not stop after cancel")
	}
}
```

`go func() { ... }()` starts a goroutine from a function with no name, written in place, and the `()` at the end calls it. It sends whatever `Poll` returns into `pollResult`, which is how the test gets the error back from the other goroutine. `errors.Is` checks whether an error is, or wraps, a given one.

Then write `TestPollError`. Create `source := &fakeSource{err: errors.New("node down")}`, call `Poll` directly (no goroutine, since it returns on the first fetch) with `context.Background()`, an interval of one millisecond and `make(chan *types.Header)`, and fail when the error is `nil`. Add `t.Log(err)` to see `fetching latest block: node down`.

Finally run the tests with the race detector.

```bash
go test -race ./watch
```

`-race` watches for two goroutines touching the same variable at the same time without coordinating, a bug class Solidity cannot have, since a contract runs one call at a time. Done when it passes.

## Step 4: command line

This step wires `watch` and go-ethereum into `main.go` in seven small tasks, and checks it by hand.

`main.go` holds the parts that need a real node: connecting, choosing between polling and a subscription, and asking for balances. `go test` does not cover them, which is why task 4.7 checks every path by hand.

### 4.1 Route the subcommands

This task replaces the temporary lines from task 1.4 with the usual structure.

Start by deleting everything inside `main`, so it is empty again, and remove the imports that only those lines used (`context` and `ethclient`). Go refuses to build with an unused import, and both come back in later tasks.

Copy `usage` and `fail` from ethquery and change the usage text to two lines, `ethwatch blocks` and `ethwatch balance <address>`. In `main`, call `usage()` when `len(os.Args) < 2`, then `switch os.Args[1]` with cases `"blocks"` and `"balance"` and the same `default` as ethquery. `blocks` takes nothing, so `len(os.Args)` must be 2, and `balance` must be 3.

Run `go run . hello` and see the unknown-command message.

### 4.2 Connect to the node

This task reads the URL and dials the node.

```go
func connect() (*ethclient.Client, string) {
	url := os.Getenv("ETH_RPC_URL")
	if url == "" {
		fail(errors.New("ETH_RPC_URL is not set"))
	}
	client, err := ethclient.Dial(url)
	if err != nil {
		fail(err)
	}
	return client, url
}
```

It returns the URL too, because task 4.5 picks polling or a subscription from how the URL starts.

### 4.3 Follow new blocks

This task writes the function both subcommands use, which receives headers from `Poll` and hands each one to a function you pass in.

```go
const pollEvery = 12 * time.Second

func follow(ctx context.Context, client *ethclient.Client, url string, handle func(*types.Header) error) error {
	headers := make(chan *types.Header)
	watchErrors := make(chan error, 1)
	// task 4.5 adds the subscription here
	go func() { watchErrors <- watch.Poll(ctx, client, pollEvery, headers) }()

	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-watchErrors:
			if ctx.Err() != nil {
				return nil
			}
			return err
		case header := <-headers:
			if err := handle(header); err != nil {
				return err
			}
		}
	}
}
```

`handle` is a function stored in a parameter, the same idea as the `call` field in ethquery's `TestMethods`. `blocks` passes one that prints the block line, and `balance` passes one that checks the balance. `watchErrors` carries the one error that ends the watch. The `1` in `make(chan error, 1)` gives the channel room for one value, so the goroutine can drop its error in and finish even after `follow` has stopped listening. Without it, that goroutine would wait forever. In the `watchErrors` case, an error that arrives after Ctrl+C is just `Poll` reporting the cancel, so it is not treated as a failure.

### 4.4 The blocks subcommand

This task prints a line for every new block, and adds a context that Ctrl+C cancels.

Add these two lines in `main`, right after the `len(os.Args) < 2` check and before the `switch`, so both subcommands share them.

```go
ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
defer stop()
```

`os/signal` lets a program hear Ctrl+C, which the terminal sends as an interrupt signal. `NotifyContext` gives a context that is cancelled when that signal arrives, so pressing Ctrl+C stops `Poll` through the same `ctx.Done()` you tested in task 3.8, and the program ends normally with exit code 0. `stop` stops listening, so a second Ctrl+C kills the program the usual way. Go refuses to build when a variable is declared and never used, which is why `ctx` waits until this task, the first one that uses it.

`follow`'s last parameter, `handle`, must be a function that takes one header and returns only an error. `watch.FormatHead` does not fit, because it returns a string and an error, and it does not print anything. So you write a small function right in the call, with no name, that does the job for one block: build the line, print it, and report any error.

```go
case "blocks":
	// argument check from task 4.1 stays here
	client, url := connect()
	err := follow(ctx, client, url, func(header *types.Header) error {
		line, err := watch.FormatHead(header)
		if err != nil {
			return err
		}
		fmt.Println(line)
		return nil
	})
	if err != nil {
		fail(err)
	}
```

Read it from the inside out. The function between `func(header *types.Header) error {` and the closing `}` is not run here. It is handed to `follow`, which runs it once for every header that arrives. Returning `nil` tells `follow` "this block went fine, keep going", and returning an error makes `follow` stop and return that error. When `follow` ends, the `if err != nil` after it passes the error to `fail`, which prints it and exits with code 1. When you press Ctrl+C, `follow` returns `nil`, so nothing is printed and the program exits with code 0.

Run `go build`, then `./ethwatch blocks`. The first line appears at once, and then one more about every 12 seconds. Press Ctrl+C after three lines, run `echo $?`, and expect `0`.

### 4.5 Subscribe over a websocket

This task adds the second way to follow blocks, where the node pushes each new header to you.

A `wss://` URL opens a websocket, a connection that stays open so the node can send messages without being asked. go-ethereum turns that into a subscription that fills a channel you provide. In `follow`, replace the single `go func()` line with an `if`.

```go
if strings.HasPrefix(url, "ws") {
	subscription, err := client.SubscribeNewHead(ctx, headers)
	if err != nil {
		return fmt.Errorf("subscribing to new blocks: %w", err)
	}
	defer subscription.Unsubscribe()
	go func() {
		// Wait until the subscription reports a problem.
		err := <-subscription.Err()
		// Pass it on to the channel follow listens to.
		// The two lines can be merged into one: watchErrors <- <-subscription.Err()
		watchErrors <- err
	}()
} else {
	go func() { watchErrors <- watch.Poll(ctx, client, pollEvery, headers) }()
}
```

`SubscribeNewHead` sends every new header into `headers`, the same channel `Poll` would use, so the loop below does not change. `subscription.Err()` is a channel that delivers an error if the connection drops, and the goroutine passes it on in two steps: `err := <-subscription.Err()` receives the error (the arrow on the left of a channel takes a value out), and `watchErrors <- err` sends it into `watchErrors` (the arrow pointing at a channel puts a value in). Forwarding it there lets the one `select` in `follow` handle errors from both polling and the subscription. `defer subscription.Unsubscribe()` closes the subscription when `follow` returns.

Run `go build`, then run it with your websocket URL for this one command, without putting the key in your terminal history.

```bash
ETH_RPC_URL=$ETH_WS_URL ./ethwatch blocks
```

Lines appear as each block is made, with no 12-second delay. The tradeoff between the two ways is this. A subscription is instant and makes no extra requests, but it needs a websocket URL, and if the connection drops, ethwatch stops instead of reconnecting. Polling works with any URL and survives short gaps by catching up, but it lags by up to 12 seconds and asks the node every round.

### 4.6 The balance subcommand

This task watches one address and prints a line each time its balance changes.

In `case "balance":`, do these things in order.

1. Check the address exactly as in ethquery task 5.3 (points 1 and 2), with `address.ToChecksum` and the mixed-case rule.
2. Turn it into go-ethereum's address type with `account := common.HexToAddress(checked)`, importing `"github.com/ethereum/go-ethereum/common"`.
3. Call `client, url := connect()`, then get the starting balance with `start, err := client.BalanceAt(ctx, account, nil)`, convert it with `startInEther, err := units.Convert(start.String(), "wei", "ether")`, and print `fmt.Println("watching", checked, "balance", startInEther, "ETH")`. Check `err` with `fail(err)` after each of the two calls, since a failed `BalanceAt` leaves `start` as `nil`.
4. Create `tracker := watch.NewTracker(start)`.
5. Call `follow` with a function `func(header *types.Header) error`. It gets `balance, err := client.BalanceAt(ctx, account, nil)`, calls `change, changed := tracker.Update(balance)`, and returns `nil` when nothing changed. Otherwise it formats the change with `signedChange, err := watch.SignedEther(change)`, converts the new balance with `balanceInEther, err := units.Convert(balance.String(), "wei", "ether")`, and prints `fmt.Printf("block %s | %s ETH | now %s ETH\n", header.Number, signedChange, balanceInEther)`. After each of the three calls that return an error, write `if err != nil { return err }`, not `fail(err)`, so `follow` stops cleanly and closes the subscription on its way out. End the function with `return nil`, which tells `follow` the block went fine. Go requires it, because a function that promises to return an error must return something on every path, and without it the build fails with `missing return`.
6. As in task 4.4, check the error `follow` returns and pass it to `fail`.

The `nil` in `BalanceAt` asks for the balance at the latest block, not at `header.Number`. Asking for `header.Number` is more exact, but public nodes are often several machines behind one URL, and over a subscription the machine that answers may not have the brand-new block yet, which fails with `block not found`. The tradeoff is that a change can show up one block late, next to the following block's number.

Run `go build`, then `./ethwatch balance 0x4838b106fce9647bdf1e7877bf73ce8b0bad5f97`. That is a block builder's address, which receives ether in many blocks, so a change line usually appears within a minute.

### 4.7 Try it by hand

This task checks every path through `main` once, including the failures.

Run `go build`, then each command below, with `echo $?` after it for the exit code. Rows with "Ctrl+C" run until you press it. Block numbers and balances change constantly, so those rows only need the right shape.

| Command | Prints | Exit code |
|---|---|---|
| `./ethwatch` | the usage text | 1 |
| `./ethwatch hello` | `unknown command: "hello"` and the usage text | 1 |
| `./ethwatch blocks x` | the usage text | 1 |
| `ETH_RPC_URL= ./ethwatch blocks` | `error: ETH_RPC_URL is not set` | 1 |
| `ETH_RPC_URL=http://127.0.0.1:1 ./ethwatch blocks` | `error: fetching latest block:` and `connection refused` | 1 |
| `ETH_RPC_URL=ws://127.0.0.1:1 ./ethwatch blocks` | `error: dial tcp 127.0.0.1:1:` and `connection refused` | 1 |
| `./ethwatch blocks`, Ctrl+C after three lines | lines like `block 26587699 \| base fee 0.207724368 gwei \| transfer 0.000004362211728 ETH`, numbers counting up by one | 0 |
| `ETH_RPC_URL=$ETH_WS_URL ./ethwatch blocks`, Ctrl+C after three lines | the same kind of lines, each arriving as the block is made | 0 |
| `./ethwatch balance 0x4838b106fce9647bdf1e7877bf73ce8b0bad5f97`, Ctrl+C after one change line | `watching 0x4838B106FCe9647Bdf1E7877BF73cE8B0BAD5f97 balance ... ETH`, then lines like `block ... \| +0.0055 ETH \| now ... ETH` | 0 |
| `./ethwatch balance 0x4838b106fcE9647Bdf1E7877BF73cE8B0BAD5f97` | `error: bad checksum, did you mean 0x4838B106FCe9647Bdf1E7877BF73cE8B0BAD5f97?` | 1 |
| `./ethwatch balance 0x1234` | `error:` followed by your ethkit too-short message | 1 |

The websocket failure comes from `connect`, since dialing a websocket opens the connection straight away, while an `http://` URL is only tried on the first request, inside `Poll`. The checksum row has one letter's case changed (`FC` became `fc`).

Done when every row matches.

## Done for the whole project

The project is finished when all of these hold.

- `go test -race ./...` passes, also with Wi-Fi off.
- `go test -fuzz=FuzzTracker -fuzztime=30s ./watch` finds nothing.
- `go mod tidy` changes nothing, `go vet ./...` reports nothing and `gofmt -l .` prints no file names.
- Every row in task 4.7 matches.
- `git status` never lists `.env`, and `grep -rnE '(https?|wss?)://' --include='*.go' .` prints nothing, so no node URL lives in the code.

A commit per step keeps the history readable, as in ethquery.
