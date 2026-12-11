package main

import (
	"log"
	"os"
	"time"

	api "github.com/relationskat/helpdesk-go/src/internal/api/http"
	"github.com/relationskat/helpdesk-go/src/internal/config"
	"github.com/relationskat/helpdesk-go/src/internal/service"
	"github.com/relationskat/helpdesk-go/src/internal/store"
)

func main() {
	cfg := config.Load()
	accounts, err := config.LoadAccounts(os.Getenv("USERS_FILE"))
	if err != nil {
		log.Fatalf("load accounts: %v", err)
	}
	auth := service.NewAuth(accounts, time.Now)
	databasePath := os.Getenv("DATABASE_PATH")
	if databasePath == "" {
		databasePath = "helpdesk.sqlite"
	}
	database, err := store.OpenSQLite(databasePath)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	tickets := service.NewTickets(database, time.Now)
	server := api.NewServer(api.Deps{Config: cfg, Tickets: tickets, Auth: auth})
	log.Printf("HelpDesk listening on %s", cfg.HTTP.Addr)
	log.Fatal(server.Start())
}
