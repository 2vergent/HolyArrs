package sources

import (
	"database/sql"
	"time"

	"github.com/HolyArrs/holyarrs/app/backend/internal/core/database"
	domain "github.com/HolyArrs/holyarrs/app/backend/internal/core/model"
)

// markRemovedByHandTx passes over a Release a person removed from the Held list
// or from Downloads.
func markRemovedByHandTx(tx *sql.Tx, releaseID int64, by domain.Actor) error {
	_, err := tx.Exec(`UPDATE releases SET state = 'passed_over', hold_until = NULL, verdict = json_set(COALESCE(verdict, '{}'), '$.removed_by_hand', json('true')),
				updated_at = ?, updated_by = ? WHERE id = ?`, database.FormatTime(time.Now()), actorText(by), releaseID)
	return err
}

// PassOverRemovedTx lets a chosen Release be picked again once a person removed
// its Download without blocking it. Any other state stays as it is.
func PassOverRemovedTx(tx *sql.Tx, releaseID int64, by domain.Actor) error {
	var chosen bool
	if err := tx.QueryRow("SELECT EXISTS (SELECT 1 FROM releases WHERE id = ? AND state = 'chosen')", releaseID).Scan(&chosen); err != nil || !chosen {
		return err
	}
	return markRemovedByHandTx(tx, releaseID, by)
}
