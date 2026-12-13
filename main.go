package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/i3arba/ethkit/address"
	"github.com/i3arba/ethkit/units"
	"github.com/i3arba/ethwatch/watch"
)

const pollEvery = 12 * time.Second

func main() {
	if len(os.Args) < 2 {
		usage()
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	switch os.Args[1] {
	case "blocks":
		if len(os.Args) != 2 {
			fail(errors.New("unexpected Args length"))
		}

		client, url := connect()
		// This new unamed function passed as input work as a middleman
		// To handle the `FormatHead` func call that return err & string
		// Bug follow needs a func with the same input but only a `err` as return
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

	case "balance":
		if len(os.Args) != 3 {
			fail(errors.New("unexpected Args length"))
		}

		addr := os.Args[2]
		checked, err := address.ToChecksum(addr)
		if err != nil {
			fail(err)
		}

		if addr != strings.ToLower(addr) && addr != checked {
			fail(fmt.Errorf("bad checksum, did you mean %s?", checked))
		}

		account := common.HexToAddress(checked)

		client, url := connect()
		start, err := client.BalanceAt(ctx, account, nil)
		if err != nil {
			fail(err)
		}

		startInEther, err := units.Convert(start.String(), "wei", "ether")
		if err != nil {
			fail(err)
		}

		fmt.Println("watching", checked, "balance", startInEther, "ETH")

		tracker := watch.NewTracker(start)
		err = follow(ctx, client, url, func(header *types.Header) error {
			balance, err := client.BalanceAt(ctx, account, nil)
			if err != nil {
				return err
			}

			change, changed := tracker.Update(balance)

			if !changed {
				return nil
			}

			signedChange, err := watch.SignedEther(change)
			if err != nil {
				return err
			}

			balanceInEther, err := units.Convert(balance.String(), "wei", "ether")
			if err != nil {
				return err
			}

			fmt.Printf("block %s | %s ETH | now %s ETH\n", header.Number, signedChange, balanceInEther)

			return nil
		})

		if err != nil {
			fail(err)
		}

	default:
		fmt.Fprintf(os.Stderr, "unknown command: %q\n", os.Args[1])
		usage()
	}
}

func follow(ctx context.Context, client *ethclient.Client, url string, handle func(*types.Header) error) error {
	headers := make(chan *types.Header)
	watchErrors := make(chan error, 1)

	if strings.HasPrefix(url, "ws") {
		subscription, err := client.SubscribeNewHead(ctx, headers)
		if err != nil {
			return fmt.Errorf("subscribing to a new blocks: %w", err)
		}

		defer subscription.Unsubscribe()
		go func() {
			// Wait until the subscription reports a problem.
			err := <-subscription.Err()
			// Pass it on to the channel follow listens to.
			watchErrors <- err
			// The two lines can be merged into one: watchErrors <- <-subscription.Err()
		}()
	} else {
		go func() {
			watchErrors <- watch.Poll(ctx, client, pollEvery, headers)
		}()
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		case err := <-watchErrors:
			// We have this check to ensure it is a real error
			// and not a cancel report after a Ctrl+C on Poll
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

func usage() {
	fmt.Fprintln(os.Stderr, "usage:")
	fmt.Fprintln(os.Stderr, " ethwatch blocks")
	fmt.Fprintln(os.Stderr, " ethwatch balance <address>")
	os.Exit(1)
}

func fail(err error) {
	// If the called function errors, print the error
	fmt.Fprintln(os.Stderr, "error:", err)
	// Exit to stop the program.
	os.Exit(1)
}
