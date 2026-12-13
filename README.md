# ethwatch

ethwatch is a small program you run in the terminal to watch the Ethereum network as it moves: it prints a line for every new block, or a line each time a chosen address gains or loses ether.

## What it does

The program watches Ethereum and never changes anything. It cannot send money, needs no wallet, and never sees a private key.

Ethereum adds a new block, a bundle of recent transactions, about every 12 seconds. ethwatch has two ways to follow along. The first shows each new block with its number and its base fee, the network's current price for space in a block, along with what a plain ether transfer costs at that price. The second keeps an eye on one address and reports every change to its balance, such as `+0.5 ETH`, and the new total.

## Why it exists

I'm a smart contract developer learning a programming language called Go, and this is the third of seven projects I'm building to learn it. The first, [ethkit](https://github.com/i3arba/ethkit), checks addresses and converts amounts. The second, [ethquery](https://github.com/i3arba/ethquery), asks a node simple questions using only what Go provides out of the box. ethwatch switches to go-ethereum, the toolkit the most used Ethereum software is built on, and adds the new part, which is watching instead of asking once. I wrote every line myself, and the step-by-step plan I followed is in [SPEC.md](SPEC.md).

## How to use it

You need Go installed, plus the web address of an Ethereum node, the same as for ethquery. Companies such as Alchemy and Infura give these out for free after sign-up, and some public ones need no account at all. Install ethwatch with one command.

```bash
go install github.com/i3arba/ethwatch@latest
```

Then tell your terminal which node to use. The address often contains a personal key, which is why ethwatch reads it from your terminal's settings instead of from a file someone could see.

```bash
export ETH_RPC_URL="your-node-address"
```

After that, you type `ethwatch` and what to watch. Each example below shows the command and, underneath it, a sample of what it prints. Both keep running until you press Ctrl+C.

```bash
ethwatch blocks
# block 26587699 | base fee 0.207724368 gwei | transfer 0.000004362211728 ETH
# block 26587700 | base fee 0.202882756 gwei | transfer 0.000004260537876 ETH

ethwatch balance 0x4838b106fce9647bdf1e7877bf73ce8b0bad5f97
# watching 0x4838B106FCe9647Bdf1E7877BF73cE8B0BAD5f97 balance 9.221029677410260241 ETH
# block 26587707 | +0.005503883633836715 ETH | now 9.226533561044096956 ETH
```

A node address starting with `https://` makes ethwatch check for news every 12 seconds. One starting with `wss://` keeps a connection open, so the node tells ethwatch about each block the moment it is made.

When something is wrong, ethwatch says what and stops. A mistyped address is caught before anything is sent, because Ethereum addresses carry a pattern of capital letters that breaks when a character changes.

```bash
ethwatch balance 0x4838b106fcE9647Bdf1E7877BF73cE8B0BAD5f97
# error: bad checksum, did you mean 0x4838B106FCe9647Bdf1E7877BF73cE8B0BAD5f97?
```

## How it works

ethwatch has two jobs, noticing new blocks and doing exact math on the amounts, explained here without code.

Noticing new blocks works in one of two ways. With an ordinary web address, ethwatch asks the node for its newest block every 12 seconds, and if the node moved more than one block since the last time, it goes back for the ones in between, so none is missed and none is shown twice. With a `wss://` address, the node sends each new block as it happens, which is faster but stops if the connection drops.

Amounts on Ethereum can be larger than computers normally expect, so ethwatch uses a kind of number with no size limit. That kind of number has a catch in Go: careless math can quietly overwrite a number another part of the program still relies on. The project's tests check specifically that this never happens.

## How it's tested

Tests are small programs that run ethwatch's code with known inputs and check the answers automatically, and none of them use the internet.

Instead of a real node, the tests use a pretend one that reports whichever block numbers the test chooses, so they can check the awkward cases, such as a node that has not moved or one that jumped ahead several blocks. One more kind of test, called fuzzing, throws millions of random balance pairs at the change tracker and checks that every change adds up and that the original numbers are left alone.

To run them yourself, from a copy of this project:

```bash
go test ./...
go test -fuzz=FuzzTracker -fuzztime=30s ./watch
```

## What's in this folder

The project is small, and each part has one job.

```
ethwatch/
├── main.go        reads what you type, connects to the node and prints
├── watch/         the math, the block watcher, and their tests
├── .env.example   the node settings to fill in, with placeholders
└── SPEC.md        the step-by-step plan I followed
```
