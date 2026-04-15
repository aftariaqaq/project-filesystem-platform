package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
)

var eventCounter uint64

func Publish(ctx context.Context, tx pgx.Tx, projectID, eventType string, payload any) error {
	eventID := fmt.Sprintf("evt-%d-%d", time.Now().UnixNano(), atomic.AddUint64(&eventCounter, 1))
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	_, err = tx.Exec(ctx, `
		insert into outbox_events (event_id, project_id, event_type, payload_json, status)
		values ($1, $2, $3, $4::jsonb, 'pending')
	`, eventID, projectID, eventType, payloadJSON)
	return err
}