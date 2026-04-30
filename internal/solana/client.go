package solana

import (
	"context"
	"fmt"
	"log"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/rpc"
)

type PayrollClient struct {
	RPCClient *rpc.Client
	Treasury  solana.PrivateKey
}

func NewPayrollClient(privateKeyBase58 string) (*PayrollClient, error) {
	client := rpc.New(rpc.DevNet_RPC)

	privateKey, err := solana.PrivateKeyFromBase58(privateKeyBase58)
	if err != nil {
		return nil, fmt.Errorf("invalid private key: %v", err)
	}

	return &PayrollClient{
		RPCClient: client,
		Treasury:  privateKey,
	}, nil
}

// Disbursement represents a single worker's payout from your Postgres DB
type Disbursement struct {
	EmployeeWallet string
	AmountLamports uint64 // 1 SOL = 1,000,000,000 Lamports
}

func (p *PayrollClient) ExecuteBatchPayroll(ctx context.Context, payouts []Disbursement) (solana.Signature, error) {
	recent, err := p.RPCClient.GetLatestBlockhash(ctx, rpc.CommitmentFinalized)
	if err != nil {
		return solana.Signature{}, err
	}

	txBuilder := solana.NewTransactionBuilder()

	for _, payout := range payouts {
		workerPubkey, err := solana.PublicKeyFromBase58(payout.EmployeeWallet)
		if err != nil {
			log.Printf("Skipping invalid wallet %s: %v", payout.EmployeeWallet, err)
			continue
		}

		transferInst := system.NewTransferInstruction(
			payout.AmountLamports,
			p.Treasury.PublicKey(),
			workerPubkey,
		).Build()

		txBuilder.AddInstruction(transferInst)
	}

	txBuilder.SetFeePayer(p.Treasury.PublicKey())
	txBuilder.SetRecentBlockHash(recent.Value.Blockhash)

	tx, err := txBuilder.Build()
	if err != nil {
		return solana.Signature{}, err
	}

	_, err = tx.Sign(func(key solana.PublicKey) *solana.PrivateKey {
		if p.Treasury.PublicKey().Equals(key) {
			return &p.Treasury
		}
		return nil
	})
	if err != nil {
		return solana.Signature{}, err
	}

	sig, err := p.RPCClient.SendTransaction(ctx, tx)
	if err != nil {
		return solana.Signature{}, err
	}

	return sig, nil
}
