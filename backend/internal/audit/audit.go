package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"stock-distribution/backend/internal/database"
)

func CalculateHash(prev string, actorID uint, action, entityType string, entityID uint, metadata string, createdAt time.Time) string {
	raw := fmt.Sprintf("%s|%d|%s|%s|%d|%s|%s", prev, actorID, action, entityType, entityID, metadata, createdAt.UTC().Format(time.RFC3339Nano))
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// Write appends a tamper-evident audit-chain record. Call it inside the same business transaction.
func Write(tx *gorm.DB, actorID uint, action, entityType string, entityID uint, metadata any) error {
	b, _ := json.Marshal(metadata)
	var last database.AuditLog
	prev := ""
	err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Order("id desc").First(&last).Error
	if err == nil {
		prev = last.Hash
	} else if err != gorm.ErrRecordNotFound {
		return err
	}
	now := time.Now().UTC()
	row := &database.AuditLog{ActorID: actorID, Action: action, EntityType: entityType, EntityID: entityID, Metadata: string(b), PrevHash: prev, CreatedAt: now}
	row.Hash = CalculateHash(prev, actorID, action, entityType, entityID, row.Metadata, now)
	return tx.Create(row).Error
}
