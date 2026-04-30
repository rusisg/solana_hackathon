package main

import (
	"fmt"

	"github.com/gagliardetto/solana-go"
)

func main() {
	// Generate a new random keypair
	account := solana.NewWallet()

	fmt.Println("Save these details somewhere safe for the Hackathon!")
	fmt.Println("Public Key (Treasury Address):", account.PublicKey().String())
	fmt.Println("Private Key (Base58):", account.PrivateKey.String())
}
