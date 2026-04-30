package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"payroll-backend/internal/repository"
	"payroll-backend/internal/solana"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	treasuryPrivateKey := os.Getenv("TREASURY_PRIVATE_KEY")
	dbConnectionString := os.Getenv("DATABASE_URL")

	dbRepo, err := repository.NewDB(dbConnectionString)
	if err != nil {
		log.Fatalf("Failed to init DB: %v", err)
	}
	defer dbRepo.Pool.Close()

	solClient, err := solana.NewPayrollClient(treasuryPrivateKey)
	if err != nil {
		log.Fatalf("Failed to initialize Solana client: %v", err)
	}

	http.Handle("/", http.FileServer(http.Dir("./static")))

	http.HandleFunc("/disburse", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		ctx := context.Background()

		pendingRecords, err := dbRepo.GetPendingPayouts(ctx)
		if err != nil || len(pendingRecords) == 0 {
			http.Error(w, "No pending payouts found or DB error", http.StatusBadRequest)
			return
		}

		var solanaPayouts []solana.Disbursement
		var recordIDs []string

		for _, rec := range pendingRecords {
			solanaPayouts = append(solanaPayouts, solana.Disbursement{
				EmployeeWallet: rec.EmployeeWallet,
				AmountLamports: rec.AmountLamports,
			})
			recordIDs = append(recordIDs, rec.DisbursementID)
		}

		sig, err := solClient.ExecuteBatchPayroll(ctx, solanaPayouts)
		if err != nil {
			http.Error(w, "Blockchain execution failed: "+err.Error(), http.StatusInternalServerError)
			return
		}

		err = dbRepo.MarkPayoutsCompleted(ctx, recordIDs, sig.String())
		if err != nil {
			// Note: The money sent, but DB failed to update. In production, you'd need a dead-letter queue here.
			log.Printf("CRITICAL: Failed to update DB after successful tx %s: %v", sig.String(), err)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status":                "success",
			"employees_paid":        len(recordIDs),
			"transaction_signature": sig.String(),
			"explorer_url":          "https://explorer.solana.com/tx/" + sig.String() + "?cluster=devnet",
		})
	})

	log.Println("Server starting on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
