package config

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"

	"github.com/relationskat/helpdesk-go/src/internal/domain"
	"github.com/relationskat/helpdesk-go/src/internal/service"
)

type accountRecord struct {
	ID           int         `json:"id"`
	Username     string      `json:"username"`
	Role         domain.Role `json:"role"`
	Salt         string      `json:"salt"`
	PasswordHash string      `json:"password_hash"`
}

func LoadAccounts(path string) (map[string]service.Account, error) {
	accounts := make(map[string]service.Account)
	if path == "" {
		return accounts, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var records []accountRecord
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, fmt.Errorf("decode accounts: %w", err)
	}

	ids := make(map[int]bool)
	for _, record := range records {
		if record.ID <= 0 || ids[record.ID] || record.Username == "" {
			return nil, fmt.Errorf("invalid ID or username for account ID %d", record.ID)
		}
		if _, exists := accounts[record.Username]; exists {
			return nil, fmt.Errorf("duplicate username for account ID %d", record.ID)
		}
		if record.Role != domain.RoleRequester && record.Role != domain.RoleAgent {
			return nil, fmt.Errorf("invalid role for account ID %d", record.ID)
		}
		account := service.Account{User: domain.User{ID: record.ID, Role: record.Role}}
		salt, saltErr := hex.DecodeString(record.Salt)
		hash, hashErr := hex.DecodeString(record.PasswordHash)
		if saltErr != nil || len(salt) != len(account.Salt) || hashErr != nil || len(hash) != len(account.PasswordHash) {
			return nil, fmt.Errorf("invalid password hash or salt for account ID %d", record.ID)
		}
		copy(account.Salt[:], salt)
		copy(account.PasswordHash[:], hash)
		ids[record.ID] = true
		accounts[record.Username] = account
	}
	return accounts, nil
}
