package main

import (
	"context"
	"fmt"
	"os"

	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	client, err := ethclient.Dial(os.Getenv("ETH_RPC_URL"))
	if err != nil {
		fmt.Println(err)
		return
	}
	n, err := client.BlockNumber(context.Background())
	fmt.Println(n, err)

	h, err := client.HeaderByNumber(context.Background(), nil)
	fmt.Println(h.Number, h.BaseFee, err)

}
