package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	authaction "github.com/ladev707/3dbuilder-backend/internal/modules/auth/actions"
	authmodel "github.com/ladev707/3dbuilder-backend/internal/modules/auth/models"
)

// account is one principal created by bootstrap: a back-office user or a storefront customer.
type account struct {
	gate     authmodel.Gate
	email    string
	username string
	password string
	role     string
	hash     string
}

func main() {
	_ = godotenv.Load()
	databaseURL := os.Getenv("DB_URL")
	primary := account{
		gate:     authmodel.Gate(envOrDefault("BOOTSTRAP_GATE", string(authmodel.GateUser))),
		email:    strings.TrimSpace(os.Getenv("BOOTSTRAP_EMAIL")),
		username: strings.TrimSpace(os.Getenv("BOOTSTRAP_USERNAME")),
		password: os.Getenv("BOOTSTRAP_PASSWORD"),
		role:     strings.TrimSpace(envOrDefault("BOOTSTRAP_ROLE", "")),
	}
	if primary.role == "" {
		primary.role = defaultRole(primary.gate)
	}
	if databaseURL == "" || primary.email == "" || primary.username == "" || len(primary.password) < 8 || !primary.gate.Valid() || primary.role == "" {
		log.Fatal("DB_URL, BOOTSTRAP_EMAIL, BOOTSTRAP_USERNAME, BOOTSTRAP_PASSWORD (minimum 8 characters), valid BOOTSTRAP_GATE, and BOOTSTRAP_ROLE are required")
	}

	accounts := []account{primary}
	// A user-gate bootstrap also creates a storefront customer so both login gates work locally.
	// BOOTSTRAP_GATE=customer already creates that account, so a second one is not added.
	if primary.gate != authmodel.GateCustomer {
		customer := account{
			gate:     authmodel.GateCustomer,
			email:    strings.TrimSpace(envOrDefault("BOOTSTRAP_CUSTOMER_EMAIL", "customer@example.com")),
			username: strings.TrimSpace(envOrDefault("BOOTSTRAP_CUSTOMER_USERNAME", "customer")),
			password: envOrDefault("BOOTSTRAP_CUSTOMER_PASSWORD", primary.password),
			role:     strings.TrimSpace(envOrDefault("BOOTSTRAP_CUSTOMER_ROLE", defaultRole(authmodel.GateCustomer))),
		}
		if customer.email == "" || customer.username == "" || len(customer.password) < 8 || customer.role == "" {
			log.Fatal("BOOTSTRAP_CUSTOMER_EMAIL, BOOTSTRAP_CUSTOMER_USERNAME, BOOTSTRAP_CUSTOMER_PASSWORD (minimum 8 characters), and BOOTSTRAP_CUSTOMER_ROLE are required")
		}
		accounts = append(accounts, customer)
	}

	hashes := map[string]string{}
	for i := range accounts {
		hash, ok := hashes[accounts[i].password]
		if !ok {
			var err error
			hash, err = authaction.HashPassword(accounts[i].password)
			if err != nil {
				log.Fatalf("hash password: %v", err)
			}
			hashes[accounts[i].password] = hash
		}
		accounts[i].hash = hash
	}

	ctx := context.Background()
	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Fatalf("connect to database: %v", err)
	}
	defer db.Close()

	tx, err := db.Begin(ctx)
	if err != nil {
		log.Fatalf("begin transaction: %v", err)
	}
	defer tx.Rollback(ctx)

	for _, acct := range accounts {
		if err := createAccount(ctx, tx, acct); err != nil {
			log.Fatal(err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		log.Fatalf("commit accounts: %v", err)
	}
}

// createAccount inserts the principal and assigns its role. An email that already
// exists on that gate is left unchanged so bootstrap can be run again.
func createAccount(ctx context.Context, tx pgx.Tx, acct account) error {
	table, joinTable, ownerColumn := gateTables(acct.gate)
	var exists bool
	query := fmt.Sprintf(`SELECT EXISTS(SELECT 1 FROM %s WHERE LOWER(email) = LOWER($1) AND deleted_at IS NULL)`, table)
	if err := tx.QueryRow(ctx, query, acct.email).Scan(&exists); err != nil {
		return fmt.Errorf("look up %s account: %w", acct.gate, err)
	}
	if exists {
		log.Printf("%s account %s already exists, skipped", acct.gate, acct.email)
		return nil
	}

	var principalID uuid.UUID
	query = fmt.Sprintf(`
		INSERT INTO %s (username, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id`, table)
	if err := tx.QueryRow(ctx, query, acct.username, acct.email, acct.hash).Scan(&principalID); err != nil {
		return fmt.Errorf("create %s account: %w", acct.gate, err)
	}
	query = fmt.Sprintf(`
		INSERT INTO %s (%s, role_id, gate)
		SELECT $1, id, $2::varchar FROM roles WHERE gate = $2::varchar AND name = $3`, joinTable, ownerColumn)
	tag, err := tx.Exec(ctx, query, principalID, acct.gate, acct.role)
	if err != nil {
		return fmt.Errorf("assign role: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("role %q does not exist for the %s gate", acct.role, acct.gate)
	}
	log.Printf("created %s account %s with role %s", acct.gate, acct.email, acct.role)
	return nil
}

func gateTables(gate authmodel.Gate) (string, string, string) {
	if gate == authmodel.GateCustomer {
		return "customers", "customer_roles", "customer_id"
	}
	return "users", "user_roles", "user_id"
}

func defaultRole(gate authmodel.Gate) string {
	if gate == authmodel.GateCustomer {
		return "customer"
	}
	return "admin"
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
